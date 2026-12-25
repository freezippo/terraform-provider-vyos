package provider

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

var ctx = context.Background()

func definition(t *testing.T, name string) *schema.Definition {
	t.Helper()
	defs, err := schema.Load()
	if err != nil {
		t.Fatal(err)
	}
	for i := range defs {
		if defs[i].Name == name {
			return &defs[i]
		}
	}
	t.Fatalf("no definition for %s", name)
	return nil
}

// Each definition must give a schema that the framework accepts.
func TestSchemas(t *testing.T) {
	p := New()
	var ps provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &ps)
	if d := ps.Schema.ValidateImplementation(ctx); d.HasError() {
		t.Error(d)
	}
	for _, f := range p.Resources(ctx) {
		var m resource.MetadataResponse
		var s resource.SchemaResponse
		f().Metadata(ctx, resource.MetadataRequest{}, &m)
		f().Schema(ctx, resource.SchemaRequest{}, &s)
		if d := s.Schema.ValidateImplementation(ctx); d.HasError() || !strings.HasPrefix(m.TypeName, "vyos_") {
			t.Errorf("%s: %v", m.TypeName, d)
		}
	}
}

func emptyState(t *testing.T, def *schema.Definition) *tfsdk.State {
	t.Helper()
	var s resource.SchemaResponse
	(&commonResource{def: def}).Schema(ctx, resource.SchemaRequest{}, &s)
	return &tfsdk.State{Schema: s.Schema, Raw: tftypes.NewValue(s.Schema.Type().TerraformType(ctx), nil)}
}

