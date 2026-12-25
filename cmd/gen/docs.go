package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

const (
	generated    = "<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->"
	examplesDir  = "examples/resources"
	metadataFile = "schema/docs.yaml"
	catalogFile  = "docs/guides/resources.md"
)

// metadata is the part of the documentation that a person writes.
type metadata struct {
	Common      any        `yaml:"common"` // a place for YAML anchors
	Categories  []category `yaml:"categories"`
	DataSources []*page    `yaml:"data_sources"`
}

type category struct {
	Name        string
	Description string
	Resources   []*page
}

type page struct {
	Name        string
	Description string
	Needs       []string
	Notes       []string
	Warnings    []string
	Related     []string
	Guides      []string
	Import      string // only if the generator cannot find the ID in the example
	Category    string // only for a data source. A resource gets it from its position in the file

	example string
}

var typeNames = map[schema.Kind]string{
	schema.String: "String", schema.Int: "Number", schema.Flag: "Boolean", schema.Set: "Set of String",
	schema.List: "List of String", schema.Map: "Map of Object", schema.Object: "Object",
}

// configDefinition describes vyos_config. It has no overlay, because its schema is in internal/provider/config.go.
var configDefinition = schema.Definition{Name: "vyos_config", Raw: true, Attributes: map[string]*schema.Attribute{
	"path": {Kind: schema.List, Required: true, Help: `VyOS path, for example ["service", "lldp"]. It must have 2 items or more. A change replaces the resource`},
	"config": {Kind: schema.String, Required: true, Help: "Configuration below the path, as JSON. Use jsonencode. " +
		"Write {} for a node without a value, and a list for a node with many values"},
}}

// documents gives the text of all generated files in docs/resources and all import.sh files.
func documents(definitions []schema.Definition) (map[string]string, error) {
	text, err := os.ReadFile(metadataFile)
	if err != nil {
		return nil, err
	}
	var data metadata
	decoder := yaml.NewDecoder(strings.NewReader(string(text)))
	decoder.KnownFields(true)
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("%s: %w", metadataFile, err)
	}
	pages := map[string]*page{}
	for _, c := range data.Categories {
		for _, p := range c.Resources {
			if pages[p.Name] != nil {
				return nil, fmt.Errorf("%s: %s occurs two times", metadataFile, p.Name)
			}
			p.Category = c.Name
			pages[p.Name] = p
		}
	}
	all := map[string]*schema.Definition{configDefinition.Name: &configDefinition}
	for i := range definitions {
		all[definitions[i].Name] = &definitions[i]
	}
	files := map[string]string{catalogFile: catalogPage(data)}
	for _, name := range sortedKeys(pages) {
		if all[name] == nil {
			return nil, fmt.Errorf("%s: there is no resource %s", metadataFile, name)
		}
	}
	for _, name := range sortedKeys(all) {
		p := pages[name]
		if p == nil || p.Description == "" {
			return nil, fmt.Errorf("%s: no description of %s", metadataFile, name)
		}
		for _, other := range p.Related {
			if all[other] == nil && !isDataSource(data, other) {
				return nil, fmt.Errorf("%s: %s refers to %s, which does not exist", metadataFile, name, other)
			}
		}
		for _, guide := range p.Guides {
			if _, err := os.Stat(filepath.Join("docs/guides", guide+".md")); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", metadataFile, name, err)
			}
		}
		directory := filepath.Join(examplesDir, name)
		example, err := os.ReadFile(filepath.Join(directory, "resource.tf"))
		if err != nil {
			return nil, err
		}
		p.example = strings.TrimSpace(string(example))
		if err := checkExample(p.example, all); err != nil {
			return nil, fmt.Errorf("%s: %w", directory, err)
		}
		address, id, err := importID(p.example, all[name])
		if err != nil && p.Import == "" {
			return nil, fmt.Errorf("%s: %w", directory, err)
		}
		if p.Import != "" {
			id = p.Import
		}
		files[filepath.Join(docsDir, pageFile(name))] = document(all[name], p, address, id)
		files[filepath.Join(directory, "import.sh")] = fmt.Sprintf("tofu import %s '%s'\n", address, id)
	}
	if err := dataSourceDocuments(data, all, files); err != nil {
		return nil, err
	}
	guides, _ := filepath.Glob("docs/guides/*.md")
	for _, name := range append(guides, "docs/index.md", "README.md") {
		if name == catalogFile {
			continue
		}
		if files[name], err = insertFiles(name); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return files, nil
}

