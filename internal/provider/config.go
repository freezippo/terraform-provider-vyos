package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/freezippo/terraform-provider-vyos/internal/catalog"
	"github.com/freezippo/terraform-provider-vyos/internal/engine"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

// configResource manages all nodes below one path. The content is a JSON text.
type configResource struct{ commonResource }

func newConfigResource() resource.Resource {
	return &configResource{commonResource{def: &schema.Definition{Name: "vyos_config", Raw: true}}}
}

func (r *configResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = resourceschema.Schema{
		Description: "Manages all configuration below one VyOS path. Use this resource if there is no typed resource for the path. " +
			"The resource owns the full path: it removes each node that is not in config.",
		Attributes: map[string]resourceschema.Attribute{
			"path": resourceschema.ListAttribute{
				ElementType: types.StringType, Required: true,
				Description:   `VyOS path, for example ["service", "ntp"]. A change to this value replaces the resource.`,
				PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()},
				Validators:    []validator.List{listvalidator.SizeAtLeast(2), listvalidator.ValueStringsAre(plainText{})},
			},
			"config": resourceschema.StringAttribute{
				Required: true,
				Description: "Configuration below the path, as JSON. Use jsonencode. The structure is the same as the result of showConfig in the VyOS API. " +
					"Write {} for a node without a value, and a list for a node with many values.",
				PlanModifiers: []planmodifier.String{sameConfig{}},
				Validators:    []validator.String{configText{}},
			},
		},
	}
}

func (r *configResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var list types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("path"), &list)...)
	var items []string
	for _, item := range list.Elements() {
		s, ok := item.(types.String)
		if !ok || s.IsUnknown() || s.IsNull() {
			break // examine the known part
		}
		items = append(items, s.ValueString())
	}
	if err := checkPath(items); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("path"), "Incorrect path", err.Error())
	}
}

// checkPath examines the rules that VyOS cannot examine, or examines too late.
func checkPath(items []string) error {
	if len(items) >= 2 && items[0] == "service" && items[1] == "https" {
		return errors.New("the provider uses service https to connect to the router, thus it cannot manage this path")
	}
	node, err := catalog.Load()
	if err != nil {
		return err
	}
	for i := 0; i < len(items); i++ {
		if node = node.Children[items[i]]; node == nil {
			return nil // the router can have a newer schema
		}
		switch node.Type {
		case catalog.Tag:
			i++ // the tag value
		case catalog.Leaf:
			if i < len(items)-1 {
				return fmt.Errorf("%s has a value. Write the value in config and not in path", strings.Join(items[:i+1], " "))
			}
		}
	}
	return nil
}