func parse(t *testing.T, text string) *engine.Tree {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	tree, err := engine.FromJSON(v)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestConvert(t *testing.T) {
	def := definition(t, "vyos_interface_dummy")
	for _, text := range []string{
		`{}`,
		`{"mtu": "1400", "disable": {}, "address": ["192.0.2.1/32", "192.0.2.2/32"], "description": "a b", "ip": {"disable-forwarding": {}}}`,
	} {
		state := emptyState(t, def)
		if d := fromTree(ctx, def, parse(t, text), state); d.HasError() {
			t.Fatal(d)
		}
		back, d := toTree(ctx, def, state)
		if d.HasError() || !reflect.DeepEqual(back, parse(t, text)) {
			t.Errorf("%s: got %v, %v", text, back.Paths(), d)
		}
	}

	state := emptyState(t, def)
	if d := fromTree(ctx, def, parse(t, `{"mtu": "1400"}`), state); d.HasError() {
		t.Fatal(d)
	}
	var mtu types.Int64
	var disable types.Bool
	var vrf types.String
	var addresses types.Set
	state.GetAttribute(ctx, path.Root("mtu"), &mtu)
	state.GetAttribute(ctx, path.Root("disable"), &disable)
	state.GetAttribute(ctx, path.Root("vrf"), &vrf)
	state.GetAttribute(ctx, path.Root("addresses"), &addresses)
	if mtu.ValueInt64() != 1400 || disable.IsNull() || disable.ValueBool() || !vrf.IsNull() || !addresses.IsNull() {
		t.Errorf("got %v, %v, %v, %v", mtu, disable, vrf, addresses)
	}
	for _, text := range []string{`{"mtu": "auto"}`, `{"vrf": ["a", "b"]}`} {
		if d := fromTree(ctx, def, parse(t, text), emptyState(t, def)); !d.HasError() {
			t.Errorf("%s: expected an error", text)
		}
	}
}

func TestConvertMaps(t *testing.T) {
	flag := &schema.Attribute{Node: []string{"disable"}, Kind: schema.Flag}
	def := &schema.Definition{Name: "vyos_test", Attributes: map[string]*schema.Attribute{
		"vif": {Node: []string{"vif"}, Kind: schema.Map, Key: &schema.Constraint{}, Children: map[string]*schema.Attribute{
			"disable": flag,
			"mtu":     {Node: []string{"ip", "mtu"}, Kind: schema.Int},
			"bfd": {Node: []string{"x", "bfd"}, Kind: schema.Object, Children: map[string]*schema.Attribute{
				"disable": flag, "profile": {Node: []string{"profile"}, Kind: schema.String},
			}},
			"vif_c": {Node: []string{"vif-c"}, Kind: schema.Map, Key: &schema.Constraint{}, Children: map[string]*schema.Attribute{"disable": flag}},
		}},
	}}
	const text = `{"vif": {"10": {}, "20": {"disable": {}, "ip": {"mtu": "1400"}, "vif-c": {"7": {"disable": {}}, "8": {}}}, "30": {"x": {"bfd": {}}}, "40": {"x": {"bfd": {"profile": "a"}}}}}`
	for _, text := range []string{`{}`, text} {
		state := emptyState(t, def)
		if d := fromTree(ctx, def, parse(t, text), state); d.HasError() {
			t.Fatal(d)
		}
		if back, d := toTree(ctx, def, state); d.HasError() || !reflect.DeepEqual(back, parse(t, text)) {
			t.Errorf("%s: got %v, %v", text, back.Paths(), d)
		}
	}
	state := emptyState(t, def)
	fromTree(ctx, def, parse(t, text), state)
	var disable types.Bool
	var mtu types.Int64
	entry := path.Root("vif").AtMapKey("10")
	state.GetAttribute(ctx, entry.AtName("disable"), &disable)
	state.GetAttribute(ctx, entry.AtName("mtu"), &mtu)
	if disable.IsNull() || disable.ValueBool() || !mtu.IsNull() {
		t.Errorf("got %v, %v", disable, mtu)
	}
	d := fromTree(ctx, def, parse(t, `{"vif": {"10": {"ip": {"mtu": "auto"}}}}`), emptyState(t, def))
	if !d.HasError() || !strings.Contains(d.Errors()[0].(interface{ Path() path.Path }).Path().String(), "10") {
		t.Errorf("got %v", d)
	}
}

func TestProviderConfigure(t *testing.T) {
	configure := func(values map[string]tftypes.Value) provider.ConfigureResponse {
		p := New()
		var s provider.SchemaResponse
		p.Schema(ctx, provider.SchemaRequest{}, &s)
		all := map[string]tftypes.Value{}
		for name, a := range s.Schema.Attributes {
			all[name] = tftypes.NewValue(a.GetType().TerraformType(ctx), nil)
		}
		for name, v := range values {
			all[name] = v
		}
		raw := tftypes.NewValue(s.Schema.Type().TerraformType(ctx), all)
		var resp provider.ConfigureResponse
		p.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config{Raw: raw, Schema: s.Schema}}, &resp)
		return resp
	}
	text := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
	for _, name := range []string{"VYOS_URL", "VYOS_API_KEY", "VYOS_CA_CERT_FILE", "VYOS_TLS_SERVER_NAME", "VYOS_INSECURE", "VYOS_CONFIRM_MINUTES"} {
		t.Setenv(name, "")
	}

	resp := configure(nil)
	details := ""
	for _, d := range resp.Diagnostics.Errors() {
		details += d.Detail()
	}
	for _, name := range []string{"url", "VYOS_URL", "api_key", "VYOS_API_KEY"} {
		if !strings.Contains(details, name) {
			t.Errorf("the error does not contain %s: %s", name, details)
		}
	}
	for name, v := range map[string]tftypes.Value{
		"timeout": text("soon"), "url": text("192.0.2.1"), "ca_cert_file": text("/does/not/exist"),
		"confirm_minutes": tftypes.NewValue(tftypes.Number, 61),
		"api_key":         tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	} {
		values := map[string]tftypes.Value{"url": text("https://192.0.2.1"), "api_key": text("k")}
		values[name] = v
		if resp := configure(values); !resp.Diagnostics.HasError() {
			t.Errorf("%s: expected an error", name)
		}
	}

	t.Setenv("VYOS_URL", "http://incorrect")
	t.Setenv("VYOS_API_KEY", "k")
	if resp := configure(nil); !resp.Diagnostics.HasError() {
		t.Error("the provider must use VYOS_URL")
	}
	resp = configure(map[string]tftypes.Value{"url": text("https://192.0.2.1")}) // has priority
	if resp.Diagnostics.HasError() || !resp.ResourceData.(*engine.Engine).Save {
		t.Errorf("got %v", resp.Diagnostics)
	}
	resp = configure(map[string]tftypes.Value{"url": text("https://192.0.2.1"), "save": tftypes.NewValue(tftypes.Bool, false)})
	if resp.ResourceData.(*engine.Engine).Save {
		t.Error("save must be false")
	}
	if resp.ResourceData.(*engine.Engine).Confirm != 0 {
		t.Error("the default must be no confirmation")
	}
	url := map[string]tftypes.Value{"url": text("https://192.0.2.1")}
	t.Setenv("VYOS_CONFIRM_MINUTES", "5")
	if resp := configure(url); resp.Diagnostics.HasError() || resp.ResourceData.(*engine.Engine).Confirm != 5 {
		t.Error("the provider must use VYOS_CONFIRM_MINUTES")
	}
	url["confirm_minutes"] = tftypes.NewValue(tftypes.Number, 2) // has priority
	if resp := configure(url); resp.ResourceData.(*engine.Engine).Confirm != 2 {
		t.Error("the argument must have priority")
	}
	delete(url, "confirm_minutes")
	for _, s := range []string{"-1", "2m", "61"} {
		t.Setenv("VYOS_CONFIRM_MINUTES", s)
		if resp := configure(url); !resp.Diagnostics.HasError() {
			t.Errorf("VYOS_CONFIRM_MINUTES=%s: expected an error", s)
		}
	}
	t.Setenv("VYOS_CONFIRM_MINUTES", "")
	t.Setenv("VYOS_INSECURE", "maybe")
	if resp := configure(map[string]tftypes.Value{"url": text("https://192.0.2.1")}); !resp.Diagnostics.HasError() {
		t.Error("expected an error for VYOS_INSECURE")
	}
}
