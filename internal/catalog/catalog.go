// Package catalog loads the VyOS node tree. The generator and the simulated server use it.
package catalog

import (
	"encoding/json"
	"fmt"
	"sync"

	upstream "github.com/freezippo/terraform-provider-vyos/schema"
)

// Node types.
const (
	Leaf  = "leaf"
	Tag   = "tag"
	Other = "other"
)

// Node is one node of the VyOS configuration schema.
type Node struct {
	Type      string
	Multi     bool
	Valueless bool
	Default   *string
	Children  map[string]*Node
}

// UnmarshalJSON reads the format of cache.py. The properties are in the node_data key.
// All other keys are children.
func (n *Node) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	var info struct {
		Type      string  `json:"node_type"`
		Multi     bool    `json:"multi"`
		Valueless bool    `json:"valueless"`
		Default   *string `json:"default_value"`
	}
	if err := json.Unmarshal(raw["node_data"], &info); err != nil {
		return fmt.Errorf("node_data: %w", err)
	}
	delete(raw, "node_data")
	*n = Node{Type: info.Type, Multi: info.Multi, Valueless: info.Valueless, Default: info.Default, Children: map[string]*Node{}}
	for name, value := range raw {
		child := &Node{}
		if err := json.Unmarshal(value, child); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		n.Children[name] = child
	}
	return nil
}

// Load reads the embedded node tree. All callers get the same tree, thus do not change it.
var Load = sync.OnceValues(func() (*Node, error) {
	root := &Node{}
	if err := json.Unmarshal(upstream.Tree, root); err != nil {
		return nil, fmt.Errorf("cannot read the node tree: %w", err)
	}
	return root, nil
})

// Find gives the node, or nil. The path does not include tag values.
func (n *Node) Find(path []string) *Node {
	for _, name := range path {
		if n == nil {
			return nil
		}
		n = n.Children[name]
	}
	return n
}
