package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

const xmlDir = "../../schema/upstream/xml/interface-definitions"

func TestLoadXML(t *testing.T) {
	info, err := LoadXML(xmlDir)
	if err != nil {
		t.Fatal(err)
	}
	mtu := info["interfaces/dummy/mtu"]
	want := []schema.Validator{{Name: "numeric", Argument: "--range 68-16000"}}
	if mtu.Help != "Maximum Transmission Unit (MTU)" || !reflect.DeepEqual(mtu.Validators, want) {
		t.Errorf("mtu: %+v", mtu)
	}
	if d := info["interfaces/dummy/description"]; !reflect.DeepEqual(d.Patterns, []string{".{0,255}"}) {
		t.Errorf("description: %+v", d)
	}
	if d := info["interfaces/dummy"]; !reflect.DeepEqual(d.Patterns, []string{"dum[0-9]+"}) {
		t.Errorf("dummy: %+v", d)
	}
	// The constraint of vrf comes from an #include in <properties>.
	if v := info["interfaces/dummy/vrf"]; !v.constrained() {
		t.Errorf("vrf: %+v", v)
	}
	if _, ok := info["interfaces/dummy/mac"]; ok {
		t.Error("mac is now in the XML. Correct the plan and the report test.")
	}
}

func TestIncludeInConstraint(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"a.xml.in":          "<interfaceDefinition>\n<syntaxVersion component='a' version='1'/>\n<leafNode name=\"x\">\n<properties>\n<constraint>\n  #include <include/one.xml.i>\n</constraint>\n</properties>\n</leafNode>\n</interfaceDefinition>\n",
		"include/one.xml.i": "<!-- one -->\n#include <include/two.xml.i>\n",
		"include/two.xml.i": "<regex>two</regex>\n",
	}
	if err := os.Mkdir(filepath.Join(dir, "include"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	info, err := LoadXML(dir)
	if err != nil || !reflect.DeepEqual(info["x"].Patterns, []string{"two"}) {
		t.Fatalf("got %+v, %v", info, err)
	}
}
