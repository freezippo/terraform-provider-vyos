// Package provider contains the OpenTofu provider and one common resource type.
package provider

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
	"github.com/freezippo/terraform-provider-vyos/internal/engine"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

type vyosProvider struct {
	settle, poll time.Duration // tests use shorter times
}

type providerModel struct {
	URL           types.String `tfsdk:"url"`
	APIKey        types.String `tfsdk:"api_key"`
	CACertFile    types.String `tfsdk:"ca_cert_file"`
	TLSServerName types.String `tfsdk:"tls_server_name"`
	Insecure      types.Bool   `tfsdk:"insecure"`
	Save          types.Bool   `tfsdk:"save"`
	Timeout       types.String `tfsdk:"timeout"`
	Confirm       types.Int64  `tfsdk:"confirm_minutes"`
}

// Version is the version of the release. The release build sets it.
var Version = "dev"

// New makes the provider.
func New() provider.Provider { return &vyosProvider{} }

func (p *vyosProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName, resp.Version = "vyos", Version
}

func (p *vyosProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{
		Description: "Configures one VyOS 1.5 router through the HTTPS API.",
		Attributes: map[string]providerschema.Attribute{
			"url": providerschema.StringAttribute{
				Optional:    true,
				Description: "Address of the router, for example https://192.0.2.10. Environment variable: VYOS_URL.",
			},
			"api_key": providerschema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Key of the HTTPS API. It gives full access to the router. Environment variable: VYOS_API_KEY.",
			},
			"ca_cert_file": providerschema.StringAttribute{
				Optional:    true,
				Description: "PEM file with the CA certificate of the router. Environment variable: VYOS_CA_CERT_FILE. Default: the system certificates.",
			},
			"tls_server_name": providerschema.StringAttribute{
				Optional:    true,
				Description: "Name in the certificate of the router. Environment variable: VYOS_TLS_SERVER_NAME. Default: the host in url.",
			},
			"insecure": providerschema.BoolAttribute{
				Optional:    true,
				Description: "Do not examine the certificate of the router. Environment variable: VYOS_INSECURE. Default: false.",
			},
			"save": providerschema.BoolAttribute{
				Optional:    true,
				Description: "Save the configuration after each change. Default: true.",
			},
			"confirm_minutes": providerschema.Int64Attribute{
				Optional: true,
				Description: "Restore the old configuration automatically if the provider cannot connect to the router after a commit. " +
					"VyOS waits this number of minutes (1 to 60). Environment variable: VYOS_CONFIRM_MINUTES. Default: 0, no automatic restore.",
			},
			"timeout": providerschema.StringAttribute{
				Optional:    true,
				Description: "Time limit of one request, for example 90s. Default: 120s.",
			},
		},
	}
}

func (p *vyosProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var model providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	fail := func(name, summary, detail string) {
		resp.Diagnostics.AddAttributeError(path.Root(name), summary, detail)
	}
	text := func(name, variable string, v types.String) string {
		if v.IsUnknown() {
			fail(name, "Unknown provider argument", "The value of "+name+" must be known during the plan.")
		}
		if v.IsNull() && variable != "" {
			return os.Getenv(variable)
		}
		return v.ValueString()
	}
	cfg := client.Config{
		URL:           text("url", "VYOS_URL", model.URL),
		APIKey:        text("api_key", "VYOS_API_KEY", model.APIKey),
		CACertFile:    text("ca_cert_file", "VYOS_CA_CERT_FILE", model.CACertFile),
		TLSServerName: text("tls_server_name", "VYOS_TLS_SERVER_NAME", model.TLSServerName),
		Insecure:      model.Insecure.ValueBool(),
	}
	if s := os.Getenv("VYOS_INSECURE"); model.Insecure.IsNull() && s != "" {
		var err error
		if cfg.Insecure, err = strconv.ParseBool(s); err != nil {
			fail("insecure", "Incorrect provider argument", "VYOS_INSECURE must be true or false.")
		}
	}
	if s := text("timeout", "", model.Timeout); s != "" {
		var err error
		if cfg.Timeout, err = time.ParseDuration(s); err != nil || cfg.Timeout <= 0 {
			fail("timeout", "Incorrect provider argument", "The value of timeout must be a time, for example 90s.")
		}
	}
	if model.Confirm.IsUnknown() {
		fail("confirm_minutes", "Unknown provider argument", "The value of confirm_minutes must be known during the plan.")
	}
	confirm := model.Confirm.ValueInt64()
	if s := os.Getenv("VYOS_CONFIRM_MINUTES"); model.Confirm.IsNull() && s != "" {
		var err error
		if confirm, err = strconv.ParseInt(s, 10, 64); err != nil {
			confirm = -1
		}
	}
	if confirm < 0 || confirm > 60 {
		fail("confirm_minutes", "Incorrect provider argument", "The value of confirm_minutes must be a number from 0 to 60.")
	}
	if resp.Diagnostics.HasError() {
		return
	}
	if cfg.URL == "" {
		fail("url", "No router address", "Set the url argument or the VYOS_URL variable.")
	}
	if cfg.APIKey == "" {
		fail("api_key", "No API key", "Set the api_key argument or the VYOS_API_KEY variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}
	c, err := client.New(cfg)
	if err != nil {
		resp.Diagnostics.AddError("Incorrect provider configuration", err.Error())
		return
	}
	e := &engine.Engine{
		Client:  c,
		Save:    model.Save.IsNull() || model.Save.ValueBool(),
		Settle:  p.settle,
		Poll:    p.poll,
		Confirm: int(confirm),
	}
	resp.ResourceData, resp.DataSourceData = e, e
}

func (p *vyosProvider) Resources(context.Context) []func() resource.Resource {
	defs, err := schema.Load()
	if err != nil {
		panic(err) // the file is in the binary, thus only an incorrect build causes this
	}
	result := []func() resource.Resource{newConfigResource}
	for _, def := range defs {
		result = append(result, func() resource.Resource { return &commonResource{def: &def} })
	}
	return result
}

func (p *vyosProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newConfigData, newSystemInfoData, newInterfacesData, newBGPNeighborsData, newIPsecStatusData, newRoutesData, newShowData,
	}
}
