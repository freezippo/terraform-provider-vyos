package provider

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

var (
	_ resource.ResourceWithConfigure      = &commonResource{}
	_ resource.ResourceWithImportState    = &commonResource{}
	_ resource.ResourceWithValidateConfig = &commonResource{}
)

// commonResource operates for all resource types. The definition contains the differences.
type commonResource struct {
	def    *schema.Definition
	engine *engine.Engine
}

func (r *commonResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = r.def.Name
}

func (r *commonResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := map[string]resourceschema.Attribute{}
	for _, key := range r.def.Keys {
		attributes[key.Name] = resourceschema.StringAttribute{
			Required:      true,
			Description:   sentence(key.Help) + "A change to this value replaces the resource.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			Validators:    []validator.String{plainText{}, constraint{key.Constraint}},
		}
	}
	for name, a := range r.def.Attributes {
		attributes[name] = attributeSchema(a)
	}
	resp.Schema = resourceschema.Schema{
		Description: sentence(r.def.Help) + "VyOS path: " + strings.Join(r.def.Path, " ") + ".",
		Attributes:  attributes,
	}
}

func attributeSchema(a *schema.Attribute) resourceschema.Attribute {
	description := sentence(a.Help)
	if a.Default != nil {
		description += "VyOS default: " + *a.Default + "."
	}
	description = strings.TrimSpace(description)
	switch a.Kind {
	case schema.Flag:
		return resourceschema.BoolAttribute{
			Optional: true, Computed: true, Default: booldefault.StaticBool(false),
			Sensitive: a.Sensitive, Description: description,
		}
	case schema.Int:
		return resourceschema.Int64Attribute{
			Required: a.Required, Optional: !a.Required, Sensitive: a.Sensitive, Description: description,
			Validators: []validator.Int64{constraint{a.Constraint}},
		}
	case schema.Set:
		return resourceschema.SetAttribute{
			ElementType: types.StringType,
			Required:    a.Required, Optional: !a.Required, Sensitive: a.Sensitive, Description: description,
			Validators: []validator.Set{
				setvalidator.SizeAtLeast(1),
				setvalidator.ValueStringsAre(plainText{}, constraint{a.Constraint}),
			},
		}
	case schema.List:
		return resourceschema.ListAttribute{
			ElementType: types.StringType,
			Required:    a.Required, Optional: !a.Required, Sensitive: a.Sensitive, Description: strings.TrimSpace(description + " The sequence is important."),
			Validators: []validator.List{
				listvalidator.SizeAtLeast(1),
				listvalidator.UniqueValues(),
				listvalidator.ValueStringsAre(plainText{}, constraint{a.Constraint}),
			},
		}
	case schema.Object:
		return resourceschema.SingleNestedAttribute{
			Required: a.Required, Optional: !a.Required, Description: description, Attributes: childSchemas(a),
		}
	case schema.Map:
		return resourceschema.MapNestedAttribute{
			Required: a.Required, Optional: !a.Required, Description: description,
			NestedObject: resourceschema.NestedAttributeObject{Attributes: childSchemas(a)},
			Validators: []validator.Map{
				mapvalidator.SizeAtLeast(1),
				mapvalidator.KeysAre(plainText{}, constraint{*a.Key}),
			},
		}
	default:
		return resourceschema.StringAttribute{
			Required: a.Required, Optional: !a.Required, Sensitive: a.Sensitive, Description: description,
			Validators: []validator.String{plainText{}, constraint{a.Constraint}},
		}
	}
}

func childSchemas(a *schema.Attribute) map[string]resourceschema.Attribute {
	result := map[string]resourceschema.Attribute{}
	for name, child := range a.Children {
		result[name] = attributeSchema(child)
	}
	return result
}

func sentence(text string) string {
	if text == "" {
		return ""
	}
	return strings.TrimRight(text, ". ") + ". "
}

func (r *commonResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return // OpenTofu did not configure the provider at this time
	}
	e, ok := req.ProviderData.(*engine.Engine)
	if !ok {
		resp.Diagnostics.AddError("Internal error", "The provider data has an incorrect type.")
		return
	}
	r.engine = e
}

func (r *commonResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if r.def.Partial {
		// Without an attribute, the resource has no content on the router and the provider cannot find it.
		var values map[string]tftypes.Value
		if err := req.Config.Raw.As(&values); err != nil {
			addError(&resp.Diagnostics, "Internal error", err)
			return
		}
		if !slices.ContainsFunc(slices.Collect(maps.Keys(r.def.Attributes)), func(name string) bool { return !values[name].IsNull() }) {
			resp.Diagnostics.AddError(emptySummary, emptyDetail)
		}
	}
	if f := hooks[r.def.Name].validate; f != nil {
		resp.Diagnostics.Append(f(ctx, req.Config)...)
	}
}