var fileBlock = regexp.MustCompile("(?s)(<!-- file: (\\S+) -->\n```hcl\n).*?(```\n)")

// insertFiles puts the contents of an example into the code block that follows its name.
func insertFiles(page string) (string, error) {
	text, err := os.ReadFile(page)
	if err != nil {
		return "", err
	}
	result := fileBlock.ReplaceAllStringFunc(string(text), func(block string) string {
		m := fileBlock.FindStringSubmatch(block)
		example, readErr := os.ReadFile(m[2])
		if readErr != nil {
			err = readErr
		}
		return m[1] + string(example) + m[3]
	})
	return result, err
}

// pageFile gives the name of a page. The registry needs it without the prefix of the provider.
func pageFile(resource string) string { return strings.TrimPrefix(resource, "vyos_") + ".md" }

func catalogPage(data metadata) string {
	var out strings.Builder
	out.WriteString("---\npage_title: \"Resources by category\"\ndescription: |-\n  All resources and data sources of the provider, by category.\n---\n\n# Resources by category\n\n" + generated + "\n\nEach page contains examples, the notes, the attributes and the import ID. The [data sources](#data-sources) are at the end.\n")
	for _, c := range data.Categories {
		fmt.Fprintf(&out, "\n## %s\n\n%s\n\n| Resource | Function |\n|---|---|\n", c.Name, strings.TrimSpace(c.Description))
		for _, p := range c.Resources {
			first, _, _ := strings.Cut(oneLine(p.Description), ". ")
			fmt.Fprintf(&out, "| [`%s`](../resources/%s) | %s. |\n", p.Name, pageFile(p.Name), strings.ReplaceAll(strings.TrimRight(first, "."), "|", `\|`))
		}
	}
	out.WriteString("\n## Data sources\n\nA data source reads the router and changes nothing. For examples, see [Solve problems with data sources](data-source-recipes.md).\n\n| Data source | Function |\n|---|---|\n")
	for _, p := range data.DataSources {
		first, _, _ := strings.Cut(oneLine(p.Description), ". ")
		fmt.Fprintf(&out, "| [`%s`](../data-sources/%s) | %s. |\n", p.Name, pageFile(p.Name), strings.TrimRight(first, "."))
	}
	return out.String()
}

