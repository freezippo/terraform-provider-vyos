package provider

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

// getter is a plan or a state.
type getter interface {
	Get(ctx context.Context, target any) diag.Diagnostics
	GetAttribute(ctx context.Context, p path.Path, target any) diag.Diagnostics
}

// setter is a state.
type setter interface {
	getter
	SetAttribute(ctx context.Context, p path.Path, value any) diag.Diagnostics
}

// basePath replaces the keys in the path of the definition with their values.
func basePath(ctx context.Context, def *schema.Definition, from getter) ([]string, diag.Diagnostics) {
	var diags diag.Diagnostics
	if def.Raw {
		return rawPath(ctx, from)
	}
	result := make([]string, 0, len(def.Path))
	for _, item := range def.Path {
		if key, ok := schema.KeyName(item); ok {
			var v types.String
			diags.Append(from.GetAttribute(ctx, path.Root(key), &v)...)
			if v.ValueString() == "" && !diags.HasError() {
				diags.AddAttributeError(path.Root(key), "No value", "The value of "+key+" must not be empty.")
			}
			item = v.ValueString()
		}
		result = append(result, item)
	}
	return result, diags
}

// toTree changes the OpenTofu values to a configuration tree.
func toTree(ctx context.Context, def *schema.Definition, from getter) (*engine.Tree, diag.Diagnostics) {
	if def.Raw {
		return rawTree(ctx, from)
	}
	var values types.Object
	tree := &engine.Tree{}
	diags := from.Get(ctx, &values)
	if !diags.HasError() {
		addValues(tree, nil, def.Attributes, values.Attributes(), &diags)
	}
	return tree, diags
}

// addValues writes the values of one level in the tree. The path is the path of the level.
func addValues(tree *engine.Tree, path []string, attributes map[string]*schema.Attribute, values map[string]attr.Value, diags *diag.Diagnostics) {
	for name, a := range attributes {
		node := slices.Concat(path, a.Node)
		value := values[name]
		if value == nil || value.IsNull() {
			continue
		}
		if value.IsUnknown() {
			diags.AddError("Unknown value", "The value of "+strings.Join(node, " ")+" is not known.")
			continue
		}
		switch v := value.(type) {
		case types.Bool:
			if v.ValueBool() {
				tree.Set(node)
			}
		case types.Int64:
			tree.Set(node, strconv.FormatInt(v.ValueInt64(), 10))
		case types.String:
			tree.Set(node, v.ValueString())
		case interface{ Elements() []attr.Value }: // a set or a list
			var items []string
			for _, item := range v.Elements() {
				if s, ok := item.(types.String); ok {
					items = append(items, s.ValueString())
				}
			}
			if len(items) > 0 {
				tree.Set(node, items...)
			}
		case types.Object:
			tree.Set(node) // an object can have no attributes
			addValues(tree, node, a.Children, v.Attributes(), diags)
		case types.Map:
			for key, entry := range v.Elements() {
				tree.Set(slices.Concat(node, []string{key})) // an entry can have no attributes
				if object, ok := entry.(types.Object); ok {
					addValues(tree, slices.Concat(node, []string{key}), a.Children, object.Attributes(), diags)
				}
			}
		default:
			diags.AddError("Internal error", fmt.Sprintf("The provider does not know the type %T of %s.", value, name))
		}
	}
}

// fromTree writes the configuration tree in the state.
func fromTree(ctx context.Context, def *schema.Definition, tree *engine.Tree, to setter) diag.Diagnostics {
	if def.Raw {
		return setRawConfig(ctx, tree, to)
	}
	var diags diag.Diagnostics
	for name, a := range def.Attributes {
		value, d := toValue(path.Root(name), a, tree.Get(a.Node...))
		diags.Append(d...)
		if !d.HasError() {
			diags.Append(to.SetAttribute(ctx, path.Root(name), value)...)
		}
	}
	return diags
}

func attributeType(a *schema.Attribute) attr.Type {
	switch a.Kind {
	case schema.Flag:
		return types.BoolType
	case schema.Int:
		return types.Int64Type
	case schema.Set:
		return types.SetType{ElemType: types.StringType}
	case schema.List:
		return types.ListType{ElemType: types.StringType}
	case schema.Map:
		return types.MapType{ElemType: entryType(a)}
	case schema.Object:
		return entryType(a)
	default:
		return types.StringType
	}
}

// entryType is the type of an object, or of one entry of a map.
func entryType(a *schema.Attribute) types.ObjectType {
	result := map[string]attr.Type{}
	for name, child := range a.Children {
		result[name] = attributeType(child)
	}
	return types.ObjectType{AttrTypes: result}
}

// toValue changes a node to an OpenTofu value. An absent flag becomes false.
// All other absent values become null.
func toValue(p path.Path, a *schema.Attribute, node *engine.Tree) (attr.Value, diag.Diagnostics) {
	var diags diag.Diagnostics
	unknown := func(detail string) (attr.Value, diag.Diagnostics) {
		diags.AddAttributeError(p, "Unknown data from the router", "The router did not return "+detail+" for this attribute.")
		return nil, diags
	}
	switch a.Kind {
	case schema.Flag:
		return types.BoolValue(node != nil), nil
	case schema.Set, schema.List:
		if node == nil && a.Kind == schema.List {
			return types.ListNull(types.StringType), nil
		}
		if node == nil {
			return types.SetNull(types.StringType), nil
		}
		items := make([]attr.Value, 0, len(node.Values))
		for _, v := range node.Values {
			items = append(items, types.StringValue(v))
		}
		if a.Kind == schema.List {
			return types.ListValue(types.StringType, items)
		}
		return types.SetValue(types.StringType, items)
	case schema.Object:
		if node == nil {
			return types.ObjectNull(entryType(a).AttrTypes), nil
		}
		return toObject(p, a, node)
	case schema.Map:
		if node == nil {
			return types.MapNull(entryType(a)), nil
		}
		entries := map[string]attr.Value{}
		for key, entry := range node.Children {
			object, d := toObject(p.AtMapKey(key), a, entry)
			diags.Append(d...)
			entries[key] = object
		}
		if diags.HasError() {
			return nil, diags
		}
		result, d := types.MapValue(entryType(a), entries)
		diags.Append(d...)
		return result, diags
	}
	if node != nil && len(node.Values) != 1 {
		return unknown("one value")
	}
	if a.Kind != schema.Int {
		if node == nil {
			return types.StringNull(), nil
		}
		return types.StringValue(node.Values[0]), nil
	}
	if node == nil {
		return types.Int64Null(), nil
	}
	n, err := strconv.ParseInt(node.Values[0], 10, 64)
	if err != nil {
		return unknown("an integer")
	}
	return types.Int64Value(n), nil
}

// toObject changes the content of an object, or of one entry of a map.
func toObject(p path.Path, a *schema.Attribute, node *engine.Tree) (attr.Value, diag.Diagnostics) {
	var diags diag.Diagnostics
	values := map[string]attr.Value{}
	for name, child := range a.Children {
		value, d := toValue(p.AtName(name), child, node.Get(child.Node...))
		diags.Append(d...)
		values[name] = value
	}
	if diags.HasError() {
		return nil, diags
	}
	object, d := types.ObjectValue(entryType(a).AttrTypes, values)
	diags.Append(d...)
	return object, diags
}
