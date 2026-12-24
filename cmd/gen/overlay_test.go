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

func TestDocuments(t *testing.T) {
	data, _, err := generate(xmlDir, overlayDir)
	if err != nil {
		t.Fatal(err)
	}
	var defs []schema.Definition
	if err := json.Unmarshal(data, &defs); err != nil {
		t.Fatal(err)
	}
	for i := range defs {
		text := document(&defs[i])
		file, err := os.ReadFile("../../" + docFile(&defs[i]))
		if err != nil || string(file) != text {
			t.Errorf("%s: the document is different. Run make gen.", defs[i].Name)
		}
		for _, line := range strings.Split(text, "\n") {
			if n := strings.Count(line, "|") - strings.Count(line, `\|`); strings.HasPrefix(line, "|") && n != 4 {
				t.Errorf("%s: incorrect table line: %s", defs[i].Name, line)
			}
		}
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
	t.Run("a number that is not negative", func(t *testing.T) {
		c, only := g.constraint("test", Info{Validators: []schema.Validator{{Name: "numeric", Argument: "--non-negative"}}})
		if !only || !c.Check("0") || c.Check("-1") {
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

func TestMapOverlay(t *testing.T) {
	g := newGenerator(t)
	def, err := g.definition([]byte(`
resource: r
path: [interfaces, ethernet, "{name}"]
preset: true
keep: [hw-id]
common: &common
  address: { name: addresses }
  ip/adjust-mss: {}
attributes:
  <<: *common
  dhcpv6-options/pd:
    attributes:
      length: {}
      interface: { attributes: { sla-id: {} } }
  vif: { attributes: { <<: *common, egress-qos: {} } }
`))
	if err != nil {
		t.Fatal(err)
	}
	if !def.Preset || len(def.Attributes) != 4 {
		t.Errorf("got %+v", def)
	}
	vif := def.Attributes["vif"]
	if vif.Kind != schema.Map || !vif.Key.Check("4094") || vif.Key.Check("4095") || len(vif.Children) != 3 {
		t.Errorf("vif: %+v", vif)
	}
	if mss := vif.Children["ip_adjust_mss"]; mss == nil || !reflect.DeepEqual(mss.Node, []string{"ip", "adjust-mss"}) || mss.Help == "" {
		t.Errorf("mss: %+v", mss)
	}
	pd := def.Attributes["dhcpv6_options_pd"]
	if !reflect.DeepEqual(pd.Node, []string{"dhcpv6-options", "pd"}) || pd.Children["interface"].Children["sla_id"] == nil {
		t.Errorf("pd: %+v", pd)
	}
	text := strings.Join(g.report, "\n") + "\n"
	for item, want := range map[string]bool{
		"vif/mirror": true, "vif/ip/arp-cache-timeout": true, "dhcpv6-options/pd/interface/address": true, "vif-s": true,
		"vif": false, "vif/address": false, "hw-id": false,
	} {
		if strings.Contains(text, "r "+item+": not in the overlay\n") != want {
			t.Errorf("report of %s: want %v", item, want)
		}
	}
}

func TestObjectOverlay(t *testing.T) {
	g := newGenerator(t)
	def, err := g.definition([]byte(route + `attributes:
  blackhole: { attributes: { distance: {} } }
  next-hop: { attributes: { bfd: { attributes: { multi-hop/source-address: {} } } } }`))
	if err != nil {
		t.Fatal(err)
	}
	blackhole, bfd := def.Attributes["blackhole"], def.Attributes["next_hop"].Children["bfd"]
	if blackhole.Kind != schema.Object || blackhole.Key != nil || !reflect.DeepEqual(blackhole.Children["distance"].Node, []string{"distance"}) {
		t.Errorf("got %+v", blackhole)
	}
	if bfd.Kind != schema.Object || !reflect.DeepEqual(bfd.Children["multi_hop_source_address"].Node, []string{"multi-hop", "source-address"}) {
		t.Errorf("got %+v", bfd)
	}
	text := strings.Join(g.report, "\n")
	for _, item := range []string{"blackhole/tag", "next-hop/bfd/profile", "reject"} {
		if !strings.Contains(text, "r "+item+": not in the overlay") {
			t.Errorf("the report does not contain %s", item)
		}
	}
}

const route = "resource: r\npath: [protocols, static, route, \"{prefix}\"]\n"

func TestIncorrectOverlays(t *testing.T) {
	g := newGenerator(t)
	const dummy = "resource: r\npath: [interfaces, dummy, \"{name}\"]\n"
	const ethernet = "resource: r\npath: [interfaces, ethernet, \"{name}\"]\n"
	for name, tt := range map[string]struct{ text, message string }{
		"unknown attribute":  {dummy + "attributes: { ip/absent: {} }", "ip/absent"},
		"unknown path":       {"resource: r\npath: [interfaces, absent]", "interfaces absent"},
		"same name":          {dummy + "attributes: { mtu: {}, mac: { name: mtu } }", `"mtu"`},
		"name of a key":      {dummy + "attributes: { mtu: { name: name } }", `"name"`},
		"node, not a leaf":   {dummy + "attributes: { mirror: {} }", "mirror"},
		"tag, no entry":      {ethernet + "attributes: { vif: {} }", "vif: write the nodes"},
		"through a tag":      {ethernet + "attributes: { vif/address: {} }", "goes through a tag node"},
		"entry of a leaf":    {ethernet + "attributes: { mtu: { attributes: { a: {} } } }", "not possible for a leaf"},
		"same entry name":    {ethernet + "attributes: { vif: { attributes: { mtu: {}, mac: { name: mtu } } } }", "vif/mtu and vif/mac"},
		"absent in entry":    {ethernet + "attributes: { vif: { attributes: { absent: {} } } }", "vif/absent"},
		"sensitive map":      {ethernet + "attributes: { vif: { sensitive: true, attributes: { mtu: {} } } }", "not possible for a node that is not a leaf"},
		"secret in entry":    {"resource: r\npath: [vpn, ipsec, authentication]\nattributes: { psk: { attributes: { secret: {} } } }", "psk/secret can be a secret"},
		"flat and object":    {route + "attributes: { blackhole/tag: {}, blackhole: { attributes: { distance: {} } } }", "in the attributes of blackhole"},
		"empty object":       {route + "attributes: { blackhole: { attributes: {} } }", "blackhole: write the nodes"},
		"sensitive object":   {route + "attributes: { blackhole: { sensitive: true, attributes: { tag: {} } } }", "not possible for a node"},
		"int with a rule":    {dummy + "attributes: { description: { kind: int } }", "cannot become int"},
		"help in the XML":    {dummy + "attributes: { description: { help: text } }", "Remove help"},
		"any value, no rule": {dummy + "attributes: { mac: { any_value: true } }", "Remove any_value"},
		"list of one value":  {dummy + "attributes: { mtu: { kind: list } }", "cannot become list"},
		"prune, not a start": {route + "prune: protocols/bgp", "the start of the path"},
		"prune, full path":   {"resource: r\npath: [service, dns, forwarding]\nprune: service/dns/forwarding", "the start of the path"},
		"partial and prune":  {"resource: r\npath: [system, login]\npartial: true\nprune: system", "partial is not possible"},
		"prune and preset":   {ethernet + "preset: true\nprune: interfaces", "together with preset"},
		"preset, no key":     {"resource: r\npath: [interfaces]\npreset: true", "preset"},
		"reserved kind":      {dummy + "attributes: { mtu: { kind: map } }", "map"},
		"secret":             {"resource: r\npath: [vpn, ipsec, authentication, psk, \"{name}\"]\nattributes: { secret: {} }", "sensitive"},
		"unknown field":      {dummy + "attributes: { mtu: { requird: true } }", "requird"},
		"key without a tag":  {"resource: r\npath: [interfaces, \"{name}\"]", "tag node"},
		"unknown exclusion":  {dummy + "exclude: [absent]", "absent"},
		"required flag":      {dummy + "attributes: { disable: { required: true } }", "disable"},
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
