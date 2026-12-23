package main

import (
	"bytes"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"local/terraform-provider-vyos/internal/catalog"
	"local/terraform-provider-vyos/internal/schema"
)

type overlay struct {
	Resource   string                      `yaml:"resource"`
	Path       []string                    `yaml:"path"`
	Attributes map[string]overlayAttribute `yaml:"attributes"`
	Exclude    []string                    `yaml:"exclude"`
	Keep       []string                    `yaml:"keep"`
}

type overlayAttribute struct {
	Name      string      `yaml:"name"`
	Kind      schema.Kind `yaml:"kind"`
	Required  bool        `yaml:"required"`
	Sensitive *bool       `yaml:"sensitive"`
}

type generator struct {
	tree   *catalog.Node
	info   map[string]Info
	report []string // items that a person must examine
}

var (
	attributeName = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	secretName    = regexp.MustCompile(`password|secret|key|psk`)
	rangesOnly    = regexp.MustCompile(`^--range\s+-?\d+--?\d+(?:\s+--range\s+-?\d+--?\d+)*$`)
	oneRange      = regexp.MustCompile(`--range\s+(-?\d+)-(-?\d+)`)
)

// definition joins one overlay with the upstream schema.
func (g *generator) definition(text []byte) (*schema.Definition, error) {
	var o overlay
	decoder := yaml.NewDecoder(bytes.NewReader(text))
	decoder.KnownFields(true)
	if err := decoder.Decode(&o); err != nil {
		return nil, err
	}
	if o.Resource == "" || len(o.Path) == 0 {
		return nil, fmt.Errorf("the overlay must contain resource and path")
	}
	fail := func(format string, args ...any) error {
		return fmt.Errorf("%s: %w", o.Resource, fmt.Errorf(format, args...))
	}
	def := &schema.Definition{Name: o.Resource, Path: o.Path, Keys: []schema.Key{}, Attributes: map[string]*schema.Attribute{}}

	names := map[string]string{} // attribute name to its source
	var base []string            // the path without the keys
	for _, item := range o.Path {
		key, ok := schema.KeyName(item)
		if !ok {
			base = append(base, item)
			continue
		}
		node := g.tree.Find(base)
		if node == nil || node.Type != catalog.Tag {
			return nil, fail("{%s} must follow a tag node", key)
		}
		if !attributeName.MatchString(key) || names[key] != "" {
			return nil, fail("incorrect key name %q", key)
		}
		names[key] = "the key"
		info := g.info[strings.Join(base, "/")]
		c, _ := g.constraint(o.Resource+" {"+key+"}", info)
		def.Keys = append(def.Keys, schema.Key{Name: key, Help: info.Help, Constraint: c})
	}
	root := g.tree.Find(base)
	if root == nil {
		return nil, fail("the path %s is not in the catalog", strings.Join(base, " "))
	}
	def.Help = g.info[strings.Join(base, "/")].Help

	for _, path := range sortedKeys(o.Attributes) {
		decision := o.Attributes[path]
		name := decision.Name
		if name == "" {
			name = strings.NewReplacer("/", "_", "-", "_").Replace(path)
		}
		if !attributeName.MatchString(name) {
			return nil, fail("incorrect attribute name %q", name)
		}
		if other := names[name]; other != "" {
			return nil, fail("%s and %s have the same attribute name %q", path, other, name)
		}
		names[name] = path
		a, err := g.attribute(o.Resource, base, root, path, decision)
		if err != nil {
			return nil, fail("%w", err)
		}
		def.Attributes[name] = a
	}

	var err error
	if def.Exclude, err = paths(root, o.Exclude); err != nil {
		return nil, fail("exclude: %w", err)
	}
	if def.Keep, err = paths(root, o.Keep); err != nil {
		return nil, fail("keep: %w", err)
	}
	g.reportUnmanaged(o, "", root)
	return def, nil
}

