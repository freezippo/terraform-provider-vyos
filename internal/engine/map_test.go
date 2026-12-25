package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

var eth = []string{"interfaces", "ethernet", "eth1"}

// ethernet is a small definition with VLANs. It does not use the overlays.
func ethernet() *schema.Definition {
	common := func() map[string]*schema.Attribute {
		return map[string]*schema.Attribute{
			"addresses":     {Node: []string{"address"}, Kind: schema.Set},
			"mtu":           {Node: []string{"mtu"}, Kind: schema.Int},
			"description":   {Node: []string{"description"}, Kind: schema.String, Sensitive: true},
			"disable":       {Node: []string{"disable"}, Kind: schema.Flag},
			"ip_adjust_mss": {Node: []string{"ip", "adjust-mss"}, Kind: schema.String},
		}
	}
	def := &schema.Definition{
		Path: []string{"interfaces", "ethernet", "{name}"}, Preset: true,
		Keep: [][]string{{"hw-id"}}, Attributes: common(),
	}
	def.Attributes["vif"] = &schema.Attribute{Node: []string{"vif"}, Kind: schema.Map, Children: common()}
	def.Attributes["pd"] = &schema.Attribute{Node: []string{"dhcpv6-options", "pd"}, Kind: schema.Map, Children: map[string]*schema.Attribute{
		"interface": {Node: []string{"interface"}, Kind: schema.Map, Children: map[string]*schema.Attribute{
			"sla_id": {Node: []string{"sla-id"}, Kind: schema.String},
		}},
	}}
	return def
}

func TestDiffOfMaps(t *testing.T) {
	for _, tt := range []struct{ name, current, desired, want string }{
		{"new entry", `{}`, `{"vif": {"10": {"mtu": "1400"}}}`, "set B vif 10 mtu 1400"},
		{"new empty entry", `{}`, `{"vif": {"10": {}}}`, "set B vif 10"},
		{"empty entry exists", `{"vif": {"10": {}}}`, `{"vif": {"10": {}}}`, ""},
		{"entry removed", `{"vif": {"10": {}, "20": {}}}`, `{"vif": {"10": {}}}`, "delete B vif 20"},
		{"map removed", `{"vif": {"10": {}, "20": {}}}`, `{}`, "delete B vif"},
		{"value removed", `{"vif": {"10": {"mtu": "1400"}}}`, `{"vif": {"10": {}}}`, "delete B vif 10 mtu"},
		{"value changed", `{"vif": {"10": {"mtu": "1400"}, "20": {"mtu": "1"}}}`, `{"vif": {"10": {"mtu": "1300"}, "20": {"mtu": "1"}}}`, "set B vif 10 mtu 1300"},
		{"entry moved", `{"vif": {"10": {"address": "a"}}}`, `{"vif": {"20": {"address": "a"}}}`, "delete B vif 10; set B vif 20 address a"},
		{"address moved", `{"address": "a", "vif": {"10": {"address": "b"}}}`, `{"address": "b", "vif": {"10": {"address": "a"}}}`,
			"delete B address a; delete B vif 10 address b; set B address b; set B vif 10 address a"},
		{"parent in an entry", `{"vif": {"10": {"ip": {"adjust-mss": "1"}, "mirror": {"ingress": "x"}}}}`, `{"vif": {"10": {}}}`, "delete B vif 10 ip"},
		{"empty map node", `{"vif": {}}`, `{}`, ""},
		{"empty map node in a parent", `{"dhcpv6-options": {"pd": {}}}`, `{}`, ""},
		{"map in a map", `{"dhcpv6-options": {"pd": {"0": {"interface": {"eth2": {"sla-id": "1"}, "eth3": {}}}}}}`,
			`{"dhcpv6-options": {"pd": {"0": {"interface": {"eth2": {"sla-id": "2"}}}}}}`,
			"delete B dhcpv6-options pd 0 interface eth3; set B dhcpv6-options pd 0 interface eth2 sla-id 2"},
		{"parent of a map", `{"dhcpv6-options": {"pd": {"0": {}}}}`, `{}`, "delete B dhcpv6-options"},
		{"parent of a map with an unmanaged node", `{"dhcpv6-options": {"pd": {"0": {}}, "duid": "x"}}`, `{}`, "delete B dhcpv6-options pd"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := text(Diff(ethernet(), []string{"B"}, tree(t, tt.current), tree(t, tt.desired))); got != tt.want {
				t.Fatalf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestSplitOfMaps(t *testing.T) {
	managed, unmanaged := Split(ethernet(), tree(t, `{"hw-id": "x", "vif": {"10": {"mtu": "1400", "mirror": {"ingress": "x"}}, "20": {}},
		"dhcpv6-options": {"pd": {}}, "vif-s": {"5": {}}}`))
	same(t, managed, `{"vif": {"10": {"mtu": "1400"}, "20": {}}}`)
	if got := unmanaged.Paths(); !reflect.DeepEqual(got, []string{"vif 10 mirror ingress", "vif-s 5"}) {
		t.Errorf("unmanaged: %v", got)
	}
}

func TestDifferencesOfMaps(t *testing.T) {
	got := differences(ethernet(), tree(t, `{"vif": {"10": {"mtu": "1"}, "20": {}}}`), tree(t, `{"vif": {"10": {"mtu": "2"}, "30": {}}}`))
	if !reflect.DeepEqual(got, []string{"vif 10 mtu", "vif 20", "vif 30"}) {
		t.Errorf("got %v", got)
	}
}

func TestSecretsInMaps(t *testing.T) {
	got := secretValues(ethernet(), eth, tree(t, `{"description": "a", "vif": {"10": {"description": "b", "mtu": "1"}}}`))
	slices.Sort(got)
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("got %v", got)
	}
}

func TestPreset(t *testing.T) {
	s, e, _ := start(t)
	def := ethernet()
	at := func(items ...string) []string { return with(eth, items...) }
	s.Set(at("hw-id", "02:00:00:00:00:01")...)
	s.Set(at("ip")...) // an empty node

	s.FailNextCommit("not possible", 0)
	r, err := e.Create(ctx, def, eth, tree(t, `{"mtu": "1400"}`))
	hasError(t, err, "not possible")
	if r.Exists {
		t.Fatal("the failed operation did not make the entry")
	}
	r, err = e.Create(ctx, def, eth, tree(t, `{"mtu": "1400", "vif": {"10": {}}}`))
	noError(t, err)
	same(t, r.Managed, `{"mtu": "1400", "vif": {"10": {}}}`)
	if len(r.Unmanaged.Paths()) != 0 {
		t.Errorf("unmanaged: %v", r.Unmanaged.Paths())
	}
	if _, err = e.Create(ctx, def, eth, &Tree{}); !errors.Is(err, ErrExists) {
		t.Fatalf("got %v", err)
	}

	other := []string{"interfaces", "ethernet", "eth2"} // the content is not in the definition
	s.Set(with(other, "vif-s", "5", "description", "not mine")...)
	if _, err = e.Create(ctx, def, other, tree(t, `{"mtu": "1400"}`)); !errors.Is(err, ErrExists) {
		t.Fatalf("got %v", err)
	}

	writes := s.Count("/configure")
	_, err = e.Delete(ctx, def, eth)
	noError(t, err)
	if !s.Exists(at("hw-id", "02:00:00:00:00:01")...) || s.Exists(at("mtu")...) || s.Exists(at("vif")...) {
		t.Error("only hw-id must stay")
	}
	_, err = e.Delete(ctx, def, eth)
	noError(t, err)
	if n := s.Count("/configure") - writes; n != 1 {
		t.Errorf("%d configure requests", n)
	}
}
