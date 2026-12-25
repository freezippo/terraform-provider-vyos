package provider

import (
	"context"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/freezippo/terraform-provider-vyos/internal/catalog"
	"github.com/freezippo/terraform-provider-vyos/internal/client"
)

// The test router has the ports from eth0 to eth3 for the examples. The tests connect to the API through eth4.

var (
	inputRules = regexp.MustCompile(`(?s)(resource "vyos_firewall_ipv4_input".*?\n  rules = \{\n)`)
	acme       = regexp.MustCompile(`(?s)# A certificate from Let's Encrypt.*`) // this needs the internet
	httpsPort  = regexp.MustCompile(`(  port +=) 443(\n +mode)`)                // HAProxy cannot use the port of the API
	lanZone    = regexp.MustCompile(`(interfaces +=) \["eth1"\](\n +default_action = "drop")`)
)

// keepAccess changes an example such that its firewall accepts the connection of the test.
func keepAccess(example string) string {
	example = acme.ReplaceAllString(example, "")
	example = httpsPort.ReplaceAllString(example, "${1}9443${2}")
	example = inputRules.ReplaceAllString(example, "${1}    1 = { action = \"accept\", inbound_interface_name = \"eth4\" }\n")
	return lanZone.ReplaceAllString(example, `$1 ["eth1", "eth4"]$2`)
}

// exampleNeeds gives the configuration that a router must have before the example.
var exampleNeeds = map[string][]string{
	"vyos_conntrack_sync":                {"set interfaces ethernet eth3 address 10.0.254.1/29"},
	"vyos_dhcp_server_high_availability": {lanAddress},
	"vyos_dhcp_server_network":           {lanAddress},
	"vyos_dhcpv6_relay":                  {"set interfaces ethernet eth0 address 2001:db8:0:9::1/64", "set interfaces ethernet eth1 address 2001:db8:0:1::1/64"},
	"vyos_haproxy":                       {"set interfaces dummy dum9 address 203.0.113.2/32"},
	"vyos_snmp":                          {lanAddress},
	"vyos_isis":                          {"set interfaces dummy dum0 address 10.255.255.1/32"},

	// VyOS makes this configuration itself. A user imports it, the test removes it.
	"vyos_interface_ethernet":    {"delete interfaces ethernet eth0", "delete interfaces ethernet eth1"},
	"vyos_ntp":                   {"delete service ntp"},
	"vyos_system":                {"delete system host-name"},
	"vyos_system_option":         {"delete system option"},
	"vyos_system_syslog":         {"delete system syslog"},
	"vyos_vrf":                   {"delete interfaces ethernet eth2"},
	"vyos_vrf_isis":              {"delete interfaces ethernet eth2"},
	"vyos_vrf_ospfv3":            {"delete interfaces ethernet eth2"},
	"internet-gateway":           {"delete interfaces ethernet eth0", "delete interfaces ethernet eth1", "delete system host-name"},
	"high-availabilityprimary":   {"delete interfaces ethernet eth0", "delete interfaces ethernet eth1", "delete interfaces ethernet eth2"},
	"high-availabilitysecondary": {"delete interfaces ethernet eth0", "delete interfaces ethernet eth1", "delete interfaces ethernet eth2"},
}

const lanAddress = "set interfaces ethernet eth1 address 10.0.0.1/24"

