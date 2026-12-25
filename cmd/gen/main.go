// Command gen joins the upstream VyOS schema with the overlays. It writes the resource definitions
// and the documentation of each resource.
// Run it from the root of the repository.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"go.yaml.in/yaml/v3"

	"github.com/freezippo/terraform-provider-vyos/internal/catalog"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

const (
	output  = "internal/schema/definitions.json"
	docsDir = "docs/resources"
)

func main() {
	data, report, err := generate("schema/upstream/xml/interface-definitions", "schema/overlays", "schema/help.yaml")
	for _, line := range report {
		fmt.Fprintln(os.Stderr, "note:", line)
	}
	if err == nil {
		err = os.WriteFile(output, data, 0o644)
	}
	if err == nil {
		err = writeDocs(data)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func writeDocs(data []byte) error {
	var definitions []schema.Definition
	if err := json.Unmarshal(data, &definitions); err != nil {
		return err
	}
	for _, directory := range []string{docsDir, dataDocsDir} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return err
		}
	}
	files, err := documents(definitions)
	if err != nil {
		return err
	}
	for name, text := range files {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func generate(xmlDir, overlayDir, helpFile string) (data []byte, report []string, err error) {
	tree, err := catalog.Load()
	if err != nil {
		return nil, nil, err
	}
	info, err := LoadXML(xmlDir)
	if err != nil {
		return nil, nil, err
	}
	files, err := filepath.Glob(filepath.Join(overlayDir, "*.yaml"))
	if err != nil {
		return nil, nil, err
	}
	sort.Strings(files)
	text, err := os.ReadFile(helpFile)
	if err != nil {
		return nil, nil, err
	}
	g := &generator{tree: tree, info: info}
	if err := yaml.Unmarshal(text, &g.help); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", helpFile, err)
	}
	definitions := []*schema.Definition{}
	names := map[string]bool{}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			return nil, g.report, err
		}
		def, err := g.definition(text)
		if err != nil {
			return nil, g.report, fmt.Errorf("%s: %w", file, err)
		}
		if names[def.Name] {
			return nil, g.report, fmt.Errorf("%s: a different overlay contains %s", file, def.Name)
		}
		names[def.Name] = true
		definitions = append(definitions, def)
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", " ")
	if err := encoder.Encode(definitions); err != nil {
		return nil, g.report, err
	}
	return out.Bytes(), g.report, nil
}
