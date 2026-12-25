package engine

import (
	"slices"
	"strings"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

// Diff gives the commands that change the managed nodes from current to desired.
// The current tree contains all nodes, also the unmanaged nodes.
// The delete commands come before the set commands.
func Diff(def *schema.Definition, base []string, current, desired *Tree) []client.Command {
	if def.Raw {
		return rawDiff(base, current, desired)
	}
	return append(deletes(newLayout(def.Attributes), base, nil, current, desired), sets(def.Attributes, base, current, desired)...)
}

func sets(attributes map[string]*schema.Attribute, base []string, current, desired *Tree) []client.Command {
	var cmds []client.Command
	l := newLayout(attributes)
	for _, key := range sortedKeys(l.leaves) {
		a := l.leaves[key]
		want, have := desired.Get(a.Node...), current.Get(a.Node...)
		if want == nil {
			continue
		}
		if a.Kind == schema.Map {
			for _, name := range want.names() {
				entry := with(with(base, a.Node...), name)
				inside := sets(a.Children, entry, have.Get(name), want.Children[name])
				if len(inside) == 0 && have.Get(name) == nil {
					inside = []client.Command{set(entry, nil)}
				}
				cmds = append(cmds, inside...)
			}
			continue
		}
		if a.Kind == schema.List && !isStart(have, want) {
			have = nil // deletes removes the full leaf
		}
		values := want.Values
		if a.Kind != schema.List {
			values = sorted(values)
		}
		inside := sets(a.Children, with(base, a.Node...), have, want) // only an object has children
		cmds = append(cmds, inside...)
		if len(want.Values)+len(inside) == 0 && have == nil {
			cmds = append(cmds, set(base, a.Node))
		}
		for _, value := range values {
			if have == nil || !slices.Contains(have.Values, value) {
				cmds = append(cmds, set(base, a.Node, value))
			}
		}
	}
	return cmds
}

// isStart tells if the desired list starts with the current values. VyOS adds a new value at the end.
func isStart(have, want *Tree) bool {
	return have == nil || len(have.Values) <= len(want.Values) && slices.Equal(have.Values, want.Values[:len(have.Values)])
}

func deletes(l layout, base, path []string, current, desired *Tree) []client.Command {
	var cmds []client.Command
	for _, name := range current.names() {
		p := with(path, name)
		have, want := current.Children[name], desired.Get(name)
		key := join(p)
		a := l.leaves[key]
		switch {
		case l.parents[key]:
			if want == nil && onlyManaged(l, p, have) {
				cmds = append(cmds, remove(base, p))
			} else {
				cmds = append(cmds, deletes(l, base, p, have, want)...)
			}
		case a == nil || a.Kind == schema.Map && len(have.Children) == 0:
		case want == nil:
			cmds = append(cmds, remove(base, p))
		case a.Kind == schema.Map:
			for _, entry := range have.names() {
				if want.Get(entry) == nil {
					cmds = append(cmds, remove(base, p, entry))
					continue
				}
				cmds = append(cmds, deletes(newLayout(a.Children), with(with(base, p...), entry), nil, have.Children[entry], want.Children[entry])...)
			}
		case a.Kind == schema.Object:
			cmds = append(cmds, deletes(newLayout(a.Children), with(base, p...), nil, have, want)...)
		case a.Kind == schema.List:
			if !isStart(have, want) {
				cmds = append(cmds, remove(base, p))
			}
		case a.Kind == schema.Set:
			for _, value := range sorted(have.Values) {
				if !slices.Contains(want.Values, value) {
					cmds = append(cmds, remove(base, p, value))
				}
			}
		}
	}
	return cmds
}

// onlyManaged tells if the node contains a managed leaf and no other content.
func onlyManaged(l layout, path []string, node *Tree) bool {
	found := false
	for _, name := range node.names() {
		p := with(path, name)
		child := node.Children[name]
		switch key := join(p); {
		case l.leaves[key] != nil:
			found = found || l.leaves[key].Kind != schema.Map || len(child.Children) > 0
		case l.parents[key]:
			if len(child.Children) == 0 {
				continue
			}
			if !onlyManaged(l, p, child) {
				return false
			}
			found = true
		default:
			return false
		}
	}
	return found
}

// Remove gives the commands for a destroy operation. The paths in Keep stay on the router.
// If Preset is true, the entry stays and only its content is removed.
// If Partial is true, only the managed nodes are removed.
func Remove(def *schema.Definition, base []string, current *Tree) []client.Command {
	if def.Partial {
		return deletes(newLayout(def.Attributes), base, nil, current, nil)
	}
	keep := map[string]bool{}
	for _, path := range def.Keep {
		if current.Get(path...) == nil {
			continue
		}
		for i := 1; i < len(path); i++ {
			keep[join(path[:i])] = false // examine the children
		}
		keep[join(path)] = true
	}
	if len(keep) == 0 && !def.Preset {
		return []client.Command{remove(base, nil)}
	}
	var cmds []client.Command
	var walk func(path []string, node *Tree)
	walk = func(path []string, node *Tree) {
		for _, name := range node.names() {
			p := with(path, name)
			all, found := keep[join(p)]
			switch {
			case !found:
				cmds = append(cmds, remove(base, p))
			case !all:
				walk(p, node.Children[name])
			}
		}
	}
	walk(nil, current)
	return cmds
}

func set(base, path []string, value ...string) client.Command {
	return client.Command{Op: "set", Path: with(with(base, path...), value...)}
}

func remove(base, path []string, value ...string) client.Command {
	return client.Command{Op: "delete", Path: with(with(base, path...), value...)}
}

func sorted(values []string) []string {
	values = slices.Clone(values)
	slices.Sort(values)
	return values
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, strings.Compare)
	return keys
}

// differences gives the paths of the managed nodes that are not the same in the two trees.
func differences(def *schema.Definition, a, b *Tree) []string {
	if def.Raw {
		return rawDifferences("", a, b)
	}
	return compare(def.Attributes, "", a, b)
}

func sameValues(a *schema.Attribute, x, y []string) bool {
	if a.Kind != schema.List {
		x, y = sorted(x), sorted(y)
	}
	return slices.Equal(x, y)
}

func compare(attributes map[string]*schema.Attribute, prefix string, a, b *Tree) []string {
	var result []string
	l := newLayout(attributes)
	for _, key := range sortedKeys(l.leaves) {
		attribute := l.leaves[key]
		x, y := a.Get(attribute.Node...), b.Get(attribute.Node...)
		path := prefix + strings.Join(attribute.Node, " ")
		if attribute.Kind != schema.Map {
			if (x == nil) != (y == nil) || x != nil && !sameValues(attribute, x.Values, y.Values) {
				result = append(result, path)
			} else {
				result = append(result, compare(attribute.Children, path+" ", x, y)...)
			}
			continue
		}
		names := append(x.names(), y.names()...)
		slices.Sort(names)
		for _, name := range slices.Compact(names) {
			entry := path + " " + name
			if x.Get(name) == nil || y.Get(name) == nil {
				result = append(result, entry)
			} else {
				result = append(result, compare(attribute.Children, entry+" ", x.Children[name], y.Children[name])...)
			}
		}
	}
	return result
}
