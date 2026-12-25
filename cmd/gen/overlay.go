package main

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/freezippo/terraform-provider-vyos/internal/catalog"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

type overlay struct {
	Resource   string                      `yaml:"resource"`
	Path       []string                    `yaml:"path"`
	Attributes map[string]overlayAttribute `yaml:"attributes"`
	Exclude    []string                    `yaml:"exclude"`
	Keep       []string                    `yaml:"keep"`
	Preset     bool                        `yaml:"preset"`
	Prune      string                      `yaml:"prune"`
	Partial    bool                        `yaml:"partial"`
	Common     map[string]overlayAttribute `yaml:"common"` // only for a YAML anchor
}

type overlayAttribute struct {
	Name       string                      `yaml:"name"`
	Kind       schema.Kind                 `yaml:"kind"`
	Required   bool                        `yaml:"required"`
	Sensitive  *bool                       `yaml:"sensitive"`
	Attributes map[string]overlayAttribute `yaml:"attributes"` // the nodes below an object, or in one entry of a tag node
	Help       string                      `yaml:"help"`
	AnyValue   bool                        `yaml:"any_value"` // the constraint in the XML is out of date
}

type generator struct {
	tree   *catalog.Node
	info   map[string]Info
	help   map[string]string // the end of a path to its help text, for nodes without a text in the XML
	report []string          // items that a person must examine
}

var (
	attributeName = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	secretName    = regexp.MustCompile(`password|passphrase|secret|token|key|psk`)
	rangesOnly    = regexp.MustCompile(`^--range\s+-?\d+--?\d+(?:\s+--range\s+-?\d+--?\d+)*$`)
	vyosVariable  = regexp.MustCompile(` for \$VAR\([^)]*\)+`) // VyOS writes the name of the entry here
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
	def := &schema.Definition{Name: o.Resource, Path: o.Path, Preset: o.Preset, Partial: o.Partial, Keys: []schema.Key{}}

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
	def.Help = g.helpText(base)
	if _, ok := schema.KeyName(o.Path[len(o.Path)-1]); o.Preset && !ok {
		return nil, fail("preset is possible only if the path ends with a key")
	}

	if o.Partial && (o.Preset || o.Prune != "" || o.Keep != nil || o.Exclude != nil) {
		return nil, fail("partial is not possible together with preset, prune, keep or exclude")
	}

	if o.Prune != "" {
		def.Prune = strings.Split(o.Prune, "/")
		if len(def.Prune) >= len(o.Path) || !slices.Equal(def.Prune, o.Path[:len(def.Prune)]) {
			return nil, fail("prune must be the start of the path")
		}
		if o.Preset || o.Keep != nil {
			return nil, fail("prune is not possible together with preset or keep")
		}
	}

	var err error
	if def.Attributes, err = g.attributes(o.Resource, "", base, root, o.Attributes, names); err != nil {
		return nil, fail("%w", err)
	}
	if def.Exclude, err = paths(root, o.Exclude); err != nil {
		return nil, fail("exclude: %w", err)
	}
	if def.Keep, err = paths(root, o.Keep); err != nil {
		return nil, fail("keep: %w", err)
	}
	g.reportUnmanaged(o.Resource, "", "", root, o.Attributes, append(o.Exclude, o.Keep...))
	return def, nil
}

// attributes joins the decisions for one level with the catalog. The where text is the path of the
// level for messages. The base is the path of the level without tag values. The names are in use.
func (g *generator) attributes(resource, where string, base []string, root *catalog.Node,
	decisions map[string]overlayAttribute, names map[string]string,
) (map[string]*schema.Attribute, error) {
	result := map[string]*schema.Attribute{}
	for _, path := range sortedKeys(decisions) {
		decision := decisions[path]
		name := decision.Name
		if name == "" {
			name = strings.NewReplacer("/", "_", "-", "_").Replace(path)
		}
		if !attributeName.MatchString(name) {
			return nil, fmt.Errorf("incorrect attribute name %q", name)
		}
		if other := names[name]; other != "" {
			return nil, fmt.Errorf("%s and %s have the same attribute name %q", where+path, other, name)
		}
		names[name] = where + path
		for other, d := range decisions {
			if d.Attributes != nil && strings.HasPrefix(path, other+"/") {
				return nil, fmt.Errorf("%s: write this node in the attributes of %s", where+path, where+other)
			}
		}
		a, err := g.attribute(resource, where, base, root, path, decision)
		if err != nil {
			return nil, err
		}
		result[name] = a
	}
	return result, nil
}

