package main

import (
	"bufio"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

// Info is the information that cache.py does not contain.
// VyOS accepts a value if one of the constraints accepts it (logical OR).
type Info struct {
	Help, ErrorMessage string
	Patterns           []string
	Validators         []schema.Validator
	Groups             bool // the node has a constraintGroup (logical AND)
}

func (i Info) constrained() bool { return i.Groups || len(i.Patterns)+len(i.Validators) > 0 }

type xmlNode struct {
	XMLName    xml.Name
	Name       string `xml:"name,attr"`
	Properties struct {
		Help         string `xml:"help"`
		ErrorMessage string `xml:"constraintErrorMessage"`
		Constraint   struct {
			Regex     []string `xml:"regex"`
			Validator []struct {
				Name     string `xml:"name,attr"`
				Argument string `xml:"argument,attr"`
			} `xml:"validator"`
		} `xml:"constraint"`
		Group []struct{} `xml:"constraintGroup"`
	} `xml:"properties"`
	Children struct {
		Nodes []xmlNode `xml:",any"`
	} `xml:"children"`
}

// LoadXML reads all interface definitions. The key is the node path with "/" between the names.
func LoadXML(dir string) (map[string]Info, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.xml.in"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no XML files in %s", dir)
	}
	sort.Strings(files)
	result := map[string]Info{}
	for _, file := range files {
		var text strings.Builder
		if err := expand(&text, dir, file, 0); err != nil {
			return nil, err
		}
		var doc struct {
			Nodes []xmlNode `xml:",any"`
		}
		if err := xml.Unmarshal([]byte(text.String()), &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		collect(result, "", doc.Nodes)
	}
	return result, nil
}

var includeLine = regexp.MustCompile(`^\s*#include\s+<([^>]+)>\s*$`)

// expand replaces each #include line with the file.
func expand(out *strings.Builder, dir, file string, depth int) error {
	if depth > 20 {
		return fmt.Errorf("%s: too many levels of #include", file)
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		if m := includeLine.FindStringSubmatch(lines.Text()); m != nil {
			if err := expand(out, dir, filepath.Join(dir, m[1]), depth+1); err != nil {
				return err
			}
			continue
		}
		out.WriteString(lines.Text())
		out.WriteByte('\n')
	}
	return lines.Err()
}

// collect joins the elements that have the same path. The first text and the first constraint stay.
// A subsequent element usually changes only the default value.
func collect(result map[string]Info, parent string, nodes []xmlNode) {
	for _, n := range nodes {
		if n.Name == "" {
			continue // syntaxVersion
		}
		path := n.Name
		if parent != "" {
			path = parent + "/" + n.Name
		}
		next := Info{
			ErrorMessage: strings.TrimSpace(n.Properties.ErrorMessage),
			Patterns:     n.Properties.Constraint.Regex,
			Groups:       len(n.Properties.Group) > 0,
		}
		for _, v := range n.Properties.Constraint.Validator {
			next.Validators = append(next.Validators, schema.Validator{Name: v.Name, Argument: strings.TrimSpace(v.Argument)})
		}
		info := result[path]
		if !info.constrained() {
			help := info.Help
			info = next
			info.Help = help
		}
		if info.Help == "" {
			info.Help = strings.TrimSpace(n.Properties.Help)
		}
		result[path] = info
		collect(result, path, n.Children.Nodes)
	}
}
