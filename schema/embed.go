// Package upstream contains the VyOS schema files.
package upstream

import _ "embed"

// Tree is the node tree of the reference build (VyOS 1.5, Stream 2026.03).
//
//go:embed upstream/2026.03/tree.json
var Tree []byte
