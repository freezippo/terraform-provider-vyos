package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"local/terraform-provider-vyos/internal/engine"
	"local/terraform-provider-vyos/internal/schema"
)

// getter is a plan or a state.
type getter interface {
	GetAttribute(ctx context.Context, p path.Path, target any) diag.Diagnostics
}

// setter is a state.
type setter interface {
	SetAttribute(ctx context.Context, p path.Path, value any) diag.Diagnostics
}

// basePath replaces the keys in the path of the definition with their values.
func basePath(ctx context.Context, def *schema.Definition, from getter) ([]string, diag.Diagnostics) {
	var diags diag.Diagnostics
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
	var diags diag.Diagnostics
	tree := &engine.Tree{}
	for name, a := range def.Attributes {
		p := path.Root(name)
		switch a.Kind {
		case schema.Flag:
			var v types.Bool
			diags.Append(from.GetAttribute(ctx, p, &v)...)
			if v.ValueBool() {
				tree.Set(a.Node)
			}
		case schema.Int:
			var v types.Int64
			diags.Append(from.GetAttribute(ctx, p, &v)...)
			if !v.IsNull() {
				tree.Set(a.Node, strconv.FormatInt(v.ValueInt64(), 10))
			}
		case schema.Set:
			var v types.Set
			diags.Append(from.GetAttribute(ctx, p, &v)...)
			var items []string
			if !v.IsNull() {
				diags.Append(v.ElementsAs(ctx, &items, false)...)
			}
			if len(items) > 0 {
				tree.Set(a.Node, items...)
			}
		case schema.String:
			var v types.String
			diags.Append(from.GetAttribute(ctx, p, &v)...)
			if !v.IsNull() {
				tree.Set(a.Node, v.ValueString())
			}
		default:
			diags.AddAttributeError(p, "Unknown kind", fmt.Sprintf("The provider does not know the kind %q.", a.Kind))
		}
	}
	return tree, diags
}

// fromTree writes the configuration tree in the state. An absent flag becomes false.
// All other absent values become null.
func fromTree(ctx context.Context, def *schema.Definition, tree *engine.Tree, to setter) diag.Diagnostics {
	var diags diag.Diagnostics
	for name, a := range def.Attributes {
		p, node := path.Root(name), tree.Get(a.Node...)
		var value any
		switch {
		case a.Kind == schema.Flag:
			value = types.BoolValue(node != nil)
		case a.Kind == schema.Set && node == nil:
			value = types.SetNull(types.StringType)
		case a.Kind == schema.Set:
			set, d := types.SetValueFrom(ctx, types.StringType, node.Values)
			diags.Append(d...)
			value = set
		case a.Kind == schema.Int && node == nil:
			value = types.Int64Null()
		case node == nil:
			value = types.StringNull()
		case len(node.Values) != 1:
			diags.AddAttributeError(p, "Unknown data from the router", "The router did not return one value for this attribute.")
			continue
		case a.Kind == schema.Int:
			n, err := strconv.ParseInt(node.Values[0], 10, 64)
			if err != nil {
				diags.AddAttributeError(p, "Unknown data from the router", "The router did not return an integer for this attribute.")
				continue
			}
			value = types.Int64Value(n)
		default:
			value = types.StringValue(node.Values[0])
		}
		diags.Append(to.SetAttribute(ctx, p, value)...)
	}
	return diags
}