// document writes the Markdown page of one resource.
func document(def *schema.Definition, p *page, address, id string) string {
	var out strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&out, format+"\n", args...) }
	summary, _, _ := strings.Cut(oneLine(p.Description), ". ")
	line("---\npage_title: %q\nsubcategory: %q\ndescription: |-\n  %s.\n---\n", def.Name+" Resource", p.Category, strings.TrimRight(summary, "."))
	line("%s\n", generated)
	line("# %s\n\n%s\n", def.Name, strings.TrimSpace(p.Description))
	if !def.Raw {
		line("VyOS path: `%s`\n", strings.Join(def.Path, " "))
	}
	for _, text := range p.Warnings {
		line("> **Warning:** %s\n", oneLine(text))
	}

	line("## Example Usage\n\n```hcl\n%s\n```\n", p.example)
	if names := variables(p.example); len(names) > 0 {
		line("Declare %s as an input variable with `sensitive = true`. Do not write secrets in the configuration.\n", strings.Join(names, " and "))
	}

	var notes []string
	switch {
	case def.Raw:
	case def.Preset:
		notes = append(notes, "VyOS makes this entry itself. Import it, if it has a configuration. The destroy operation removes the content of the entry, and the entry stays.")
	case def.Partial:
		notes = append(notes, "This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.")
	case def.Prune != nil:
		notes = append(notes, "The destroy operation also removes `"+strings.Join(def.Prune, " ")+"`, if it has no other content.")
	}
	if len(def.Keys) == 0 && !def.Raw {
		notes = append(notes, "A router has only one resource of this type.")
	}
	if len(p.Needs) > 0 {
		line("## Dependencies\n\nVyOS needs these items first. Refer to them, or write `depends_on`:\n")
		for _, text := range p.Needs {
			line("- %s", oneLine(text))
		}
		line("")
	}
	if notes = append(notes, p.Notes...); len(notes) > 0 {
		line("## Notes\n")
		for _, text := range notes {
			line("- %s", oneLine(text))
		}
		line("")
	}

	line("## Schema\n")
	keys := map[string]*schema.Attribute{}
	for _, key := range def.Keys {
		keys[key.Name] = &schema.Attribute{Kind: schema.String, Required: true, Constraint: key.Constraint,
			Help: strings.TrimRight(key.Help, ".") + ". A change replaces the resource"}
	}
	for _, name := range sortedKeys(def.Attributes) {
		keys[name] = def.Attributes[name]
	}
	attributeLists(line, keys)

	line("## Import\n")
	switch {
	case def.Raw:
		line("The ID is the path with spaces. If an item contains a space, use a JSON list.\n")
	case len(def.Keys) == 0:
		line("The ID is always `%s`.\n", id)
	default:
		var names []string
		for _, key := range def.Keys {
			names = append(names, "`"+key.Name+"`")
		}
		if len(names) == 1 {
			line("The ID is the value of %s.\n", names[0])
		} else {
			line("The ID contains %s, with a space between them.\n", strings.Join(names, " and "))
		}
	}
	line("```bash\ntofu import %s '%s'\n```\n", address, id)
	line("As an alternative, write an `import` block. OpenTofu then shows the import in the plan:\n")
	line("```hcl\nimport {\n  to = %s\n  id = %q\n}\n```", address, id)

	related(line, p, docsDir)
	return strings.TrimRight(out.String(), "\n") + "\n"
}

// attributeLists writes all attributes, and one section for each nested object.
func attributeLists(line func(string, ...any), attributes map[string]*schema.Attribute) {
	var rest []*nested
	list(line, "### ", "", attributes, &rest)
	for len(rest) > 0 {
		n := rest[0]
		rest = rest[1:]
		line("<a id=\"%s\"></a>\n### Nested schema for `%s`\n", anchor(n.path), n.path)
		var inner []*nested
		list(line, "", n.path+".", n.children, &inner)
		rest = append(inner, rest...)
	}
}

// related writes the links to other documents. A data source has the name data.vyos_... in schema/docs.yaml.
func related(line func(string, ...any), p *page, from string) {
	if len(p.Related)+len(p.Guides) == 0 {
		return
	}
	line("\n## Related documents\n")
	for _, name := range p.Related {
		kind, directory := "", docsDir
		if data, ok := strings.CutPrefix(name, "data."); ok {
			name, kind, directory = data, "Data source ", dataDocsDir
		}
		if directory == from {
			directory = ""
		} else {
			directory = "../" + filepath.Base(directory) + "/"
		}
		line("- %s[`%s`](%s%s)", kind, name, directory, pageFile(name))
	}
	for _, name := range p.Guides {
		line("- [Guide: %s](../guides/%s.md)", guideTitle(name), name)
	}
}

type nested struct {
	path     string
	children map[string]*schema.Attribute
}

