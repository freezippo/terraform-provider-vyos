package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

func parseExample(text string) (*hclsyntax.Body, error) {
	file, diags := hclsyntax.ParseConfig([]byte(text), "resource.tf", hcl.InitialPos)
	if diags.HasErrors() {
		return nil, diags
	}
	return file.Body.(*hclsyntax.Body), nil
}

// checkExample finds attributes that do not exist. OpenTofu ignores them in objects, thus a test cannot find them.
func checkExample(text string, all map[string]*schema.Definition) error {
	body, err := parseExample(text)
	if err != nil {
		return err
	}
	for _, block := range body.Blocks {
		if block.Type != "resource" || !strings.HasPrefix(block.Labels[0], "vyos_") {
			continue
		}
		def := all[block.Labels[0]]
		if def == nil {
			return fmt.Errorf("there is no resource %s", block.Labels[0])
		}
		for name, a := range block.Body.Attributes {
			isKey := slices.ContainsFunc(def.Keys, func(k schema.Key) bool { return k.Name == name })
			if isKey || slices.Contains([]string{"depends_on", "for_each", "count", "provider"}, name) {
				continue
			}
			if def.Attributes[name] == nil {
				return fmt.Errorf("%s has no attribute %s", def.Name, name)
			}
			if err := checkObject(def.Name+"."+name, a.Expr, def.Attributes[name]); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkObject(path string, e hclsyntax.Expression, a *schema.Attribute) error {
	object, ok := e.(*hclsyntax.ObjectConsExpr)
	if !ok || a.Kind != schema.Map && a.Kind != schema.Object {
		return nil // OpenTofu examines the type of all other values
	}
	for _, item := range object.Items {
		name := "<key>"
		if v, diags := item.KeyExpr.Value(nil); !diags.HasErrors() && v.Type() == cty.String {
			name = v.AsString()
		}
		child := &schema.Attribute{Kind: schema.Object, Children: a.Children}
		if a.Kind == schema.Object {
			if child = a.Children[name]; child == nil {
				return fmt.Errorf("%s has no attribute %s", path, name)
			}
		}
		if err := checkObject(path+"."+name, item.ValueExpr, child); err != nil {
			return err
		}
	}
	return nil
}

// importID finds the address and the import ID of the first resource of this type in the example.
func importID(text string, def *schema.Definition) (address, id string, err error) {
	body, err := parseExample(text)
	if err != nil {
		return "", "", err
	}
	blocks := map[string]*hclsyntax.Body{}
	for _, block := range body.Blocks {
		if block.Type != "resource" {
			continue
		}
		name := strings.Join(block.Labels, ".")
		blocks[name] = block.Body
		if address == "" && block.Labels[0] == def.Name {
			address = name
		}
	}
	if address == "" {
		return "", "", fmt.Errorf("the example does not contain %s", def.Name)
	}
	if len(def.Keys) == 0 {
		if def.Raw {
			return address, "", fmt.Errorf("write the import ID of %s in %s", def.Name, metadataFile)
		}
		return address, strings.Join(def.Path, " "), nil
	}
	var values []string
	for _, key := range def.Keys {
		value, err := literal(blocks, address, key.Name)
		if err != nil {
			return address, "", err
		}
		values = append(values, value)
	}
	return address, strings.Join(values, " "), nil
}

// literal gives the value of an attribute. It follows references to other resources in the example.
func literal(blocks map[string]*hclsyntax.Body, address, name string) (string, error) {
	block := blocks[address]
	if block == nil || block.Attributes[name] == nil {
		return "", fmt.Errorf("the example has no %s.%s", address, name)
	}
	e := block.Attributes[name].Expr
	if t, ok := e.(*hclsyntax.ScopeTraversalExpr); ok && len(t.Traversal) == 3 {
		return literal(blocks, t.Traversal.RootName()+"."+t.Traversal[1].(hcl.TraverseAttr).Name, t.Traversal[2].(hcl.TraverseAttr).Name)
	}
	v, diags := e.Value(nil)
	if diags.HasErrors() {
		return "", diags
	}
	if v.Type() == cty.Number {
		return v.AsBigFloat().Text('f', -1), nil
	}
	return v.AsString(), nil
}

// variables gives the names of the input variables in the example.
func variables(text string) []string {
	body, err := parseExample(text)
	if err != nil {
		return nil
	}
	var names []string
	_ = hclsyntax.VisitAll(body, func(n hclsyntax.Node) hcl.Diagnostics {
		if t, ok := n.(*hclsyntax.ScopeTraversalExpr); ok && t.Traversal.RootName() == "var" {
			if name := "`var." + t.Traversal[1].(hcl.TraverseAttr).Name + "`"; !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
		return nil
	})
	slices.Sort(names)
	return names
}
