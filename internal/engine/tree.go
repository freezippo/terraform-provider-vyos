// Package engine compares configuration trees and changes the router configuration.
package engine

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"local/terraform-provider-vyos/internal/schema"
)

// Tree has the same structure as the result of showConfig. A tag value is a child name.
// A flag, or a tag entry without content, is a Tree without values and children.
type Tree struct {
	Values   []string
	Children map[string]*Tree
}

// FromJSON changes the result of showConfig to a Tree.
func FromJSON(v any) (*Tree, error) {
	switch v := v.(type) {
	case string:
		return &Tree{Values: []string{v}}, nil
	case []any:
		t := &Tree{}
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("a list contains an item of type %T", item)
			}
			t.Values = append(t.Values, s)
		}
		return t, nil
	case map[string]any:
		t := &Tree{}
		for name, item := range v {
			child, err := FromJSON(item)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			t.put([]string{name}, child)
		}
		return t, nil
	default:
		return nil, fmt.Errorf("unknown data type %T", v)
	}
}

// Get gives the node, or nil.
func (t *Tree) Get(path ...string) *Tree {
	for _, name := range path {
		if t == nil {
			return nil
		}
		t = t.Children[name]
	}
	return t
}

// Set adds a node with these values. A flag has no values.
func (t *Tree) Set(path []string, values ...string) {
	t.put(path, &Tree{Values: values})
}

func (t *Tree) put(path []string, node *Tree) {
	for i, name := range path {
		if t.Children == nil {
			t.Children = map[string]*Tree{}
		}
		if i == len(path)-1 {
			t.Children[name] = node
			return
		}
		if t.Children[name] == nil {
			t.Children[name] = &Tree{}
		}
		t = t.Children[name]
	}
}

func (t *Tree) names() []string {
	if t == nil {
		return nil
	}
	names := make([]string, 0, len(t.Children))
	for name := range t.Children {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Paths gives the path of each node that has no children. The names are separated by spaces.
func (t *Tree) Paths() []string {
	var result []string
	for _, name := range t.names() {
		child := t.Children[name]
		if len(child.Children) == 0 {
			result = append(result, name)
			continue
		}
		for _, path := range child.Paths() {
			result = append(result, name+" "+path)
		}
	}
	return result
}

// layout tells which nodes a definition contains.
type layout struct {
	leaves  map[string]*schema.Attribute
	parents map[string]bool
	exclude map[string]bool
}

func newLayout(def *schema.Definition) layout {
	l := layout{leaves: map[string]*schema.Attribute{}, parents: map[string]bool{}, exclude: map[string]bool{}}
	for _, a := range def.Attributes {
		l.leaves[join(a.Node)] = a
		for i := 1; i < len(a.Node); i++ {
			l.parents[join(a.Node[:i])] = true
		}
	}
	for _, path := range def.Exclude {
		l.exclude[join(path)] = true
	}
	return l
}

func join(path []string) string { return strings.Join(path, "/") }

func with(path []string, items ...string) []string {
	return append(slices.Clone(path), items...)
}

// Split separates the nodes in the definition from the other nodes. It ignores the paths in Exclude.
// It also ignores an empty parent node: VyOS keeps this node after it removes the last child.
func Split(def *schema.Definition, t *Tree) (managed, unmanaged *Tree) {
	managed, unmanaged = &Tree{}, &Tree{}
	l := newLayout(def)
	var walk func(path []string, node *Tree)
	walk = func(path []string, node *Tree) {
		for _, name := range node.names() {
			p, child := with(path, name), node.Children[name]
			switch key := join(p); {
			case l.exclude[key]:
			case l.leaves[key] != nil:
				managed.put(p, child)
			case l.parents[key]:
				walk(p, child)
			default:
				unmanaged.put(p, child)
			}
		}
	}
	walk(nil, t)
	return managed, unmanaged
}
