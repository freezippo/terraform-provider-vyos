package provider

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
)

type configModel struct {
	Path   []string     `tfsdk:"path"`
	Exists types.Bool   `tfsdk:"exists"`
	Config types.String `tfsdk:"config"`
}

func newConfigData() datasource.DataSource {
	return &dataSource[configModel]{
		name:        "vyos_config",
		description: "Reads the configuration below any VyOS path.",
		attributes: map[string]datasourceschema.Attribute{
			"path": datasourceschema.ListAttribute{
				Required: true, ElementType: types.StringType,
				Description: `VyOS path, for example ["interfaces", "ethernet", "eth0"]`,
				Validators:  []validator.List{listvalidator.SizeAtLeast(1), listvalidator.ValueStringsAre(plainText{})},
			},
			"exists": computedBool("The router has this path"),
			"config": datasourceschema.StringAttribute{
				Computed: true, Sensitive: true,
				Description: "Configuration below the path, as JSON. Use jsondecode. All values are texts. A node without a value, and a path that does not exist, give {}. A node that can have many values gives a text if it has one value, and a list if it has more",
			},
		},
		read: func(ctx context.Context, e *engine.Engine, m *configModel) error {
			tree, err := e.ReadRaw(ctx, m.Path)
			if err != nil {
				return err
			}
			m.Exists = types.BoolValue(tree != nil)
			if tree == nil {
				tree = &engine.Tree{}
			}
			text, err := json.Marshal(toJSON(tree))
			m.Config = types.StringValue(string(text))
			return err
		},
	}
}

type showModel struct {
	Path    []string     `tfsdk:"path"`
	WaitFor types.String `tfsdk:"wait_for"`
	Timeout types.String `tfsdk:"timeout"`
	Output  types.String `tfsdk:"output"`
}

func newShowData() datasource.DataSource {
	return &dataSource[showModel]{
		name:        "vyos_show",
		description: "Gives the output of any show command.",
		attributes: map[string]datasourceschema.Attribute{
			"path": datasourceschema.ListAttribute{
				Required: true, ElementType: types.StringType,
				Description: `Words of the command without show, for example ["vrrp"] for show vrrp`,
				Validators:  []validator.List{listvalidator.SizeAtLeast(1), listvalidator.ValueStringsAre(plainText{})},
			},
			"wait_for": datasourceschema.StringAttribute{
				Optional: true, Validators: []validator.String{expression{}},
				Description: "Regular expression (RE2). The data source repeats the command until the output matches it",
			},
			"timeout": timeoutAttribute("wait_for"),
			"output":  computedString("Text that the command writes"),
		},
		read: func(ctx context.Context, e *engine.Engine, m *showModel) error {
			pattern, err := regexp.Compile(m.WaitFor.ValueString())
			if err != nil {
				return err
			}
			return waitFor(ctx, e, m.WaitFor.ValueString() != "", m.Timeout, func(ctx context.Context) (string, error) {
				text, err := e.Client.Show(ctx, m.Path)
				if err != nil {
					return "", err
				}
				m.Output = types.StringValue(text)
				if !pattern.MatchString(text) {
					return "the output of show " + strings.Join(m.Path, " ") + " does not match wait_for", nil
				}
				return "", nil
			})
		},
	}
}

type expression struct{}

const expressionRule = "The value must be a regular expression with the RE2 syntax"

func (expression) Description(context.Context) string         { return expressionRule }
func (expression) MarkdownDescription(context.Context) string { return expressionRule }

func (expression) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := regexp.Compile(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Incorrect value", expressionRule+": "+err.Error())
	}
}