// list writes the attributes of one level: the required attributes first, and the read-only attributes last.
func list(line func(string, ...any), heading, prefix string, attributes map[string]*schema.Attribute, rest *[]*nested) {
	for _, title := range []string{"Required", "Optional", "Read-Only"} {
		var names []string
		for _, name := range sortedKeys(attributes) {
			group := "Optional"
			if attributes[name].Required {
				group = "Required"
			} else if attributes[name].ReadOnly {
				group = "Read-Only"
			}
			if group == title {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			continue
		}
		if heading == "" {
			line("%s:\n", title)
		} else {
			line("%s%s\n", heading, title)
		}
		for _, name := range names {
			a := attributes[name]
			kind := typeNames[a.Kind]
			if a.Kind == schema.List && len(a.Children) > 0 {
				kind = "List of Object"
			}
			if a.Sensitive {
				kind += ", Sensitive"
			}
			texts := []string{a.Help, values(a.Constraint)}
			if a.Default != nil {
				texts = append(texts, "VyOS default: `"+*a.Default+"`")
			}
			if a.Key != nil && !a.Key.Empty() {
				key := values(*a.Key)
				for _, prefix := range []string{"Value: ", "Values: ", "Rule: "} {
					key = strings.TrimPrefix(key, prefix)
				}
				texts = append(texts, "Map key: "+key)
			}
			path := prefix + name
			if a.Kind == schema.Map {
				path += ".<key>"
			}
			text := sentences(texts...)
			if len(a.Children) > 0 {
				text = strings.TrimSpace(text + " See the [nested schema](#" + anchor(path) + ").")
				*rest = append(*rest, &nested{path: path, children: a.Children})
			}
			line("%s", strings.TrimSpace(fmt.Sprintf("- `%s` (%s) %s", name, kind, text)))
		}
		line("")
	}
	if len(attributes) == 0 {
		line("This object has no attributes. Write `{}`.\n")
	}
}

func anchor(path string) string {
	return "nested--" + strings.NewReplacer(".<key>", "", ".", "--").Replace(path)
}

var (
	choices   = regexp.MustCompile(`^\^\(\?:\^?\(([^()\[\]{}*?^$]+)\)\$?\)\$$`)
	maxLength = regexp.MustCompile(`^\^\(\?:\.\{[01],(\d+)\}\)\$$`)
	asciiText = regexp.MustCompile(`^\[\[:ascii:\]\]\{1,(\d+)\}$`)
	noSpaces  = regexp.MustCompile(`^\[\^\[:space:\]\]\{1,(\d+)\}$`)
	numbered  = regexp.MustCompile(`^([a-z]+)\[0-9\]\+$`)
	readable  = map[string]string{
		`[-_a-zA-Z0-9][\w\-\.\+]*`:                            "a name with letters, digits, `-`, `_`, `.` and `+`",
		`[-_a-zA-Z0-9]+`:                                      "a name with letters, digits, `-` and `_`",
		`[[:alnum:]][-_[:alnum:]]*`:                           "a name with letters, digits, `-` and `_`",
		`[a-zA-Z0-9][\w\-\.]*`:                                "a name with letters, digits, `-`, `_` and `.`",
		`[A-Za-z0-9][-.A-Za-z0-9]*[A-Za-z0-9]`:                "a host name with letters, digits, `-` and `.`",
		`[-_a-zA-Z0-9.\s]+`:                                   "a text with letters, digits, spaces, `-`, `_` and `.`",
		`([a-fA-F0-9][a-fA-F0-9]:){2,}[a-fA-F0-9][a-fA-F0-9]`: "hexadecimal bytes, for example `01:23:ab`",
		`([0-9A-Fa-f]{2}:){0,127}([0-9A-Fa-f]{2})`:            "a DUID in hexadecimal bytes, for example `00:01:00:01:12:34:56:78`",
		`[:0-7 ]+`:  "a mapping of the priorities, for example `0:7 2:3`",
		`-?[0-9]+`:  "a number",
		`[0-9a-f]*`: "hexadecimal digits",
		`[^-].*`:    "a text that does not start with `-`",
		`(\!?)(bond|br|dum|en|ersp|eth|gnv|ifb|ipoe|lan|l2tp|l2tpeth|macsec|peth|ppp|pppoe|pptp|sstp|tun|veth|vti|vtun|vxlan|wg|wlan|wwan)([0-9]?)(\*?)(.+)?|(\!?)lo`: "an interface name, where `*` at the end matches many interfaces and `!` at the start excludes the interface",
		`(random|((\d+){1,4}:){3}(\d+){1,4})`:                       "`random` or an identifier, for example `0:0:0:1`",
		`(random|calling-sid|ipv4-addr|((\d+){1,4}:){3}(\d+){1,4})`: "`random`, `calling-sid`, `ipv4-addr` or an identifier, for example `0:0:0:1`",
		`\d+(s|m|h|d)`:                                          "a time, for example `30s`, `5m`, `2h` or `1d`",
		`\d+/(second|minute|hour|day)`:                          "a rate, for example `10/minute`. The units are `second`, `minute`, `hour` and `day`",
		`[0-9]+\/(min|sec)`:                                     "a rate, for example `10/min` or `5/sec`",
		`([0-2][0-9](\:[0-5][0-9]){1,2})`:                       "a time of day, for example `08:30` or `08:30:00`",
		`(\d{4}\-\d{2}\-\d{2})`:                                 "a date, for example `2026-12-31`",
		`[a-fA-F0-9]{2}(\.[a-fA-F0-9]{4}){3,9}\.[a-fA-F0-9]{2}`: "a NET address, for example `49.0001.1921.6800.1001.00`",
	}
	formats = map[string]string{
		"ipv4-address": "an IPv4 address", "ipv6-address": "an IPv6 address", "ip-address": "an IP address",
		"ipv4-prefix": "an IPv4 network, for example `192.0.2.0/24`", "ipv6-prefix": "an IPv6 network, for example `2001:db8::/32`",
		"ip-prefix": "a network, for example `192.0.2.0/24`", "ip-host": "an address with a prefix length, for example `192.0.2.1/24`",
		"ipv6-eui64-prefix": "an IPv6 network with the length 64, for example `2001:db8::/64`",
		"fqdn":              "a domain name", "mac-address": "a MAC address", "vrf-name": "a VRF name",
	}
)

// values tells the reader which values are correct.
func values(c schema.Constraint) string {
	if c.Empty() {
		return ""
	}
	var items []string
	clear := true
	for _, p := range c.Patterns {
		if m := choices.FindStringSubmatch(p); m != nil {
			for _, choice := range strings.Split(m[1], "|") {
				items = append(items, "`"+strings.ReplaceAll(choice, `\`, "")+"`")
			}
		} else if m := maxLength.FindStringSubmatch(p); m != nil {
			items = append(items, "a text with a maximum of "+m[1]+" characters")
		} else if p = strings.TrimSuffix(strings.TrimPrefix(p, "^(?:"), ")$"); readable[p] != "" {
			items = append(items, readable[p])
		} else if m := asciiText.FindStringSubmatch(p); m != nil {
			items = append(items, "a text with a maximum of "+m[1]+" ASCII characters")
		} else if m := noSpaces.FindStringSubmatch(p); m != nil {
			items = append(items, "a text without spaces and with a maximum of "+m[1]+" characters")
		} else if m := numbered.FindStringSubmatch(p); m != nil {
			items = append(items, fmt.Sprintf("`%s` and a number, for example `%s0`", m[1], m[1]))
		} else {
			clear = false
			items = append(items, "a text that matches `"+p+"`")
		}
	}
	for _, r := range c.Ranges {
		items = append(items, fmt.Sprintf("%d to %d", r[0], r[1]))
	}
	for _, v := range c.Validators {
		text, known := formats[v.Name]
		if !known {
			text = "the VyOS format " + v.Name
		}
		if !slices.Contains(items, text) {
			items = append(items, text)
		}
	}
	if !clear && c.Message != "" {
		return "Rule: " + c.Message
	}
	if len(items) == 1 {
		return "Value: " + items[0]
	}
	return "Values: " + strings.Join(items[:len(items)-1], ", ") + " or " + items[len(items)-1]
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// sentences joins the texts and protects the characters that Markdown uses.
func sentences(texts ...string) string {
	var result []string
	for _, text := range texts {
		if text = oneLine(text); text != "" {
			parts := strings.Split(text, "`") // do not change the text between backticks
			for i := 0; i < len(parts); i += 2 {
				parts[i] = strings.NewReplacer("<", "&lt;", "*", `\*`, "_", `\_`).Replace(parts[i])
			}
			result = append(result, strings.TrimRight(strings.Join(parts, "`"), ".")+".")
		}
	}
	return strings.Join(result, " ")
}

// guideTitle reads the title of a guide. documents made sure that the file exists.
func guideTitle(name string) string {
	text, _ := os.ReadFile(filepath.Join("docs/guides", name+".md"))
	for _, l := range strings.Split(string(text), "\n") {
		if title, ok := strings.CutPrefix(l, "# "); ok {
			return title
		}
	}
	return name
}
