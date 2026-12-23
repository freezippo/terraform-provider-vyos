package main

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"local/terraform-provider-vyos/internal/catalog"
	"local/terraform-provider-vyos/internal/schema"
)

const overlayDir = "../../schema/overlays"

func TestDummyDefinition(t *testing.T) {
	data, report, err := generate(xmlDir, overlayDir)
	if err != nil {
		t.Fatal(err)
	}
	var defs []schema.Definition
	if err := json.Unmarshal(data, &defs); err != nil {
		t.Fatal(err)
	}
	var dummy *schema.Definition
	for i := range defs {
		if defs[i].Name == "vyos_interface_dummy" {
			dummy = &defs[i]
		}
	}
	if dummy == nil {
		t.Fatal("no dummy interface")
	}
	kinds := map[string]schema.Kind{}
	for name, a := range dummy.Attributes {
		kinds[name] = a.Kind
	}
	want := map[string]schema.Kind{
		"addresses": schema.Set, "description": schema.String, "disable": schema.Flag, "mtu": schema.Int,
		"mac": schema.String, "vrf": schema.String, "ip_disable_forwarding": schema.Flag,
		"ip_source_validation": schema.String, "ipv6_disable_forwarding": schema.Flag,
		"ipv6_address_eui64": schema.Set, "ipv6_address_no_default_link_local": schema.Flag,
	}
	if !reflect.DeepEqual(kinds, want) {
		t.Errorf("got %v", kinds)
	}
	mtu := dummy.Attributes["mtu"]
	if !reflect.DeepEqual(mtu.Constraint.Ranges, [][2]int64{{68, 16000}}) || mtu.Default == nil || *mtu.Default != "1500" {
		t.Errorf("mtu: %+v", mtu)
	}
	key := dummy.Keys[0]
	if key.Name != "name" || !key.Constraint.Check("dum0") || key.Constraint.Check("dum0x") || key.Constraint.Check("xdum0") {
		t.Errorf("key: %+v", key)
	}
	text := strings.Join(report, "\n")
	for _, item := range []string{"mirror: not in", "redirect: not in", "netns: not in", "mac: the node is not in the XML"} {
		if !strings.Contains(text, "vyos_interface_dummy "+item) {
			t.Errorf("the report does not contain %q", item)
		}
	}
}

// This test also fails if a person changes an overlay and does not run "make gen".
func TestOutputIsStable(t *testing.T) {
	first, _, err := generate(xmlDir, overlayDir)
	if err != nil {
		t.Fatal(err)
	}
	second, _, _ := generate(xmlDir, overlayDir)
	file, _ := os.ReadFile("../../" + output)
	if !bytes.Equal(first, second) || !bytes.Equal(first, file) {
		t.Fatal("the definitions are different. Run make gen.")
	}
}

func newGenerator(t *testing.T) *generator {
	t.Helper()
	tree, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	info, err := LoadXML(xmlDir)
	if err != nil {
		t.Fatal(err)
	}
	return &generator{tree: tree, info: info}
}

func TestRules(t *testing.T) {
	g := newGenerator(t)
	one := func(t *testing.T, path, attribute string) *schema.Attribute {
		t.Helper()
		def, err := g.definition([]byte("resource: r\npath: " + path + "\nattributes: { " + attribute + ": { name: x } }"))
		if err != nil {
			t.Fatal(err)
		}
		return def.Attributes["x"]
	}
	t.Run("a range or a pattern is a string", func(t *testing.T) {
		a := one(t, `[interfaces, tunnel, "{name}"]`, "parameters/ipv6/encaplimit")
		if a.Kind != schema.String || !a.Constraint.Check("none") || !a.Constraint.Check("255") || a.Constraint.Check("256") {
			t.Errorf("got %+v", a)
		}
	})
	t.Run("an unknown validator removes the full constraint", func(t *testing.T) {
		c, only := g.constraint("test", Info{Patterns: []string{"a"}, Validators: []schema.Validator{{Name: "unknown"}}})
		if !c.Empty() || only || !strings.Contains(g.report[len(g.report)-1], "unknown") {
			t.Errorf("got %+v, %v", c, g.report)
		}
	})
	t.Run("a pattern that Go cannot compile removes the full constraint", func(t *testing.T) {
		c, _ := g.constraint("test", Info{Patterns: []string{"a", "(?!b)c"}})
		if !c.Empty() {
			t.Errorf("got %+v", c)
		}
	})
	t.Run("a port range is not an integer", func(t *testing.T) {
		c, only := g.constraint("test", Info{Validators: []schema.Validator{{Name: "numeric", Argument: "--allow-range --range 1-65535"}}})
		if !c.Empty() || only {
			t.Errorf("got %+v", c)
		}
	})
	t.Run("many ranges", func(t *testing.T) {
		c, only := g.constraint("test", Info{Validators: []schema.Validator{{Name: "numeric", Argument: "--range 1-2 --range  -5--3"}}})
		if !only || !reflect.DeepEqual(c.Ranges, [][2]int64{{1, 2}, {-5, -3}}) {
			t.Errorf("got %+v", c)
		}
	})
}

func TestIncorrectOverlays(t *testing.T) {
	g := newGenerator(t)
	const dummy = "resource: r\npath: [interfaces, dummy, \"{name}\"]\n"
	for name, tt := range map[string]struct{ text, message string }{
		"unknown attribute": {dummy + "attributes: { ip/absent: {} }", "ip/absent"},
		"unknown path":      {"resource: r\npath: [interfaces, absent]", "interfaces absent"},
		"same name":         {dummy + "attributes: { mtu: {}, mac: { name: mtu } }", `"mtu"`},
		"name of a key":     {dummy + "attributes: { mtu: { name: name } }", `"name"`},
		"node, not a leaf":  {dummy + "attributes: { mirror: {} }", "mirror"},
		"reserved kind":     {dummy + "attributes: { mtu: { kind: map } }", "map"},
		"secret":            {"resource: r\npath: [vpn, ipsec, authentication, psk, \"{name}\"]\nattributes: { secret: {} }", "sensitive"},
		"unknown field":     {dummy + "attributes: { mtu: { requird: true } }", "requird"},
		"key without a tag": {"resource: r\npath: [interfaces, \"{name}\"]", "tag node"},
		"unknown exclusion": {dummy + "exclude: [absent]", "absent"},
		"required flag":     {dummy + "attributes: { disable: { required: true } }", "disable"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := g.definition([]byte(tt.text))
			if err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("got %v", err)
			}
		})
	}
	def, err := g.definition([]byte("resource: r\npath: [vpn, ipsec, authentication, psk, \"{name}\"]\nattributes: { secret: { sensitive: true } }"))
	if err != nil || !def.Attributes["secret"].Sensitive {
		t.Fatalf("got %+v, %v", def, err)
	}
}
