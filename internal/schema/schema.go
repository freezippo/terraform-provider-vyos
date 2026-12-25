// Package schema contains the resource definitions that cmd/gen writes.
package schema

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed definitions.json
var definitions []byte

// Kind selects the OpenTofu type of an attribute.
type Kind string

const (
	String Kind = "string"
	Int    Kind = "int"
	Flag   Kind = "flag"
	Set    Kind = "set"
	List   Kind = "list"   // many values with a sequence, for example DNS servers
	Map    Kind = "map"    // a tag node. Children contains the attributes of one entry.
	Object Kind = "object" // a node that has a function without content, for example "blackhole"
)

// Definition describes one resource type.
type Definition struct {
	Name       string                `json:"name"`
	Path       []string              `json:"path"` // "{name}" is a key attribute
	Help       string                `json:"help"`
	Keys       []Key                 `json:"keys"`
	Attributes map[string]*Attribute `json:"attributes"`
	Exclude    [][]string            `json:"exclude,omitempty"` // paths of other resource types
	Keep       [][]string            `json:"keep,omitempty"`    // paths that a destroy operation keeps
	Preset     bool                  `json:"preset,omitempty"`  // VyOS makes the entry itself, for example "eth1"
	Prune      []string              `json:"prune,omitempty"`   // a destroy operation removes this path if it has no other content
	Partial    bool                  `json:"partial,omitempty"` // the path belongs to many resources. This one owns only its attributes.
	Raw        bool                  `json:"-"`                 // the resource owns the full path (vyos_config)
}

// Key is an attribute that is a part of the VyOS path.
type Key struct {
	Name       string     `json:"name"`
	Help       string     `json:"help"`
	Constraint Constraint `json:"constraint"`
}

// Attribute connects an OpenTofu attribute to a VyOS node.
type Attribute struct {
	Node       []string              `json:"node"` // relative to the parent
	Kind       Kind                  `json:"kind"`
	Required   bool                  `json:"required,omitempty"`
	ReadOnly   bool                  `json:"-"` // only in the documentation of a data source
	Sensitive  bool                  `json:"sensitive,omitempty"`
	Help       string                `json:"help"`
	Default    *string               `json:"default,omitempty"`
	Constraint Constraint            `json:"constraint"`
	Key        *Constraint           `json:"key,omitempty"`      // map: the constraint of the tag value
	Children   map[string]*Attribute `json:"children,omitempty"` // object and map: the nodes are relative to the node or the entry
}

// KeyName gives the name of the key attribute if the path item is a key, for example "{name}".
func KeyName(item string) (string, bool) {
	if len(item) > 2 && item[0] == '{' && item[len(item)-1] == '}' {
		return item[1 : len(item)-1], true
	}
	return "", false
}

// Load reads the embedded definitions.
var Load = sync.OnceValues(func() ([]Definition, error) {
	var result []Definition
	if err := json.Unmarshal(definitions, &result); err != nil {
		return nil, fmt.Errorf("cannot read the resource definitions: %w", err)
	}
	return result, nil
})
