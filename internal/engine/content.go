package engine

import "strings"

// hasContent tells if an excluded path contains configuration of a different resource. VyOS keeps the empty node
// "protocols static" after the removal of the last route in a VRF, and no resource can remove it. Each other empty
// node counts as content, because it can have a function, for example "ospf redistribute connected".
func hasContent(t *Tree) bool {
	if t == nil {
		return false
	}
	for name, child := range t.Children {
		if name != "static" || len(child.Children)+len(child.Values) > 0 {
			return true
		}
	}
	return strings.Join(t.Values, "") != "" // VyOS can keep a leaf with an empty value
}
