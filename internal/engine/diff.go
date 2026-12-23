package engine

import (
	"slices"
	"strings"

	"local/terraform-provider-vyos/internal/client"
	"local/terraform-provider-vyos/internal/schema"
)

// Diff gives the commands that change the managed nodes from current to desired.
// The current tree contains all nodes, also the unmanaged nodes.
// The delete commands come before the set commands.
func Diff(def *schema.Definition, base []string, current, desired *Tree) []client.Command {
	l := newLayout(def)
	cmds := deletes(l, base, nil, current, desired)
	for _, key := range sortedKeys(l.leaves) {
		path := l.leaves[key].Node
		want, have := desired.Get(path...), current.Get(path...)
		if want == nil {
			continue
		}
		if len(want.Values) == 0 && have == nil {
			cmds = append(cmds, set(base, path))
		}
		for _, value := range sorted(want.Values) {
			if have == nil || !slices.Contains(have.Values, value) {
				cmds = append(cmds, set(base, path, value))
			}
		}
	}
	return cmds
}

func deletes(l layout, base, path []string, current, desired *Tree) []client.Command {
	var cmds []client.Command
	for _, name := range current.names() {
		p := with(path, name)
		have, want := current.Children[name], desired.Get(name)
		key := join(p)
		switch {
		case l.parents[key]:
			if want == nil && onlyManaged(l, p, have) {
				cmds = append(cmds, remove(base, p))
			} else {
				cmds = append(cmds, deletes(l, base, p, have, want)...)
			}
		case l.leaves[key] == nil:
		case want == nil:
			cmds = append(cmds, remove(base, p))
		case l.leaves[key].Kind == schema.Set:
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
		switch key := join(p); {
		case l.leaves[key] != nil:
			found = true
		case l.parents[key]:
			child := node.Children[name]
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
func Remove(def *schema.Definition, base []string, current *Tree) []client.Command {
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
	if len(keep) == 0 {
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
	var result []string
	l := newLayout(def)
	for _, key := range sortedKeys(l.leaves) {
		x, y := a.Get(l.leaves[key].Node...), b.Get(l.leaves[key].Node...)
		if (x == nil) != (y == nil) || x != nil && !slices.Equal(sorted(x.Values), sorted(y.Values)) {
			result = append(result, strings.Join(l.leaves[key].Node, " "))
		}
	}
	return result
}
