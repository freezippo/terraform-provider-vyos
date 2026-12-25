package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

func load(t *testing.T) []schema.Definition {
	t.Helper()
	t.Chdir("../..")
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var definitions []schema.Definition
	if err := json.Unmarshal(data, &definitions); err != nil {
		t.Fatal(err)
	}
	return definitions
}

// This test fails if a person changes an example or schema/docs.yaml and does not run "make gen".
func TestDocuments(t *testing.T) {
	files, err := documents(load(t))
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		if file, err := os.ReadFile(name); err != nil || string(file) != text {
			t.Errorf("%s: the document is different. Run make gen.", name)
		}
	}
	for _, directory := range []string{docsDir, dataDocsDir, examplesDir} {
		entries, err := os.ReadDir(directory)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			name := filepath.Join(directory, e.Name())
			if e.IsDir() {
				name = filepath.Join(name, "import.sh")
			}
			if _, ok := files[name]; !ok {
				t.Errorf("%s belongs to no resource", name)
			}
		}
	}
}

// All examples, also the examples in the guides, must use attributes that exist.
func TestExamples(t *testing.T) {
	all := map[string]*schema.Definition{configDefinition.Name: &configDefinition}
	definitions := load(t)
	for i := range definitions {
		all[definitions[i].Name] = &definitions[i]
	}
	examples := map[string]string{}
	files, _ := filepath.Glob("examples/*/*/*.tf")
	for _, name := range files {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		examples[name] = string(text)
	}
	for _, name := range pages(t) {
		text, _ := os.ReadFile(name)
		for _, m := range regexp.MustCompile("(?ms)^```hcl\n(.*?)\n```").FindAllStringSubmatch(string(text), -1) {
			examples[name+": "+m[1]] = m[1]
		}
	}
	for name, text := range examples {
		if err := checkExample(text, all); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for text, want := range map[string]string{
		`resource "vyos_interface_ethernet" "a" { nam = "eth0" }`:                                      "has no attribute nam",
		`resource "vyos_interface_ethernet" "a" { vif = { "10" = { adresses = [] } } }`:                "vif.10 has no attribute adresses",
		`resource "vyos_static_route" "a" { next_hop = { "192.0.2.1" = { bfd = { profil = "a" } } } }`: "bfd has no attribute profil",
		`resource "vyos_nothing" "a" {}`:                                                               "there is no resource vyos_nothing",
	} {
		if err := checkExample(text, all); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v", text, err)
		}
	}
}

func pages(t *testing.T) []string {
	t.Helper()
	result := []string{"README.md", "NOTICE.md"}
	for _, pattern := range []string{"docs/*.md", "docs/guides/*.md", "docs/resources/*.md", "docs/data-sources/*.md"} {
		files, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, files...)
	}
	return result
}

// Each relative link must go to a file and a section that exist.
func TestLinks(t *testing.T) {
	t.Chdir("../..")
	code := regexp.MustCompile("(?s)```.*?```|`[^`\n]*`")
	link := regexp.MustCompile(`\]\(([^)\s]+)\)`)
	for _, page := range pages(t) {
		text, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range link.FindAllStringSubmatch(code.ReplaceAllString(string(text), "code"), -1) {
			if strings.Contains(m[1], "://") {
				continue
			}
			file, section, _ := strings.Cut(m[1], "#")
			target := page
			if file != "" {
				target = filepath.Join(filepath.Dir(page), file)
			}
			content, err := os.ReadFile(target)
			if info, statErr := os.Stat(target); statErr == nil && info.IsDir() {
				err = nil
			}
			if err != nil || section != "" && !hasSection(string(content), section) {
				t.Errorf("%s: incorrect link %s", page, m[1])
			}
		}
	}
}

func hasSection(text, section string) bool {
	if strings.Contains(text, `<a id="`+section+`"></a>`) {
		return true
	}
	remove := regexp.MustCompile(`[^\p{L}\p{N} _-]`)
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "#") {
			title := strings.ToLower(strings.TrimSpace(strings.TrimLeft(l, "#")))
			if strings.ReplaceAll(remove.ReplaceAllString(title, ""), " ", "-") == section {
				return true
			}
		}
	}
	return false
}

func TestValues(t *testing.T) {
	for want, c := range map[string]schema.Constraint{
		"Value: `a`":                 {Patterns: []string{`^(?:(a))$`}},
		"Values: `a`, `b` or 1 to 9": {Patterns: []string{`^(?:(a|b))$`}, Ranges: [][2]int64{{1, 9}}},
		"Value: a text with a maximum of 255 characters": {Patterns: []string{`^(?:.{0,255})$`}, Message: "Description too long"},
		"Value: a text that matches `x+`":                {Patterns: []string{`^(?:x+)$`}},
		"Rule: Only letters":                             {Patterns: []string{`^(?:[a-z]+)$`}, Message: "Only letters"},
		"Value: `dum` and a number, for example `dum0`":  {Patterns: []string{`^(?:dum[0-9]+)$`}},
		"Values: an IPv4 address or a domain name":       {Validators: []schema.Validator{{Name: "ipv4-address"}, {Name: "fqdn"}}},
	} {
		if got := values(c); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
