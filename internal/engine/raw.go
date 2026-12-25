package engine

import (
	"regexp"
	"slices"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
)

// The functions in this file are for a definition with Raw. The resource owns all nodes below its path.

// rawDiff gives the commands that change the tree at the path. Current is nil if the path does not exist.
// The delete commands come before the set commands.
func rawDiff(path []string, current, desired *Tree) []client.Command {
	var deletes, sets []client.Command
	var walk func(path []string, have, want *Tree)
	walk = func(path []string, have, want *Tree) {
		if have != nil && (len(have.Values) > 0 && len(want.Values) == 0 || len(have.Children) > 0 && len(want.Values) > 0) {
			deletes = append(deletes, remove(path, nil)) // a value replaces a node, or a node replaces a value
			have = nil
		}
		if have == nil && len(want.Values)+len(want.Children) == 0 {
			sets = append(sets, set(path, nil))
		}
		if have == nil {
			have = &Tree{}
		}
		for _, value := range sorted(have.Values) {
			if !slices.Contains(want.Values, value) {
				deletes = append(deletes, remove(path, nil, value))
			}
		}
		for _, value := range sorted(want.Values) {
			if !slices.Contains(have.Values, value) {
				sets = append(sets, set(path, nil, value))
			}
		}
		for _, name := range have.names() {
			if want.Get(name) == nil {
				deletes = append(deletes, remove(path, nil, name))
			}
		}
		for _, name := range want.names() {
			walk(with(path, name), have.Get(name), want.Children[name])
		}
	}
	walk(path, current, desired)
	return append(deletes, sets...)
}

// Equal compares two trees. It ignores the sequence of the values.
func Equal(a, b *Tree) bool { return len(rawDifferences("", a, b)) == 0 }

// rawDifferences gives the paths of the nodes that are not the same. It does not give values.
func rawDifferences(path string, a, b *Tree) []string {
	if path == "" {
		path = "."
	}
	if (a == nil) != (b == nil) {
		return []string{path}
	}
	if a == nil {
		return nil
	}
	var result []string
	if !slices.Equal(sorted(a.Values), sorted(b.Values)) {
		result = append(result, path)
	}
	names := append(a.names(), b.names()...)
	slices.Sort(names)
	for _, name := range slices.Compact(names) {
		child := name
		if path != "." {
			child = path + " " + name
		}
		result = append(result, rawDifferences(child, a.Children[name], b.Children[name])...)
	}
	return result
}

var secretName = regexp.MustCompile(`password|passphrase|secret|token|key|psk`)

// rawSecrets gives the values that can be secrets. The names of the nodes are the only information.
// Short values, for example the number in "key-exchange 1", would make the VyOS message incorrect.
func rawSecrets(name string, t *Tree) []string {
	if t == nil {
		return nil
	}
	var result []string
	if secretName.MatchString(name) {
		for _, value := range t.Values {
			if len(value) >= 4 {
				result = append(result, value)
			}
		}
	}
	for _, child := range t.names() {
		result = append(result, rawSecrets(child, t.Children[child])...)
	}
	return result
}
