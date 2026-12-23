package catalog

import "testing"

func TestLoad(t *testing.T) {
	root, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	dummy := root.Find([]string{"interfaces", "dummy"})
	if dummy == nil || dummy.Type != Tag {
		t.Fatalf("got %+v", dummy)
	}
	if n := dummy.Find([]string{"address"}); n.Type != Leaf || !n.Multi {
		t.Errorf("address: %+v", n)
	}
	if n := dummy.Find([]string{"disable"}); n.Type != Leaf || !n.Valueless {
		t.Errorf("disable: %+v", n)
	}
	if n := dummy.Find([]string{"mtu"}); n.Default == nil || *n.Default != "1500" {
		t.Errorf("mtu: %+v", n)
	}
	if n := root.Find([]string{"interfaces", "absent", "more"}); n != nil {
		t.Errorf("absent path: %+v", n)
	}
}