func exampleRouter(t *testing.T) bench {
	t.Helper()
	if os.Getenv("VYOS_TEST_EXAMPLES") != "1" {
		t.Skip("set VYOS_TEST_EXAMPLES=1 to apply all examples on a temporary router with the ports from eth0 to eth4")
	}
	b := acceptance(t)
	b.adapt = keepAccess
	router := b.router.(testRouter)
	before := router.leaves()
	t.Cleanup(func() { router.restore(before) })
	name := t.Name()[strings.LastIndex(t.Name(), "/")+1:]
	var commands []client.Command
	for _, command := range exampleNeeds[name] {
		path := words(command)
		commands = append(commands, client.Command{Op: path[0], Path: path[1:]})
	}
	if len(commands) > 0 {
		if err := router.client.Configure(context.Background(), commands); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func TestAccExamples(t *testing.T) { testExamples(t, exampleRouter) }

func TestAccGuideExamples(t *testing.T) {
	testGuides(t, func(t *testing.T) (string, string, func(string) string) {
		exampleRouter(t)
		return os.Getenv("VYOS_URL"), os.Getenv("VYOS_API_KEY"), keepAccess
	})
}

// leaves gives all paths of the configuration that have no child. VyOS keeps nodes without content, for example
// "policy", after the last entry is deleted. They have no function, thus leaves ignores them.
func (r testRouter) leaves() map[string][]string {
	r.t.Helper()
	data, err := r.client.ShowConfig(context.Background(), []string{})
	if err != nil {
		r.t.Fatal(err)
	}
	out := map[string][]string{}
	root, err := catalog.Load()
	if err != nil {
		r.t.Fatal(err)
	}
	add := func(path ...string) { out[strings.Join(path, "\x00")] = path }
	var walk func(node *catalog.Node, entry bool, path []string, value any)
	walk = func(node *catalog.Node, entry bool, path []string, value any) {
		switch value := value.(type) {
		case map[string]any:
			for name, child := range value {
				next, isEntry := node, true
				if node != nil && (node.Type != catalog.Tag || entry) {
					next, isEntry = node.Children[name], false
				}
				walk(next, isEntry, append(append([]string{}, path...), name), child)
			}
			if len(value) == 0 && (entry || node == nil || node.Type == catalog.Leaf) {
				add(path...)
			}
		case []any:
			for _, item := range value {
				walk(node, entry, path, item)
			}
		case string:
			add(append(append([]string{}, path...), value)...)
		}
	}
	walk(root, false, nil, data)
	return out
}

// restore gives the router its first configuration again, and reports the paths that the example did not remove.
func (r testRouter) restore(before map[string][]string) {
	r.t.Helper()
	after := r.leaves()
	if reflect.DeepEqual(before, after) {
		return
	}
	var commands []client.Command
	for key, path := range after {
		if before[key] != nil {
			continue
		}
		// Delete the highest node that the first configuration does not have.
		for n := 1; n <= len(path); n++ {
			prefix, known := strings.Join(path[:n], "\x00"), false
			for old := range before {
				known = known || old == prefix || strings.HasPrefix(old, prefix+"\x00")
			}
			if !known {
				path = path[:n]
				break
			}
		}
		commands = append(commands, client.Command{Op: "delete", Path: path})
		if r.t.Failed() {
			continue
		}
		needed := false
		for _, command := range exampleNeeds[r.t.Name()[strings.LastIndex(r.t.Name(), "/")+1:]] {
			needed = needed || strings.HasPrefix(command, "set "+strings.Join(path, " "))
		}
		// VyOS always keeps the entry of a port.
		port := len(path) == 3 && path[1] == "ethernet"
		if !needed && !port {
			r.t.Errorf("stays on the router: %s", strings.ReplaceAll(key, "\x00", " "))
		}
	}
	sort.Slice(commands, func(i, j int) bool { return strings.Join(commands[i].Path, " ") < strings.Join(commands[j].Path, " ") })
	unique := commands[:0]
	for i, command := range commands {
		if i == 0 || !reflect.DeepEqual(command, unique[len(unique)-1]) {
			unique = append(unique, command)
		}
	}
	commands = unique
	for key, path := range before {
		if after[key] == nil {
			r.t.Logf("the example removed: %s", strings.Join(path, " "))
			commands = append(commands, client.Command{Op: "set", Path: path})
		}
	}
	if err := r.client.Configure(context.Background(), commands); err != nil {
		r.t.Fatalf("the router does not have its first configuration again: %v", err)
	}
}