func (g *generator) attribute(resource, where string, base []string, root *catalog.Node, path string, decision overlayAttribute) (*schema.Attribute, error) {
	parts := strings.Split(path, "/")
	node := root
	for i, part := range parts {
		if i > 0 && node.Type != catalog.Other {
			return nil, fmt.Errorf("%s goes through a tag node or a leaf. For a tag node, use attributes", where+path)
		}
		if node = node.Children[part]; node == nil {
			return nil, fmt.Errorf("%s is not in the catalog", where+path)
		}
	}
	full := slices.Concat(base, parts)
	path = where + path
	if node.Type == catalog.Tag {
		return g.nestedAttribute(resource, path, full, parts, node, decision)
	}
	if node.Type == catalog.Other && decision.Attributes != nil {
		return g.nestedAttribute(resource, path, full, parts, node, decision)
	}
	if node.Type != catalog.Leaf {
		return nil, fmt.Errorf("%s is not a leaf or a tag node. Write the paths of its leaves, or use attributes", path)
	}
	if decision.Attributes != nil {
		return nil, fmt.Errorf("%s: attributes is not possible for a leaf", path)
	}
	if secretName.MatchString(parts[len(parts)-1]) && decision.Sensitive == nil {
		return nil, fmt.Errorf("%s can be a secret. Set sensitive to true or false in the overlay", path)
	}

	info, ok := g.info[strings.Join(full, "/")]
	if decision.Help != "" {
		if info.Help != "" {
			return nil, fmt.Errorf("%s: the XML has a help text. Remove help from the overlay", path)
		}
		info.Help = decision.Help
	} else if info.Help = g.helpText(full); info.Help == "" {
		g.note("%s %s: no help text. Write it in schema/help.yaml", resource, path)
	}
	if !ok {
		g.note("%s %s: the node is not in the XML", resource, path)
	}
	if decision.AnyValue {
		if len(info.Patterns)+len(info.Validators) == 0 {
			return nil, fmt.Errorf("%s: the XML has no constraint. Remove any_value from the overlay", path)
		}
		info = Info{Help: info.Help}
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
	case schema.List:
		if a.Kind != schema.Set {
			return nil, fmt.Errorf("%s: the kind %s cannot become list", path, a.Kind)
		}
		a.Kind = schema.List
	case schema.Int:
		// Only for a node that has no constraint in the XML.
		if a.Kind != schema.String || !c.Empty() {
			return nil, fmt.Errorf("%s: the kind %s cannot become int", path, a.Kind)
		}
		a.Kind = schema.Int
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

// helpText gives the text from the XML, or from the longest entry in schema/help.yaml that agrees with the end of the path.
func (g *generator) helpText(path []string) string {
	if text := g.info[strings.Join(path, "/")].Help; text != "" {
		return text
	}
	for i := range path {
		if text := g.help[strings.Join(path[i:], "/")]; text != "" {
			return text
		}
	}
	return ""
}

// nestedAttribute makes a map for a tag node, or an object for a different node.
func (g *generator) nestedAttribute(resource, path string, full, parts []string, node *catalog.Node, decision overlayAttribute) (*schema.Attribute, error) {
	if len(decision.Attributes) == 0 {
		return nil, fmt.Errorf("%s: write the nodes of the object, or of one entry of the tag node, in attributes", path)
	}
	if decision.Kind != "" || decision.Sensitive != nil || decision.AnyValue {
		return nil, fmt.Errorf("%s: kind, sensitive and any_value are not possible for a node that is not a leaf", path)
	}
	info := g.info[strings.Join(full, "/")]
	children, err := g.attributes(resource, path+"/", full, node, decision.Attributes, map[string]string{})
	if err != nil {
		return nil, err
	}
	a := &schema.Attribute{Node: parts, Kind: schema.Object, Required: decision.Required, Help: g.helpText(full), Children: children}
	if node.Type == catalog.Tag {
		key, _ := g.constraint(resource+" "+path, info)
		a.Kind, a.Key = schema.Map, &key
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
		case v.Name == "numeric" && v.Argument == "--non-negative":
			c.Ranges = append(c.Ranges, [2]int64{0, math.MaxInt64})
		case schema.Supported(v):
			c.Validators = append(c.Validators, v)
		default:
			return drop(strings.TrimSpace("there is no Go function for the validator " + v.Name + " " + v.Argument))
		}
	}
	if !c.Empty() {
		message := vyosVariable.ReplaceAllString(info.ErrorMessage, "")
		c.Message = strings.Join(strings.Fields(strings.ReplaceAll(message, `\n`, " ")), " ")
	}
	return c, len(c.Ranges) > 0 && len(c.Patterns)+len(c.Validators) == 0
}

// reportUnmanaged writes the highest nodes that contain no managed node. The prefix is the path
// from the level, and where is the path of the level.
func (g *generator) reportUnmanaged(resource, where, prefix string, node *catalog.Node, decisions map[string]overlayAttribute, other []string) {
	for _, name := range sortedKeys(node.Children) {
		path := prefix + name
		inside := func(p string) bool { return strings.HasPrefix(p, path+"/") }
		child := node.Children[name]
		if decision, ok := decisions[path]; ok {
			if decision.Attributes != nil {
				g.reportUnmanaged(resource, where+path+"/", "", child, decision.Attributes, nil)
			}
			continue
		}
		switch {
		case slices.Contains(other, path):
		case slices.ContainsFunc(sortedKeys(decisions), inside) || slices.ContainsFunc(other, inside):
			g.reportUnmanaged(resource, where, path+"/", child, decisions, other)
		default:
			g.note("%s %s: not in the overlay", resource, where+path)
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