func (r *commonResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	base, want, diags := r.plan(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := r.engine.Create(ctx, r.def, base, want)
	if errors.Is(err, engine.ErrExists) {
		resp.Diagnostics.AddError("The path exists on the router",
			"The provider did not change "+strings.Join(base, " ")+". To manage it, import it with this ID: "+importID(r.def, base))
		return
	}
	addError(&resp.Diagnostics, "Cannot create the configuration", err)
	if result.Exists || result.Unknown {
		resp.State.Raw = req.Plan.Raw // the keys, and all values if the result is unknown
		r.writeState(ctx, result, &resp.State, &resp.Diagnostics)
	}
	addTimerWarning(&resp.Diagnostics, result)
	if result.SaveError != nil {
		// An error here makes OpenTofu destroy and create the resource again.
		resp.Diagnostics.AddWarning(saveSummary, saveDetail(result.SaveError))
	}
}

func (r *commonResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	base, diags := basePath(ctx, r.def, req.State)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := r.engine.Read(ctx, r.def, base)
	if err != nil {
		addError(&resp.Diagnostics, "Cannot read the configuration", err)
		return
	}
	if !result.Exists {
		resp.State.RemoveResource(ctx)
		return
	}
	r.writeState(ctx, result, &resp.State, &resp.Diagnostics)
	if paths := result.Unmanaged.Paths(); len(paths) > 0 {
		resp.Diagnostics.AddWarning("The router contains configuration that this resource does not manage",
			"The provider does not change these nodes of "+strings.Join(base, " ")+": "+strings.Join(paths, ", ")+
				". A destroy operation removes them.")
	}
}

func (r *commonResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	base, want, diags := r.plan(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := r.engine.Update(ctx, r.def, base, want)
	addError(&resp.Diagnostics, "Cannot change the configuration", err)
	if result.Exists || result.Unknown {
		resp.State.Raw = req.Plan.Raw
		r.writeState(ctx, result, &resp.State, &resp.Diagnostics)
	}
	addTimerWarning(&resp.Diagnostics, result)
	if result.SaveError != nil {
		resp.Diagnostics.AddError(saveSummary, saveDetail(result.SaveError))
	}
}

func (r *commonResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	base, diags := basePath(ctx, r.def, req.State)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := r.engine.Delete(ctx, r.def, base)
	addError(&resp.Diagnostics, "Cannot remove the configuration", err)
	if err != nil && result.Exists {
		r.writeState(ctx, result, &resp.State, &resp.Diagnostics)
	}
	addTimerWarning(&resp.Diagnostics, result)
	if result.SaveError != nil {
		resp.Diagnostics.AddError(saveSummary, saveDetail(result.SaveError))
	}
}

func (r *commonResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if len(r.def.Keys) == 0 { // there is only one resource of this type on a router
		if want := strings.Join(r.def.Path, " "); req.ID != want {
			resp.Diagnostics.AddError("Incorrect import ID", "Use this ID: "+want)
			return
		}
		// The state must not be empty. The subsequent read operation writes the correct values.
		for name, a := range r.def.Attributes {
			switch a.Kind {
			case schema.Flag:
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), false)...)
			case schema.Int:
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), int64(0))...)
			case schema.String:
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), "")...)
			case schema.Set, schema.List:
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), []string{})...)
			case schema.Map:
				if t, ok := resp.State.Schema.GetAttributes()[name].GetType().(types.MapType); ok {
					resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), types.MapValueMust(t.ElemType, map[string]attr.Value{}))...)
				}
			}
		}
		return
	}
	if len(r.def.Keys) > 1 {
		values := strings.Fields(req.ID)
		var names []string
		for _, key := range r.def.Keys {
			names = append(names, "<"+key.Name+">")
		}
		if len(values) != len(names) {
			resp.Diagnostics.AddError("Incorrect import ID", "Use an ID with this format: "+strings.Join(names, " "))
			return
		}
		for i, key := range r.def.Keys {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(key.Name), values[i])...)
		}
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root(r.def.Keys[0].Name), req, resp)
}

func (r *commonResource) plan(ctx context.Context, plan tfsdk.Plan) ([]string, *engine.Tree, diag.Diagnostics) {
	base, diags := basePath(ctx, r.def, plan)
	want, d := toTree(ctx, r.def, plan)
	diags.Append(d...)
	if r.def.Partial && !diags.HasError() && len(want.Children) == 0 { // for example, a flag with the value false
		diags.AddError(emptySummary, emptyDetail)
	}
	if f := hooks[r.def.Name].beforeWrite; f != nil && !diags.HasError() {
		addError(&diags, "Incorrect configuration", f(want))
	}
	return base, want, diags
}

// writeState writes the actual values. If the result is unknown, the planned values stay in the state.
func (r *commonResource) writeState(ctx context.Context, result engine.Result, state *tfsdk.State, diags *diag.Diagnostics) {
	if !result.Unknown {
		diags.Append(fromTree(ctx, r.def, result.Managed, state)...)
	}
}

func addError(diags *diag.Diagnostics, summary string, err error) {
	if err != nil {
		diags.AddError(summary, err.Error())
	}
}

const (
	emptySummary = "The resource has no content"
	emptyDetail  = "Set a minimum of one attribute. A flag must have the value true."
)

const saveSummary = "The router did not save the configuration"

func saveDetail(err error) string {
	return "The change is active, but a restart of the router removes it. " +
		"The next successful write on this router saves the full configuration.\n\n" + err.Error()
}

func addTimerWarning(diags *diag.Diagnostics, result engine.Result) {
	if result.NoTimer {
		diags.AddWarning("VyOS did not start the timer of commit-confirm", "The change is active, but confirm_minutes had no effect. "+
			"Set commit-revisions in system config-management on the router. See the guide \"Safe changes\".")
	}
}
