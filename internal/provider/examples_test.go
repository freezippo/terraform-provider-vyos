package provider

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
	"github.com/freezippo/terraform-provider-vyos/internal/vyostest"
)

const exampleKey = "yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk="

var (
	variableUse = regexp.MustCompile(`\bvar\.(\w+)`)
	providerURL = regexp.MustCompile(`(?m)^  url +=.*\n  ca_cert_file +=.*$`)
	checkData   = regexp.MustCompile(`(?m)^  data "(\w+)" "(\w+)" \{$`)
	fileUse     = regexp.MustCompile(`file\("([^"]+)"\)`)
)

// exampleInput supplies the files and the variables that the examples use.
type exampleInput struct {
	directory string
	variables map[string]string
}

func newExampleInput(t *testing.T) exampleInput {
	t.Helper()
	in := exampleInput{directory: t.TempDir()}
	ca, _, cert, key := certificates(t)
	other, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	public, err := x509.MarshalPKIXPublicKey(&other.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	block := func(kind, text string) string {
		data, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			t.Fatal(err)
		}
		return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: data}))
	}
	for name, text := range map[string]string{
		"ca.pem": block("CERTIFICATE", ca), "server.pem": block("CERTIFICATE", cert), "dh.pem": block("DH PARAMETERS", dhParameters),
		"site-b.pub.pem": string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: public})), "id_rsa.pub": "ssh-rsa " + sshKey(t) + " admin@example.com\n",
	} {
		if err := os.WriteFile(filepath.Join(in.directory, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	in.variables = map[string]string{
		"private_key": key, "admin_password_hash": "$6$abcdefgh$" + strings.Repeat("a", 86), "wireguard_private_key": exampleKey, "openvpn_key": strings.Repeat("0123456789abcdef", 32),
		"alice_password_hash": "$6$abcdefgh$" + strings.Repeat("a", 86), "influxdb_token": strings.Repeat("a", 86) + "==",
		"snmp_auth_key": strings.Repeat("0a", 20), "snmp_privacy_key": strings.Repeat("0b", 16),
	}
	return in
}

// config makes a complete configuration from an example.
func (in exampleInput) config(b bench, example string) string {
	if b.adapt != nil {
		example = b.adapt(example)
	}
	example = fileUse.ReplaceAllString(example, `file("`+in.directory+`/$1")`)
	done := map[string]bool{}
	for _, use := range variableUse.FindAllStringSubmatch(example, -1) {
		name := use[1]
		if done[name] {
			continue
		}
		done[name] = true
		value, ok := in.variables[name]
		if !ok {
			value = "secret-1" // the maximum length of a VRRP password is 8
		}
		example += fmt.Sprintf("\nvariable %q {\n  sensitive = true\n  default   = %q\n}\n", name, value)
	}
	return b.config(example)
}

// TestExamples applies the example of each resource, and imports the resource with the ID from the documentation.
func TestExamples(t *testing.T) {
	testExamples(t, func(t *testing.T) bench { _, b := simulated(t); return b })
}

func testExamples(t *testing.T, router func(*testing.T) bench) {
	t.Helper()
	directories, err := filepath.Glob("../../examples/resources/vyos_*")
	if err != nil || len(directories) == 0 {
		t.Fatal("no examples", err)
	}
	in := newExampleInput(t)
	for _, directory := range directories {
		t.Run(filepath.Base(directory), func(t *testing.T) {
			example, err := os.ReadFile(filepath.Join(directory, "resource.tf"))
			if err != nil {
				t.Fatal(err)
			}
			b := router(t)
			config := in.config(b, string(example))
			steps := []resource.TestStep{{Config: config}}
			command, err := os.ReadFile(filepath.Join(directory, "import.sh"))
			if err != nil {
				t.Fatal(err)
			}
			words := strings.SplitN(strings.TrimSpace(string(command)), " ", 4) // tofu import <address> '<id>'
			if len(words) != 4 {
				t.Fatalf("incorrect import command: %s", command)
			}
			steps = append(steps, resource.TestStep{Config: config, ResourceName: words[2], ImportState: true, ImportStateId: strings.Trim(words[3], "'"),
				ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: identifier(t, words[2], string(example))})
			b.testPaths(nil, steps...)
		})
	}
}

// identifier gives an attribute that the test framework uses to find the resource, because the resources have no "id".
func identifier(t *testing.T, address, example string) string {
	name, label, _ := strings.Cut(address, ".")
	if name == "vyos_config" {
		return "config"
	}
	def := definition(t, name)
	if len(def.Keys) > 0 {
		return def.Keys[len(def.Keys)-1].Name
	}
	_, block, _ := strings.Cut(example, fmt.Sprintf("resource %q %q {", name, label))
	first := regexp.MustCompile(`(?m)^  (\w+) +=`).FindStringSubmatch(block)
	if first == nil || def.Attributes[first[1]] == nil {
		t.Fatalf("no attribute in the example of %s", address)
	}
	switch def.Attributes[first[1]].Kind {
	case schema.Map, schema.Object:
		return first[1] + ".%"
	case schema.Set, schema.List:
		return first[1] + ".#"
	}
	return first[1]
}

// buildProvider builds the provider program and gives the OpenTofu settings file that selects it.
func buildProvider(t *testing.T, directory string) string {
	t.Helper()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(directory, "terraform-provider-vyos"), "../..").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	settings := filepath.Join(directory, "tofurc")
	text := fmt.Sprintf("provider_installation {\n  dev_overrides {\n    \"registry.opentofu.org/freezippo/vyos\" = %q\n  }\n  direct {}\n}\n", directory)
	if err := os.WriteFile(settings, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return settings
}

// TestGenerateConfiguration does the steps of the guide "Import an existing router".
func TestGenerateConfiguration(t *testing.T) {
	settings := buildProvider(t, t.TempDir())
	server := vyostest.New(t)
	for _, path := range [][]string{
		{"interfaces", "ethernet", "eth0", "address", "dhcp"},
		{"interfaces", "ethernet", "eth0", "offload", "gro"},
		{"interfaces", "ethernet", "eth0", "vif", "10", "address", "10.0.10.1/24"},
		{"system", "host-name", "vyos"},
		{"nat", "source", "rule", "100", "outbound-interface", "name", "eth0"},
		{"nat", "source", "rule", "100", "translation", "address", "masquerade"},
		{"firewall", "ipv4", "input", "filter", "default-action", "accept"},
		{"firewall", "ipv4", "input", "filter", "rule", "10", "action", "accept"},
		{"firewall", "ipv4", "input", "filter", "rule", "10", "state", "established"},
	} {
		server.Set(path...)
	}
	config := fmt.Sprintf("terraform {\n  required_providers {\n    vyos = { source = \"freezippo/vyos\" }\n  }\n}\nprovider \"vyos\" {\n  url = %q\n  insecure = true\n}\n", server.URL())
	for address, id := range map[string]string{
		"vyos_interface_ethernet.wan": "eth0", "vyos_system.main": "system", "vyos_nat_source_rule.internet": "100",
		"vyos_firewall_ipv4_input.main": "firewall ipv4 input filter",
	} {
		config += fmt.Sprintf("import {\n  to = %s\n  id = %q\n}\n", address, id)
	}
	work := t.TempDir()
	if err := os.WriteFile(filepath.Join(work, "main.tf"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(arguments ...string) string {
		command := exec.Command("tofu", append(arguments, "-no-color", "-input=false")...)
		command.Dir, command.Env = work, append(os.Environ(), "TF_CLI_CONFIG_FILE="+settings, "VYOS_API_KEY="+server.Key())
		out, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("tofu %s: %v\n%s", arguments[0], err, out)
		}
		return string(out)
	}
	const want = "4 to import, 0 to add, 0 to change, 0 to destroy"
	if out := run("plan", "-generate-config-out=generated.tf"); !strings.Contains(out, want) {
		t.Fatal(out)
	}
	// The guide tells the user to remove these lines.
	file := filepath.Join(work, "generated.tf")
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	text = regexp.MustCompile(`(?m)^ +\w+ += (null|false)( #.*)?\n`).ReplaceAll(text, nil)
	if err := os.WriteFile(file, text, 0o600); err != nil {
		t.Fatal(err)
	}
	if out := run("plan"); !strings.Contains(out, want) {
		t.Fatalf("%s\n%s", out, text)
	}
	run("apply", "-auto-approve")
	if server.Count("/configure") != 0 {
		t.Error("the import changed the router")
	}
}

// TestGuideExamples applies the complete configurations of the guides with the real provider program.
// The plugin test framework does not support for_each.
func TestGuideExamples(t *testing.T) {
	testGuides(t, func(t *testing.T) (string, string, func(string) string) {
		t.Parallel()
		server := vyostest.New(t)
		operational(t, server)
		server.Delete("interfaces", "ethernet", "eth1")
		return server.URL(), server.Key(), func(config string) string { return config }
	})
}

// testGuides gets the URL, the API key and the changes to the configuration from router.
func testGuides(t *testing.T, router func(*testing.T) (string, string, func(string) string)) {
	t.Helper()
	directories, err := filepath.Glob("../../examples/guides/*")
	if err != nil || len(directories) == 0 {
		t.Fatal("no examples", err)
	}
	in := newExampleInput(t)
	settings := buildProvider(t, in.directory)
	for _, directory := range directories {
		roles := []string{""}
		if filepath.Base(directory) == "high-availability" {
			roles = []string{"primary", "secondary"}
		}
		for _, role := range roles {
			t.Run(filepath.Base(directory)+role, func(t *testing.T) {
				url, key, adapt := router(t)
				example, err := os.ReadFile(filepath.Join(directory, "main.tf"))
				if err != nil {
					t.Fatal(err)
				}
				config := adapt(providerURL.ReplaceAllString(string(example), fmt.Sprintf("  url = %q\n  insecure = true", url)))
				work := t.TempDir()
				if err := os.WriteFile(filepath.Join(work, "main.tf"), []byte(config), 0o600); err != nil {
					t.Fatal(err)
				}
				env := append(os.Environ(), "TF_CLI_CONFIG_FILE="+settings, "VYOS_API_KEY="+key, "TF_VAR_role="+role)
				for _, use := range variableUse.FindAllStringSubmatch(config, -1) {
					if value := in.variables[use[1]]; value != "" {
						env = append(env, "TF_VAR_"+use[1]+"="+value)
					} else if use[1] != "role" && use[1] != "users" {
						env = append(env, "TF_VAR_"+use[1]+"=secret-1")
					}
				}
				plan := []string{"plan", "-detailed-exitcode"}
				for _, data := range checkData.FindAllStringSubmatch(config, -1) {
					plan = append(plan, "-exclude=data."+data[1]+"."+data[2]) // OpenTofu always reads the data of a check again
				}
				for _, arguments := range [][]string{{"apply", "-auto-approve"}, plan, {"destroy", "-auto-approve"}} {
					command := exec.Command("tofu", append(arguments, "-no-color", "-input=false")...)
					command.Dir, command.Env = work, env
					if out, err := command.CombinedOutput(); err != nil {
						t.Errorf("tofu %s: %v\n%s", arguments[0], err, out)
					}
				}
			})
		}
	}
}
