package provider

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/freezippo/terraform-provider-vyos/internal/vyostest"
)

// output reads a file with an output of VyOS 2026.03.
func output(t *testing.T, name string) string {
	t.Helper()
	text, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

const (
	showIPsec      = "vpn ipsec connections"
	showBGP        = "bgp neighbors json"
	showInterfaces = "interfaces kernel json"
	vrrpTable      = "Name    Interface      VRID  State      Priority  Last Transition\n------  -----------  ------  -------  ----------  -----------------\nLAN     eth1             10  MASTER          200  12s\n"
)

// operational gives the simulated router the outputs of a router that operates correctly.
func operational(t *testing.T, s *vyostest.Server) {
	t.Helper()
	s.Show("version", output(t, "version.txt"))
	s.Show(showIPsec, output(t, "ipsec_up.txt"))
	s.Show(showBGP, output(t, "bgp_up.json"))
	s.Show(showInterfaces, output(t, "interfaces.json"))
	s.Show("ip route json", output(t, "routes.json"))
	s.Show("ip ospf neighbor json", `{"neighbors":{"10.0.0.2":[{"nbrState":"Full/DR"}]}}`)
	s.Show("vrrp", vrrpTable)
	s.Set("interfaces", "ethernet", "eth1", "vif", "10", "address", "10.0.10.1/24")
	s.Set("interfaces", "ethernet", "eth1", "vif", "20", "description", "guests")
}

func TestDataSources(t *testing.T) {
	s, b := simulated(t)
	operational(t, s)
	s.Set("system", "host-name", "r1")
	s.Set("system", "name-server", "192.0.2.53")
	s.Set("system", "name-server", "192.0.2.54")
	s.Set("service", "ssh", "disable-password-authentication")
	s.Show("ipv6 route vrf red json", `{"2001:db8::/32":[{"protocol":"bgp","selected":true,"nexthops":[{"ip":"fe80::1","interfaceName":"eth1","active":true,"new-field":{}}]}]}`)
	s.Show("bgp vrf red neighbors json", "{\n}\n")

	config := b.config(`
data "vyos_config" "vif" { path = ["interfaces", "ethernet", "eth1", "vif"] }
data "vyos_config" "name" { path = ["system", "host-name"] }
data "vyos_config" "dns" { path = ["system", "name-server"] }
data "vyos_config" "flag" { path = ["service", "ssh", "disable-password-authentication"] }
data "vyos_config" "absent" { path = ["service", "ntp"] }
data "vyos_config" "top" { path = ["service"] }
data "vyos_system_info" "test" {}
data "vyos_interfaces" "test" {}
data "vyos_bgp_neighbors" "test" {}
data "vyos_bgp_neighbors" "red" { vrf = "red" }
data "vyos_ipsec_status" "test" {}
data "vyos_routes" "all" {}
data "vyos_routes" "one" { prefix = "10.2.0.0/16" }
data "vyos_routes" "absent" { prefix = "10.2.0.0/17" }
data "vyos_routes" "red" {
  prefix = "2001:db8::/32"
  vrf    = "red"
}
data "vyos_show" "test" { path = ["vrrp"] }
`)
	var checks []resource.TestCheckFunc
	for address, values := range map[string]map[string]string{
		"vyos_config.vif":       {"exists": "true", "config": `{"10":{"address":"10.0.10.1/24"},"20":{"description":"guests"}}`},
		"vyos_config.name":      {"exists": "true", "config": `"r1"`},
		"vyos_config.dns":       {"config": `["192.0.2.53","192.0.2.54"]`},
		"vyos_config.flag":      {"exists": "true", "config": `{}`},
		"vyos_config.absent":    {"exists": "false", "config": `{}`},
		"vyos_config.top":       {"config": `{"ssh":{"disable-password-authentication":{}}}`},
		"vyos_system_info.test": {"host_name": "vyos", "version": "2026.03", "release_train": "circinus", "hardware_vendor": "QEMU", "hardware_model": "Standard PC (Q35 + ICH9, 2009)", "architecture": "x86_64"},
		"vyos_interfaces.test": {
			"interfaces.eth0.description": "WAN", "interfaces.eth0.enabled": "true", "interfaces.eth0.link_up": "true", "interfaces.eth0.mtu": "1500",
			"interfaces.eth0.mac": "52:54:00:99:77:02", "interfaces.eth0.addresses.#": "1", "interfaces.eth0.addresses.0": "198.51.100.20/24",
			"interfaces.eth0.link_local_addresses.#": "1", "interfaces.vti1.link_up": "true", "interfaces.vti1.addresses.0": "10.0.255.1/30",
			"interfaces.gre0.enabled": "false", "interfaces.gre0.addresses.#": "0",
		},
		"vyos_bgp_neighbors.test": {
			"neighbors.%": "2", "neighbors.10.0.255.2.established": "true", "neighbors.10.0.255.2.remote_as": "65002", "neighbors.10.0.255.2.local_as": "65001",
			"neighbors.10.0.255.2.address_families.ipv4Unicast.accepted_prefixes": "1", "neighbors.10.0.255.2.address_families.ipv4Unicast.sent_prefixes": "2",
			"neighbors.192.0.2.9.state": "Active", "neighbors.192.0.2.9.established": "false", "neighbors.192.0.2.9.description": "Unused",
		},
		"vyos_bgp_neighbors.red": {"neighbors.%": "0"},
		"vyos_ipsec_status.test": {
			"peers.%": "2", "peers.site-b.up": "true", "peers.site-b.ike_state": "up", "peers.site-b.ike_version": "IKEv2", "peers.site-b.ike_proposal": "AES_GCM/256/None/ECP_256",
			"peers.site-b.remote_addresses.0": "10.99.77.3", "peers.site-b.tunnels.vti.state": "up", "peers.site-b.tunnels.vti.local_prefixes.#": "2",
			"peers.site-c.up": "false", "peers.site-c.ike_state": "down", "peers.site-c.tunnels.tunnel-0.state": "down",
			"peers.site-c.tunnels.tunnel-0.local_prefixes.1": "10.3.0.0/16", "peers.site-c.tunnels.tunnel-0.remote_prefixes.#": "1",
		},
		"vyos_routes.all":    {"routes.#": "6", "routes.0.prefix": "10.0.255.0/30", "routes.2.next_hops.0.blackhole": "true"},
		"vyos_routes.one":    {"routes.#": "1", "routes.0.protocol": "bgp", "routes.0.distance": "20", "routes.0.next_hops.0.address": "10.0.255.2", "routes.0.next_hops.0.interface": "vti1"},
		"vyos_routes.absent": {"routes.#": "0"},
		"vyos_routes.red":    {"routes.#": "1", "routes.0.next_hops.0.address": "fe80::1"},
		"vyos_show.test":     {"output": vrrpTable},
	} {
		for key, value := range values {
			checks = append(checks, resource.TestCheckResourceAttr("data."+address, key, value))
		}
	}
	checks = append(checks, resource.TestCheckNoResourceAttr("data.vyos_system_info.test", "serial_number"),
		resource.TestCheckNoResourceAttr("data.vyos_ipsec_status.test", "peers.site-c.ike_proposal"))
	b.testPaths(nil, resource.TestStep{Config: config, Check: resource.ComposeAggregateTestCheckFunc(checks...)})
	if n := s.Count("/configure") + s.Count("/config-file"); n != 0 {
		t.Errorf("the data sources sent %d write requests", n)
	}
}

// The data source repeats the command until the state is correct.
func TestDataSourceWaits(t *testing.T) {
	s, b := simulated(t)
	s.Show(showIPsec, output(t, "ipsec_down.txt"), output(t, "ipsec_down.txt"), output(t, "ipsec_up.txt"))
	s.Show(showBGP, "{}", output(t, "bgp_down.json"), output(t, "bgp_up.json"))
	s.Show(showInterfaces, strings.ReplaceAll(output(t, "interfaces.json"), "198.51.100.20", "fe80::1"), output(t, "interfaces.json"))
	s.Show("vrrp", "VRRP data is not available", vrrpTable)
	s.Show("version", output(t, "version.txt"))
	b.testPaths(nil, resource.TestStep{
		Config: b.config(`
data "vyos_ipsec_status" "test" { wait_for_up = ["site-b"] }
data "vyos_bgp_neighbors" "test" { wait_for_established = ["10.0.255.2"] }
data "vyos_interfaces" "test" { wait_for_address = ["eth0"] }
data "vyos_system_info" "test" { timeout = "10s" }
data "vyos_show" "test" {
  path     = ["vrrp"]
  wait_for = "MASTER"
}`),
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("data.vyos_ipsec_status.test", "peers.site-b.up", "true"),
			resource.TestCheckResourceAttr("data.vyos_bgp_neighbors.test", "neighbors.10.0.255.2.established", "true"),
			resource.TestCheckResourceAttr("data.vyos_interfaces.test", "interfaces.eth0.addresses.0", "198.51.100.20/24"),
			resource.TestCheckResourceAttr("data.vyos_show.test", "output", vrrpTable),
		),
	})
}

