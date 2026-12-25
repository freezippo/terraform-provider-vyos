package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"

	"github.com/freezippo/terraform-provider-vyos/internal/provider"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

const (
	dataDocsDir     = "docs/data-sources"
	dataExamplesDir = "examples/data-sources"
)

// isDataSource examines a name with the format data.vyos_...
func isDataSource(data metadata, name string) bool {
	name, ok := strings.CutPrefix(name, "data.")
	return ok && slices.ContainsFunc(data.DataSources, func(p *page) bool { return p.Name == name })
}

// dataSourceDocuments adds the pages of the data sources. The attributes come from the Go code of the provider.
func dataSourceDocuments(data metadata, resources map[string]*schema.Definition, files map[string]string) error {
	ctx := context.Background()
	pages := map[string]*page{}
	for _, p := range data.DataSources {
		pages[p.Name] = p
	}
	for _, make := range provider.New().DataSources(ctx) {
		source := make()
		var name datasource.MetadataResponse
		var content datasource.SchemaResponse
		source.Metadata(ctx, datasource.MetadataRequest{}, &name)
		source.Schema(ctx, datasource.SchemaRequest{}, &content)
		p := pages[name.TypeName]
		if p == nil || p.Description == "" || p.Category == "" {
			return fmt.Errorf("%s: no description or category of the data source %s", metadataFile, name.TypeName)
		}
		delete(pages, name.TypeName)
		for _, other := range p.Related {
			if resources[other] == nil && !isDataSource(data, other) {
				return fmt.Errorf("%s: %s refers to %s, which does not exist", metadataFile, p.Name, other)
			}
		}
		example, err := os.ReadFile(filepath.Join(dataExamplesDir, p.Name, "data-source.tf"))
		if err != nil {
			return err
		}
		p.example = strings.TrimSpace(string(example))
		if err := checkExample(p.example, resources); err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		attributes, err := dataAttributes(content.Schema.Attributes)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		files[filepath.Join(dataDocsDir, pageFile(p.Name))] = dataSourceDocument(p, attributes)
	}
	for name := range pages {
		return fmt.Errorf("%s: there is no data source %s", metadataFile, name)
	}
	return nil
}

func dataSourceDocument(p *page, attributes map[string]*schema.Attribute) string {
	var out strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&out, format+"\n", args...) }
	summary, _, _ := strings.Cut(oneLine(p.Description), ". ")
	line("---\npage_title: %q\nsubcategory: %q\ndescription: |-\n  %s.\n---\n", p.Name+" Data Source", p.Category, strings.TrimRight(summary, "."))
	line("%s\n\n# %s (Data Source)\n\n%s\n", generated, p.Name, strings.TrimSpace(p.Description))
	for _, text := range p.Warnings {
		line("> **Warning:** %s\n", oneLine(text))
	}
	line("## Example Usage\n\n```hcl\n%s\n```\n", p.example)
	if len(p.Notes) > 0 {
		line("## Notes\n")
		for _, text := range p.Notes {
			line("- %s", oneLine(text))
		}
		line("")
	}
	line("## Schema\n")
	attributeLists(line, attributes)
	related(line, p, dataDocsDir)
	return strings.TrimRight(strings.ReplaceAll(out.String(), "\n\n\n", "\n\n"), "\n") + "\n"
}

func dataAttributes(attributes map[string]datasourceschema.Attribute) (map[string]*schema.Attribute, error) {
	result := map[string]*schema.Attribute{}
	for name, a := range attributes {
		out := &schema.Attribute{Required: a.IsRequired(), ReadOnly: a.IsComputed(), Sensitive: a.IsSensitive(), Help: a.GetDescription()}
		var children map[string]datasourceschema.Attribute
		switch a := a.(type) {
		case datasourceschema.StringAttribute:
			out.Kind = schema.String
		case datasourceschema.Int64Attribute:
			out.Kind = schema.Int
		case datasourceschema.BoolAttribute:
			out.Kind = schema.Flag
		case datasourceschema.SetAttribute:
			out.Kind = schema.Set
		case datasourceschema.ListAttribute:
			out.Kind = schema.List
		case datasourceschema.MapNestedAttribute:
			out.Kind, children = schema.Map, a.NestedObject.Attributes
		case datasourceschema.ListNestedAttribute:
			out.Kind, children = schema.List, a.NestedObject.Attributes
		default:
			return nil, fmt.Errorf("%s: the generator does not know the type %T", name, a)
		}
		var err error
		if out.Children, err = dataAttributes(children); err != nil {
			return nil, err
		}
		result[name] = out
	}
	return result, nil
}