// ImportState accepts a path with spaces between the items, or a JSON list.
func (r *configResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	items := strings.Fields(req.ID)
	if strings.HasPrefix(strings.TrimSpace(req.ID), "[") {
		if err := json.Unmarshal([]byte(req.ID), &items); err != nil {
			resp.Diagnostics.AddError("Incorrect import ID", "The ID is not a JSON list of texts: "+err.Error())
			return
		}
	}
	if len(items) < 2 || slices.Contains(items, "") {
		resp.Diagnostics.AddError("Incorrect import ID", "Write the path with a minimum of two items, for example: service ntp")
		return
	}
	if err := checkPath(items); err != nil {
		resp.Diagnostics.AddError("Incorrect import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("path"), items)...)
}

// importID gives the ID that a user can use to import the path.
func importID(def *schema.Definition, base []string) string {
	if len(def.Keys) > 0 {
		var keys []string
		for i, item := range def.Path {
			if _, ok := schema.KeyName(item); ok {
				keys = append(keys, base[i])
			}
		}
		return strings.Join(keys, " ")
	}
	text := strings.Join(base, " ")
	if slices.Equal(strings.Fields(text), base) {
		return text
	}
	list, _ := json.Marshal(base)
	return string(list)
}

func rawPath(ctx context.Context, from getter) ([]string, diag.Diagnostics) {
	var result []string
	diags := from.GetAttribute(ctx, path.Root("path"), &result)
	if !diags.HasError() && len(result) < 2 {
		diags.AddAttributeError(path.Root("path"), "Incorrect path", "The path must have a minimum of two items.")
	}
	return result, diags
}

func rawTree(ctx context.Context, from getter) (*engine.Tree, diag.Diagnostics) {
	var text types.String
	diags := from.GetAttribute(ctx, path.Root("config"), &text)
	if diags.HasError() {
		return nil, diags
	}
	tree, err := parseConfig(text.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("config"), "Incorrect configuration", err.Error())
	}
	return tree, diags
}

// setRawConfig keeps the text in the state if it has the same content as the tree.
func setRawConfig(ctx context.Context, tree *engine.Tree, to setter) diag.Diagnostics {
	var text types.String
	diags := to.GetAttribute(ctx, path.Root("config"), &text)
	if diags.HasError() || equalText(text, tree) {
		return diags
	}
	data, err := json.Marshal(toJSON(tree))
	if err != nil {
		diags.AddError("Internal error", err.Error())
		return diags
	}
	diags.Append(to.SetAttribute(ctx, path.Root("config"), string(data))...)
	return diags
}

func equalText(text types.String, tree *engine.Tree) bool {
	if text.IsNull() || text.IsUnknown() {
		return false
	}
	old, err := parseConfig(text.ValueString())
	return err == nil && engine.Equal(old, tree)
}

func toJSON(t *engine.Tree) any {
	switch len(t.Values) {
	case 0:
		result := map[string]any{}
		for name, child := range t.Children {
			result[name] = toJSON(child)
		}
		return result
	case 1:
		return t.Values[0]
	default:
		values := slices.Clone(t.Values)
		slices.Sort(values)
		return values
	}
}

// parseConfig changes the JSON text to a tree. The errors contain paths, but no values.
func parseConfig(text string) (*engine.Tree, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber() // a float64 changes large numbers
	var data any
	if err := decoder.Decode(&data); err != nil {
		return nil, errors.New("the text is not correct JSON. Use jsonencode")
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("the text contains more than one JSON value")
	}
	data, err := checkValue("the first level", data)
	if err != nil {
		return nil, err
	}
	return engine.FromJSON(data)
}

var plainNumber = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// checkValue changes the numbers to texts and rejects the values that VyOS cannot keep.
func checkValue(where string, v any) (any, error) {
	switch v := v.(type) {
	case string:
		if v == "" || strings.Contains(v, `"`) {
			return nil, fmt.Errorf("%s: %s", where, lower(plainTextRule))
		}
		return v, nil
	case json.Number:
		if !plainNumber.MatchString(v.String()) {
			return nil, fmt.Errorf("%s: write this number as a text", where)
		}
		return v.String(), nil
	case bool:
		return nil, fmt.Errorf("%s: true and false are not possible. For a node without a value, write {} or remove the node", where)
	case nil:
		return nil, fmt.Errorf("%s: null is not possible. Remove the node", where)
	case []any:
		if len(v) == 0 {
			return nil, fmt.Errorf("%s: the list is empty. Remove the node", where)
		}
		result := make([]any, 0, len(v))
		for _, item := range v {
			switch item.(type) {
			case string, json.Number:
			default:
				return nil, fmt.Errorf("%s: a list can contain only texts and numbers", where)
			}
			item, err := checkValue(where, item)
			if err != nil {
				return nil, err
			}
			if slices.Contains(result, item) {
				return nil, fmt.Errorf("%s: the list contains the same value two times", where)
			}
			result = append(result, item)
		}
		return result, nil
	case map[string]any:
		result := map[string]any{}
		for name, item := range v {
			if name == "" || strings.Contains(name, `"`) {
				return nil, fmt.Errorf("%s: the name of a node is empty or contains a double quote", where)
			}
			child := name
			if where != "the first level" {
				child = where + " " + name
			}
			item, err := checkValue(child, item)
			if err != nil {
				return nil, err
			}
			result[name] = item
		}
		return result, nil
	}
	return nil, fmt.Errorf("%s: unknown type %T", where, v)
}

func lower(text string) string { return strings.ToLower(text[:1]) + text[1:] }

type configText struct{}

const configRule = "The value must be the JSON text of a VyOS configuration"

func (configText) Description(context.Context) string         { return configRule }
func (configText) MarkdownDescription(context.Context) string { return configRule }

func (configText) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := parseConfig(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Incorrect configuration", err.Error())
	}
}

// sameConfig keeps the text from the state if the new text has the same content.
type sameConfig struct{}

const sameConfigRule = "A change of the format does not change the resource"

func (sameConfig) Description(context.Context) string         { return sameConfigRule }
func (sameConfig) MarkdownDescription(context.Context) string { return sameConfigRule }

func (sameConfig) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	// The state is null during a create operation, also if a different path replaces the resource.
	if req.StateValue.IsNull() || req.ConfigValue.IsUnknown() || req.ConfigValue.IsNull() {
		return
	}
	if tree, err := parseConfig(req.ConfigValue.ValueString()); err == nil && equalText(req.StateValue, tree) {
		resp.PlanValue = req.StateValue
	}
}