func TestDataSourceErrors(t *testing.T) {
	s, b := simulated(t)
	operational(t, s)
	s.Show("vrrp", "changed table")
	var steps []resource.TestStep
	for _, tt := range []struct{ config, message string }{
		{`data "vyos_ipsec_status" "a" {
  wait_for_up = ["site-c", "site-d"]
  timeout     = "200ms"
}`, "the condition was not true after 200ms: IPsec peers: site-c has no IKE connection, site-d does not exist"},
		{`data "vyos_bgp_neighbors" "a" {
  wait_for_established = ["192.0.2.9"]
  timeout              = "200ms"
}`, "192.0.2.9 is Active"},
		{`data "vyos_interfaces" "a" {
  wait_for_address = ["eth7"]
  timeout          = "200ms"
}`, "no address on eth7"},
		{`data "vyos_show" "a" {
  path     = ["vrrp"]
  wait_for = "MASTER"
  timeout  = "200ms"
}`, "the output of show vrrp does not match wait_for"},
		{`data "vyos_show" "a" {
  path     = ["nothing"]
  wait_for = "x"
  timeout  = "1h"
}`, "Invalid command: show [nothing]"}, // does not wait
		{`data "vyos_show" "a" {
  path     = ["vrrp"]
  wait_for = "("
}`, "must be a regular expression"},
		{`data "vyos_show" "a" { path = [] }`, "at least 1"},
		{`data "vyos_system_info" "a" { timeout = "5" }`, "must be a time"},
		{`data "vyos_routes" "a" { prefix = "10.0.0.1/16" }`, "a network without host bits"},
	} {
		steps = append(steps, resource.TestStep{Config: b.config(tt.config), ExpectError: matches(tt.message)})
	}
	b.testPaths(nil, steps...)
}

