package engine

import (
	"errors"
	"reflect"
	"testing"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

func route() *schema.Definition {
	object := func(name string) *schema.Attribute {
		return &schema.Attribute{Node: []string{name}, Kind: schema.Object, Children: map[string]*schema.Attribute{
			"distance": {Node: []string{"distance"}, Kind: schema.Int, Sensitive: true},
		}}
	}
	return &schema.Definition{Attributes: map[string]*schema.Attribute{
		"blackhole": object("blackhole"), "reject": object("reject"),
		"next_hop": {Node: []string{"next-hop"}, Kind: schema.Map, Children: map[string]*schema.Attribute{"bfd": object("bfd")}},
	}}
}

func TestDiffOfObjects(t *testing.T) {
	for _, tt := range []struct{ name, current, desired, want string }{
		{"new empty object", `{}`, `{"blackhole": {}}`, "set B blackhole"},
		{"new object", `{}`, `{"blackhole": {"distance": "1"}}`, "set B blackhole distance 1"},
		{"value added", `{"blackhole": {}}`, `{"blackhole": {"distance": "1"}}`, "set B blackhole distance 1"},
		{"value removed", `{"blackhole": {"distance": "1"}}`, `{"blackhole": {}}`, "delete B blackhole distance"},
		{"object removed", `{"blackhole": {}}`, `{}`, "delete B blackhole"},
		{"different object", `{"blackhole": {}}`, `{"reject": {}}`, "delete B blackhole; set B reject"},
		{"no change", `{"blackhole": {}}`, `{"blackhole": {}}`, ""},
		{"unmanaged node", `{"blackhole": {"tag": "5"}}`, `{"blackhole": {}}`, ""},
		{"object in a map", `{"next-hop": {"a": {}}}`, `{"next-hop": {"a": {"bfd": {}}, "b": {"bfd": {}}}}`, "set B next-hop a bfd; set B next-hop b bfd"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := text(Diff(route(), []string{"B"}, tree(t, tt.current), tree(t, tt.desired))); got != tt.want {
				t.Fatalf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestLists(t *testing.T) {
	def := &schema.Definition{Attributes: map[string]*schema.Attribute{"servers": {Node: []string{"option", "server"}, Kind: schema.List}}}
	for _, tt := range []struct{ current, desired, want string }{
		{``, `["b", "a"]`, "set B option server b; set B option server a"},
		{`["b", "a"]`, `["b", "a"]`, ""},
		{`["b"]`, `["b", "a"]`, "set B option server a"},
		{`["b", "a"]`, `["a", "b"]`, "delete B option server; set B option server a; set B option server b"},
		{`["b", "a"]`, `["b"]`, "delete B option server; set B option server b"},
		{`["b", "a"]`, ``, "delete B option"},
	} {
		in := func(text string) *Tree {
			if text == "" {
				return &Tree{}
			}
			return tree(t, `{"option": {"server": `+text+`}}`)
		}
		current, desired := in(tt.current), in(tt.desired)
		if got := text(Diff(def, []string{"B"}, current, desired)); got != tt.want {
			t.Errorf("%s to %s: got %s", tt.current, tt.desired, got)
		}
		if same := len(differences(def, current, desired)) == 0; same != (tt.want == "") {
			t.Errorf("%s and %s: same is %v", tt.current, tt.desired, same)
		}
	}
}

func TestPrune(t *testing.T) {
	service := []string{"service", "dhcp-server"}
	base := with(service, "shared-network-name", "lan")
	def := &schema.Definition{Prune: service, Attributes: map[string]*schema.Attribute{"description": {Node: []string{"description"}, Kind: schema.String}}}
	for name, tt := range map[string]struct {
		other      []string
		wantExists bool
	}{
		"last network":   {nil, false},
		"second network": {with(service, "shared-network-name", "wan", "description", "x"), true},
		"other content":  {with(service, "hostfile-update"), true},
	} {
		t.Run(name, func(t *testing.T) {
			s, e, _ := start(t)
			s.Set(with(base, "description", "x")...)
			if tt.other != nil {
				s.Set(tt.other...)
			}
			_, err := e.Delete(ctx, def, base)
			noError(t, err)
			if s.Exists(base...) || s.Exists(service...) != tt.wantExists || tt.other != nil && !s.Exists(tt.other...) {
				t.Error("incorrect content after the delete")
			}
		})
	}
	s, e, _ := start(t)
	_, err := e.Delete(ctx, def, base)
	noError(t, err)
	counts(t, s, 0, 0)
}

func TestSplitAndCompareObjects(t *testing.T) {
	managed, unmanaged := Split(route(), tree(t, `{"blackhole": {}, "reject": {"distance": "1", "tag": "5"}}`))
	same(t, managed, `{"blackhole": {}, "reject": {"distance": "1"}}`)
	if got := unmanaged.Paths(); !reflect.DeepEqual(got, []string{"reject tag"}) {
		t.Errorf("unmanaged: %v", got)
	}
	got := differences(route(), managed, tree(t, `{"reject": {"distance": "2"}}`))
	if !reflect.DeepEqual(got, []string{"blackhole", "reject distance"}) {
		t.Errorf("got %v", got)
	}
	if got := secretValues(route(), eth, managed); !reflect.DeepEqual(got, []string{"1"}) {
		t.Errorf("got %v", got)
	}
}

func TestPartial(t *testing.T) {
	base := []string{"system", "login"}
	def := &schema.Definition{Partial: true, Attributes: map[string]*schema.Attribute{
		"banner": {Node: []string{"banner", "pre-login"}, Kind: schema.String}, "timeout": {Node: []string{"timeout"}, Kind: schema.Int},
		"server": {Node: []string{"radius", "server"}, Kind: schema.Map, Children: map[string]*schema.Attribute{"port": {Node: []string{"port"}, Kind: schema.Int}}},
	}}
	s, e, _ := start(t)
	s.Set(with(base, "user", "vyos")...)
	s.Set(with(base, "banner", "post-login", "x")...)
	result, err := e.Read(ctx, def, base)
	noError(t, err)
	if result.Exists {
		t.Fatal("the nodes of other resources must not make this resource exist")
	}
	result, err = e.Create(ctx, def, base, tree(t, `{"timeout": "600", "banner": {"pre-login": "y"}}`))
	noError(t, err)
	if len(result.Unmanaged.Paths()) != 0 {
		t.Errorf("unmanaged: %v", result.Unmanaged.Paths())
	}
	if _, err = e.Create(ctx, def, base, tree(t, `{"timeout": "700"}`)); !errors.Is(err, ErrExists) {
		t.Errorf("got %v", err)
	}
	s.Set(with(base, "radius", "server", "192.0.2.1", "priority", "5")...)
	result, err = e.Read(ctx, def, base)
	noError(t, err)
	if got := result.Unmanaged.Paths(); !reflect.DeepEqual(got, []string{"radius server 192.0.2.1 priority"}) {
		t.Errorf("unmanaged: %v", got)
	}
	_, err = e.Delete(ctx, def, base)
	noError(t, err)
	if !s.Exists(with(base, "user", "vyos")...) || !s.Exists(with(base, "banner", "post-login", "x")...) ||
		s.Exists(with(base, "timeout")...) || s.Exists(with(base, "banner", "pre-login")...) {
		t.Error("incorrect content after the delete")
	}
	counts(t, s, 2, 2)
}

// The prune path can contain a key.
func TestPruneWithKey(t *testing.T) {
	red := []string{"vrf", "name", "red"}
	static := with(red, "protocols", "static")
	base := with(static, "route", "192.0.2.0/24")
	def := &schema.Definition{Prune: []string{"vrf", "name", "{vrf}", "protocols"},
		Attributes: map[string]*schema.Attribute{"description": {Node: []string{"description"}, Kind: schema.String}}}
	for name, other := range map[string][]string{"last route": nil, "other route": with(static, "route6", "2001:db8::/32"),
		"only a function": with(red, "protocols", "ospf", "redistribute", "connected")} {
		t.Run(name, func(t *testing.T) {
			s, e, _ := start(t)
			s.Set(with(red, "table", "100")...)
			s.Set(with(base, "description", "x")...)
			if other != nil {
				s.Set(other...)
			}
			_, err := e.Delete(ctx, def, base)
			noError(t, err)
			if s.Exists(base...) || s.Exists(with(red, "protocols")...) != (other != nil) || !s.Exists(with(red, "table", "100")...) {
				t.Error("incorrect content after the delete")
			}
		})
	}
}

// VyOS keeps an empty "protocols static" after the removal of the last route. It must not prevent the removal of the VRF.
func TestHasContent(t *testing.T) {
	empty := map[string]any{}
	for name, tt := range map[string]struct {
		tree any
		want bool
	}{
		"empty":           {empty, false},
		"empty value":     {"", false},
		"empty static":    {map[string]any{"static": empty}, false},
		"route":           {map[string]any{"static": map[string]any{"route": map[string]any{"192.0.2.0/24": empty}}}, true},
		"empty protocol":  {map[string]any{"static": empty, "ospf": empty}, true},
		"only a function": {map[string]any{"ospf": map[string]any{"redistribute": map[string]any{"connected": empty}}}, true},
		"value":           {"x", true},
	} {
		t.Run(name, func(t *testing.T) {
			tree, err := FromJSON(tt.tree)
			noError(t, err)
			if got := hasContent(tree); got != tt.want {
				t.Errorf("got %v", got)
			}
		})
	}
	if hasContent(nil) {
		t.Error("an absent node has content")
	}
}
