package engine

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

func TestRawDiff(t *testing.T) {
	for _, tt := range []struct{ name, current, desired, want string }{
		{"no change", `{"a": ["1", "2"], "b": {}}`, `{"a": ["2", "1"], "b": {}}`, ""},
		{"new path", ``, `{}`, "set B"},
		{"new value", ``, `"1"`, "set B 1"},
		{"new tree", ``, `{"a": {"b": {"c": "1"}, "d": {}}}`, "set B a b c 1; set B a d"},
		{"different value", `{"a": "1"}`, `{"a": "2"}`, "delete B a 1; set B a 2"},
		{"one value removed", `{"a": ["1", "2"]}`, `{"a": "1"}`, "delete B a 2"},
		{"highest node removed", `{"a": {"b": {"c": "1"}}, "d": {}}`, `{"d": {}}`, "delete B a"},
		{"content removed", `{"a": {"b": "1", "c": {}}}`, `{"a": {}}`, "delete B a b; delete B a c"},
		{"all removed", `{"a": "1", "b": {}}`, `{}`, "delete B a; delete B b"},
		{"empty node filled", `{"a": {}}`, `{"a": {"b": "1"}}`, "set B a b 1"},
		{"value becomes node", `{"a": "1"}`, `{"a": {"b": {}}}`, "delete B a; set B a b"},
		{"node becomes value", `{"a": {"b": {}}}`, `{"a": "1"}`, "delete B a; set B a 1"},
		{"all deletes first", `{"a": "1", "z": {}}`, `{"a": "2", "b": {}}`, "delete B z; delete B a 1; set B a 2; set B b"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var current *Tree
			if tt.current != "" {
				current = tree(t, tt.current)
			}
			if got := text(rawDiff([]string{"B"}, current, tree(t, tt.desired))); got != tt.want {
				t.Fatalf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

// randomTree makes a tree where the first letter of a name selects the type: v (values) or n (node).
func randomTree(r *rand.Rand, depth int) *Tree {
	t := &Tree{Children: map[string]*Tree{}}
	for i := range r.IntN(4) {
		if depth == 0 || r.IntN(2) == 0 {
			values := []string{}
			for v := range 3 {
				if r.IntN(2) == 0 {
					values = append(values, fmt.Sprint(v))
				}
			}
			if len(values) > 0 {
				t.Children[fmt.Sprintf("v%d", i)] = &Tree{Values: values}
			}
			continue
		}
		t.Children[fmt.Sprintf("n%d", i)] = randomTree(r, depth-1)
	}
	return t
}

// apply does the commands as VyOS does: an empty parent stays, but a leaf without values does not.
func apply(root *Tree, path []string, add bool) {
	last := len(path) - 1
	parent := path[:last]
	value := len(parent) > 0 && strings.HasPrefix(parent[len(parent)-1], "v")
	node := root.Get(parent...)
	switch {
	case add && value:
		var values []string
		if node != nil {
			values = node.Values
		}
		root.Set(parent, append(values, path[last])...)
	case add && node.Get(path[last]) == nil:
		root.Set(path)
	case !add && value:
		var values []string
		for _, v := range node.Values {
			if v != path[last] {
				values = append(values, v)
			}
		}
		if len(values) == 0 {
			delete(root.Get(parent[:last-1]...).Children, parent[last-1])
		} else {
			node.Values = values
		}
	case !add:
		delete(node.Children, path[last])
	}
}

func TestRawDiffGivesTheDesiredTree(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		current, desired := &Tree{}, &Tree{}
		current.put([]string{"B"}, randomTree(r, 3))
		desired.put([]string{"B"}, randomTree(r, 3))
		cmds := rawDiff([]string{"B"}, current.Get("B"), desired.Get("B"))
		for _, c := range cmds {
			apply(current, c.Path, c.Op == "set")
		}
		if d := rawDifferences("", current, desired); len(d) > 0 {
			t.Fatalf("%s: different: %v", text(cmds), d)
		}
		if again := rawDiff([]string{"B"}, current.Get("B"), desired.Get("B")); len(again) > 0 {
			t.Fatalf("second difference: %s", text(again))
		}
	}
}

func TestRawEngine(t *testing.T) {
	s, e, _ := start(t)
	def := &schema.Definition{Name: "vyos_config", Raw: true}
	s.Set("interfaces", "dummy", "dummy", "description", "x") // the tag value is the same as the node name
	s.Set("system", "host-name", "r1")
	for _, tt := range []struct {
		path string
		want string
	}{
		{"system host-name", `"r1"`},
		{"interfaces dummy", `{"dummy": {"description": "x"}}`},
		{"interfaces dummy dummy", `{"description": "x"}`},
		{"interfaces dummy dummy description", `"x"`},
	} {
		r, err := e.Read(ctx, def, strings.Fields(tt.path))
		noError(t, err)
		if !r.Exists {
			t.Fatalf("%s must exist", tt.path)
		}
		same(t, r.Managed, tt.want)
	}
	for _, path := range []string{"interfaces dummy dum1", "vpn ipsec"} {
		if r, err := e.Read(ctx, def, strings.Fields(path)); err != nil || r.Exists {
			t.Fatalf("%s: got %+v, %v", path, r, err)
		}
	}

	r, err := e.Create(ctx, def, dum, tree(t, `{"address": ["192.0.2.1/32", "192.0.2.2/32"], "mtu": "1400", "ip": {}}`))
	noError(t, err)
	same(t, r.Managed, `{"address": ["192.0.2.1/32", "192.0.2.2/32"], "mtu": "1400", "ip": {}}`)
	r, err = e.Update(ctx, def, dum, tree(t, `{"mtu": "1500"}`))
	noError(t, err)
	same(t, r.Managed, `{"mtu": "1500"}`)
	_, err = e.Delete(ctx, def, dum)
	noError(t, err)
	if s.Exists(dum...) || !s.Exists("interfaces", "dummy", "dummy") {
		t.Error("only dum0 must be absent")
	}
}

func TestRawSecrets(t *testing.T) {
	got := rawSecrets("psk", tree(t, `{"id": "name", "secret": "long-1", "key-exchange": "1", "user": {"encrypted-password": "long-2"}, "x509": {"passphrase": "long-3"}, "influxdb": {"token": "long-4"}}`))
	if !reflect.DeepEqual(got, []string{"long-4", "long-1", "long-2", "long-3"}) {
		t.Errorf("got %v", got)
	}
	if got := rawSecrets("secret", tree(t, `"long-1"`)); !reflect.DeepEqual(got, []string{"long-1"}) {
		t.Errorf("got %v", got)
	}
}