// An unknown format must give an error, and not an incorrect state.
func TestUnknownFormats(t *testing.T) {
	table := output(t, "ipsec_up.txt")
	for name, text := range map[string]string{
		"empty": "", "text": "IPsec process is not running", "column": strings.Replace(table, "State", "Phase", 1),
		"state": strings.Replace(table, "  up  ", "  ??  ", 1), "type": strings.Replace(table, "IPsec", "Other", 1),
	} {
		if got, err := parseIPsec(text); !errors.Is(err, errFormat) {
			t.Errorf("IPsec, %s: got %v and the error %v", name, got, err)
		}
	}
	if _, err := parseBGP(`{"192.0.2.1":{"state":"up"}}`); !errors.Is(err, errFormat) {
		t.Error("BGP:", err)
	}
	if _, err := parseBGP("% BGP instance not found"); !errors.Is(err, errFormat) {
		t.Error("BGP text:", err)
	}
	if _, err := parseRoutes(`{"default":[]}`, ""); !errors.Is(err, errFormat) {
		t.Error("routes:", err)
	}
	if _, err := parseInterfaces("eth7 does not exist!"); !errors.Is(err, errFormat) {
		t.Error("interfaces:", err)
	}
	empty := table[:strings.Index(table, "site-b")]
	if got, err := parseIPsec(empty); err != nil || !reflect.DeepEqual(got, map[string]ipsecPeer{}) {
		t.Errorf("no peers: got %v, %v", got, err)
	}
}

// TestDataSourceExamples applies the examples of the data sources and each solution in the guide.
func TestDataSourceExamples(t *testing.T) {
	examples := map[string]string{}
	files, err := filepath.Glob("../../examples/data-sources/*/data-source.tf")
	if err != nil || len(files) == 0 {
		t.Fatal("no examples", err)
	}
	for _, name := range files {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		examples[filepath.Base(filepath.Dir(name))] = string(text)
	}
	guide, err := os.ReadFile("../../docs/guides/data-source-recipes.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, section := range strings.Split(string(guide), "\n## ")[1:] {
		title, _, _ := strings.Cut(section, "\n")
		for i, m := range regexp.MustCompile("(?s)```hcl\n(.*?)```").FindAllStringSubmatch(section, -1) {
			// The resource is in a different guide.
			examples[fmt.Sprintf("%s %d", title, i)] = strings.Replace(m[1], "    depends_on  = [vyos_ipsec_site_to_site_peer.site_b]\n", "", 1)
		}
	}
	for name, example := range examples {
		t.Run(name, func(t *testing.T) {
			s, b := simulated(t)
			operational(t, s)
			if strings.Contains(example, `prefix = "10.47.0.0/16"`) {
				s.Show("ip route json", `{"10.47.0.0/16":[{"protocol":"bgp","selected":true,"nexthops":[{"interfaceName":"vti1","active":true},{"interfaceName":"vti2","active":true}]}]}`)
			}
			if strings.Contains(example, "alltrue") {
				s.Show(showBGP, strings.ReplaceAll(output(t, "bgp_up.json"), `"Active"`, `"Established"`))
			}
			if strings.Contains(example, `"LAN")`) {
				s.Show(showInterfaces, strings.ReplaceAll(output(t, "interfaces.json"), `"WAN"`, `"LAN 1"`))
			}
			// A check gives only a warning. Change it to a precondition, because the test must find an incorrect condition.
			b.testPaths(nil, resource.TestStep{Config: b.config(strictChecks(t, example))})
		})
	}
}

var checkBlock = regexp.MustCompile(`(?ms)^check "(\w+)" \{\n(.*?)^  assert \{\n(.*?)^  \}\n\}\n`)

// strictChecks moves the data source out of the check, and changes the assertion to a precondition.
func strictChecks(t *testing.T, example string) string {
	t.Helper()
	result := checkBlock.ReplaceAllString(example, "$2\nresource \"terraform_data\" \"check_$1\" {\n  lifecycle {\n    precondition {\n$3    }\n  }\n}\n")
	if strings.Contains(result, "check \"") {
		t.Fatalf("a check stays in the example:\n%s", result)
	}
	return result
}
