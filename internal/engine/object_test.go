package engine

import (
	"reflect"
	"testing"

	"local/terraform-provider-vyos/internal/schema"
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
