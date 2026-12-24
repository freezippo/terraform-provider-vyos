package main

import (
	"fmt"
	"strings"

	"local/terraform-provider-vyos/internal/schema"
)

var typeNames = map[schema.Kind]string{
	schema.String: "string", schema.Int: "number", schema.Flag: "bool", schema.Set: "set of string",
	schema.List: "list of string", schema.Map: "map of objects", schema.Object: "object",
}

// document writes the Markdown page of one resource.
func document(def *schema.Definition) string {
	var out strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&out, format+"\n", args...) }
	line("# %s\n", def.Name)
	line("<!-- cmd/gen makes this file. Do not change it. -->\n")
	if def.Help != "" {
		line("%s.\n", strings.TrimRight(def.Help, "."))
	}
	line("VyOS path: `%s`\n", strings.Join(def.Path, " "))
	switch {
	case def.Preset:
		line("VyOS makes this entry itself. The destroy operation removes the content of the entry, and the entry stays.\n")
	case def.Partial:
		line("This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.\n")
	case def.Prune != nil:
		line("The destroy operation also removes `%s`, if it has no other content.\n", strings.Join(def.Prune, " "))
	}
	line("## Import\n")
	id := strings.Join(def.Path, " ")
	if len(def.Keys) > 0 {
		var keys []string
		for _, key := range def.Keys {
			keys = append(keys, "<"+key.Name+">")
		}
		id = strings.Join(keys, " ")
	}
	line("```bash\ntofu import %s.example '%s'\n```\n", def.Name, id)
	line("## Attributes\n")
	line("| Attribute | Type | Description |\n|---|---|---|")
	for _, key := range def.Keys {
		line("| `%s` | string, required | %s |", key.Name, cell(key.Help, "A change replaces the resource.", rule(key.Constraint)))
	}
	table(line, def.Attributes)
	nested(line, "", def.Attributes)
	return strings.TrimRight(out.String(), "\n") + "\n"
}

func table(line func(string, ...any), attributes map[string]*schema.Attribute) {
	for _, name := range sortedKeys(attributes) {
		a := attributes[name]
		kind := typeNames[a.Kind]
		if a.Required {
			kind += ", required"
		}
		if a.Sensitive {
			kind += ", sensitive"
		}
		notes := []string{a.Help, rule(a.Constraint)}
		if a.Default != nil {
			notes = append(notes, "VyOS default: `"+*a.Default+"`.")
		}
		if a.Key != nil && !a.Key.Empty() {
			notes = append(notes, "Key "+strings.ToLower(rule(*a.Key)[:1])+rule(*a.Key)[1:])
		}
		if a.Children != nil {
			notes = append(notes, "See the section below.")
		}
		line("| `%s` | %s | %s |", name, kind, cell(notes...))
	}
}

// nested writes one section for each map and object.
func nested(line func(string, ...any), prefix string, attributes map[string]*schema.Attribute) {
	for _, name := range sortedKeys(attributes) {
		a := attributes[name]
		if a.Children == nil {
			continue
		}
		path := prefix + name
		if a.Kind == schema.Map {
			path += ".<key>"
		}
		line("\n### `%s`\n", path)
		line("| Attribute | Type | Description |\n|---|---|---|")
		table(line, a.Children)
		nested(line, path+".", a.Children)
	}
}

func rule(c schema.Constraint) string {
	if c.Empty() {
		return ""
	}
	return "Rule: " + strings.TrimPrefix(c.Text(), "The value must agree with ")
}

// cell joins the texts to sentences and protects the table.
func cell(texts ...string) string {
	var result []string
	for _, text := range texts {
		if text = strings.Join(strings.Fields(text), " "); text != "" {
			result = append(result, strings.TrimRight(text, ".")+".")
		}
	}
	return strings.NewReplacer("|", `\|`, "<", "&lt;", "*", `\*`).Replace(strings.Join(result, " "))
}
