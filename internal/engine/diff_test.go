package engine

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

func dummy(t testing.TB) *schema.Definition {
	t.Helper()
	defs, err := schema.Load()
	if err != nil {
		t.Fatal(err)
	}
	for i := range defs {
		if defs[i].Name == "vyos_interface_dummy" {
			return &defs[i]
		}
	}
	t.Fatal("no dummy interface")
	return nil
}

func tree(t testing.TB, text string) *Tree {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	result, err := FromJSON(v)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestFromJSON(t *testing.T) {
	empty := &Tree{}
	for text, want := range map[string]*Tree{
		`{"address": "192.0.2.1/32"}`:                   {Children: map[string]*Tree{"address": {Values: []string{"192.0.2.1/32"}}}},
		`{"address": ["192.0.2.1/32", "192.0.2.2/32"]}`: {Children: map[string]*Tree{"address": {Values: []string{"192.0.2.1/32", "192.0.2.2/32"}}}},
		`{"disable": {}}`:                               {Children: map[string]*Tree{"disable": empty}},
		`{"ip": {"disable-forwarding": {}}}`:            {Children: map[string]*Tree{"ip": {Children: map[string]*Tree{"disable-forwarding": empty}}}},
		`{"vif": {"10": {}}}`:                           {Children: map[string]*Tree{"vif": {Children: map[string]*Tree{"10": empty}}}},
		`{}`:                                            empty,
	} {
		if got := tree(t, text); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v", text, got)
		}
	}
	for _, v := range []any{nil, 1.0, []any{1.0}, map[string]any{"a": nil}} {
		if _, err := FromJSON(v); err == nil {
			t.Errorf("%v: expected an error", v)
		}
	}
}

func TestSplit(t *testing.T) {
	def := dummy(t)
	def.Exclude = [][]string{{"netns"}}
	managed, unmanaged := Split(def, tree(t, `{"mtu": "1400", "netns": "x", "mirror": {"ingress": "eth1"},
		"ip": {"disable-forwarding": {}, "other": "1"}, "ipv6": {"address": {}}}`))
	if want := tree(t, `{"mtu": "1400", "ip": {"disable-forwarding": {}}}`); !reflect.DeepEqual(managed, want) {
		t.Errorf("managed: %v", managed.Paths())
	}
	if got := unmanaged.Paths(); !reflect.DeepEqual(got, []string{"ip other", "mirror ingress"}) {
		t.Errorf("unmanaged: %v", got)
	}
}

func text(cmds []client.Command) string {
	var lines []string
	for _, c := range cmds {
		lines = append(lines, c.Op+" "+strings.Join(c.Path, " "))
	}
	return strings.Join(lines, "; ")
}

func TestDiff(t *testing.T) {
	for _, tt := range []struct{ name, current, desired, want string }{
		{"no change", `{"mtu": "1400", "disable": {}}`, `{"mtu": "1400", "disable": {}}`, ""},
		{"no change of a set", `{"address": ["b", "a"]}`, `{"address": ["a", "b"]}`, ""},
		{"new value", `{}`, `{"mtu": "1400"}`, "set B mtu 1400"},
		{"different value", `{"mtu": "1300"}`, `{"mtu": "1400"}`, "set B mtu 1400"},
		{"value removed", `{"mtu": "1300"}`, `{}`, "delete B mtu"},
		{"flag added", `{}`, `{"disable": {}}`, "set B disable"},
		{"flag removed", `{"disable": {}}`, `{}`, "delete B disable"},
		{"one address removed", `{"address": ["a", "b"]}`, `{"address": "a"}`, "delete B address b"},
		{"all addresses removed", `{"address": ["a", "b"]}`, `{}`, "delete B address"},
		{"address replaced", `{"address": "a"}`, `{"address": "b"}`, "delete B address a; set B address b"},
		{"parent removed", `{"ip": {"disable-forwarding": {}, "source-validation": "loose"}}`, `{}`, "delete B ip"},
		{"two levels removed", `{"ipv6": {"address": {"eui64": "a"}}}`, `{}`, "delete B ipv6"},
		{"second level removed", `{"ipv6": {"disable-forwarding": {}, "address": {"eui64": "a"}}}`, `{"ipv6": {"disable-forwarding": {}}}`, "delete B ipv6 address"},
		{"unmanaged node in parent", `{"ip": {"disable-forwarding": {}, "source-validation": "loose", "other": "1"}}`, `{}`,
			"delete B ip disable-forwarding; delete B ip source-validation"},
		{"empty parent stays", `{"ip": {}, "ipv6": {"address": {}}}`, `{}`, ""},
		{"unmanaged node stays", `{"mirror": {"ingress": "eth1"}}`, `{}`, ""},
		{"sorted, delete first", `{"vrf": "x", "description": "d"}`, `{"mtu": "1400", "address": ["b", "a"]}`,
			"delete B description; delete B vrf; set B address a; set B address b; set B mtu 1400"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for range 5 {
				if got := text(Diff(dummy(t), []string{"B"}, tree(t, tt.current), tree(t, tt.desired))); got != tt.want {
					t.Fatalf("got  %s\nwant %s", got, tt.want)
				}
			}
		})
	}
}

func TestRemove(t *testing.T) {
	copied := *dummy(t) // the test changes the definition
	def := &copied
	current := tree(t, `{"hw-id": "x", "mtu": "1400", "ip": {"a": "1", "b": "2"}}`)
	if got := text(Remove(def, []string{"B"}, current)); got != "delete B" {
		t.Errorf("got %s", got)
	}
	def.Keep = [][]string{{"hw-id"}, {"ip", "b"}, {"absent", "x"}}
	if got := text(Remove(def, []string{"B"}, current)); got != "delete B ip a; delete B mtu" {
		t.Errorf("got %s", got)
	}
}