func (g *generator) attribute(resource string, base []string, root *catalog.Node, path string, decision overlayAttribute) (*schema.Attribute, error) {
	parts := strings.Split(path, "/")
	node := root
	for i, part := range parts {
		if i > 0 && node.Type != catalog.Other {
			return nil, fmt.Errorf("%s: nodes below a tag node are not possible at this time", path)
		}
		if node = node.Children[part]; node == nil {
			return nil, fmt.Errorf("%s is not in the catalog", path)
		}
	}
	if node.Type != catalog.Leaf {
		return nil, fmt.Errorf("%s is not a leaf. The kinds object and map are not possible at this time", path)
	}
	if secretName.MatchString(parts[len(parts)-1]) && decision.Sensitive == nil {
		return nil, fmt.Errorf("%s can be a secret. Set sensitive to true or false in the overlay", path)
	}

	info, ok := g.info[strings.Join(append(append([]string{}, base...), parts...), "/")]
	if !ok {
		g.note("%s %s: the node is not in the XML, thus it has no help text", resource, path)
	}
	c, onlyRanges := g.constraint(resource+" "+path, info)
	a := &schema.Attribute{
		Node:       parts,
		Kind:       schema.String,
		Required:   decision.Required,
		Sensitive:  decision.Sensitive != nil && *decision.Sensitive,
		Help:       info.Help,
		Default:    node.Default,
		Constraint: c,
	}
	switch {
	case node.Valueless:
		a.Kind = schema.Flag
	case node.Multi:
		a.Kind = schema.Set
	case onlyRanges:
		a.Kind = schema.Int
	}
	switch decision.Kind {
	case "", a.Kind:
	case schema.String:
		if a.Kind != schema.Int {
			return nil, fmt.Errorf("%s: the kind %s cannot become %s", path, a.Kind, decision.Kind)
		}
		a.Kind = schema.String
	default:
		return nil, fmt.Errorf("%s: the kind %s cannot become %q", path, a.Kind, decision.Kind)
	}
	if a.Kind == schema.Flag && a.Required {
		return nil, fmt.Errorf("%s: a flag cannot be required", path)
	}
	return a, nil
}

// constraint changes the XML information to a constraint of the provider. If one item is not
// possible, the result is empty, because a partial constraint can reject a correct value.
func (g *generator) constraint(where string, info Info) (c schema.Constraint, onlyRanges bool) {
	drop := func(reason string) (schema.Constraint, bool) {
		g.note("%s: no constraint, because %s", where, reason)
		return schema.Constraint{}, false
	}
	if info.Groups {
		return drop("the provider does not know constraintGroup")
	}
	for _, p := range info.Patterns {
		full := "^(?:" + p + ")$" // VyOS matches the full value
		if _, err := regexp.Compile(full); err != nil {
			return drop("Go cannot compile the pattern " + p)
		}
		c.Patterns = append(c.Patterns, full)
	}
	for _, v := range info.Validators {
		switch {
		case v.Name == "numeric" && rangesOnly.MatchString(v.Argument):
			for _, m := range oneRange.FindAllStringSubmatch(v.Argument, -1) {
				low, err1 := strconv.ParseInt(m[1], 10, 64)
				high, err2 := strconv.ParseInt(m[2], 10, 64)
				if err1 != nil || err2 != nil {
					return drop("a range is too large: " + v.Argument)
				}
				c.Ranges = append(c.Ranges, [2]int64{low, high})
			}
		case schema.Supported(v):
			c.Validators = append(c.Validators, v)
		default:
			return drop(strings.TrimSpace("there is no Go function for the validator " + v.Name + " " + v.Argument))
		}
	}
	if !c.Empty() {
		c.Message = strings.Join(strings.Fields(strings.ReplaceAll(info.ErrorMessage, `\n`, " ")), " ")
	}
	return c, len(c.Ranges) > 0 && len(c.Patterns)+len(c.Validators) == 0
}

// reportUnmanaged writes the highest nodes that contain no managed node.
func (g *generator) reportUnmanaged(o overlay, prefix string, node *catalog.Node) {
	for _, name := range sortedKeys(node.Children) {
		path := prefix + name
		used, inside := false, false
		for managed := range o.Attributes {
			used = used || managed == path
			inside = inside || strings.HasPrefix(managed, path+"/")
		}
		for _, excluded := range o.Exclude {
			used = used || excluded == path
			inside = inside || strings.HasPrefix(excluded, path+"/")
		}
		switch {
		case used:
		case inside:
			g.reportUnmanaged(o, path+"/", node.Children[name])
		default:
			g.note("%s %s: not in the overlay", o.Resource, path)
		}
	}
}

func (g *generator) note(format string, args ...any) {
	g.report = append(g.report, fmt.Sprintf(format, args...))
}

func paths(root *catalog.Node, items []string) ([][]string, error) {
	var result [][]string
	for _, item := range items {
		path := strings.Split(item, "/")
		if root.Find(path) == nil {
			return nil, fmt.Errorf("%s is not in the catalog", item)
		}
		result = append(result, path)
	}
	return result, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
