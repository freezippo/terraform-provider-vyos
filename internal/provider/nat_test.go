package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// importBy imports a resource that has no attribute "name".
func (b bench) importBy(address, id, attribute string) resource.TestStep {
	step := b.importStep(address, id)
	step.ImportStateVerifyIdentifierAttribute = attribute
	return step
}

// accessLists has the steps for the simulated server and for the test router.
func (b bench) accessLists() {
	b.t.Helper()
	base := []string{"policy"}
	const v4, v6 = "access-list 150 ", "access-list6 tf-test "
	b.testPaths([][]string{{"policy", "access-list", "150"}, {"policy", "access-list6", "tf-test"}},
		resource.TestStep{
			Config: b.config(block("access_list", "test", "number = 150", `description = "one two"`, `rule = {
				10 = { action = "permit", source_network = "198.51.100.0", source_inverse_mask = "0.0.0.255", destination_any = true }
				20 = { action = "deny", source_host = "192.0.2.1", destination_host = "192.0.2.2" }
			}`), block("access_list6", "test", `name = "tf-test"`, `rule = {
				10 = { action = "permit", source_network = "2001:db8::/32", source_exact_match = true }
				20 = { action = "deny", source_any = true }
			}`)),
			Check: b.on(base, v4+"rule 10 source inverse-mask 0.0.0.255", v4+"rule 10 destination any", v4+"rule 20 source host 192.0.2.1",
				v6+"rule 10 source exact-match", v6+"rule 20 source any"),
		},
		b.importBy("vyos_access_list.test", "150", "number"), b.importStep("vyos_access_list6.test", "tf-test"),
		resource.TestStep{
			Config: b.config(block("access_list", "test", "number = 150", `rule = { 10 = { action = "deny", source_any = true, destination_any = true } }`),
				block("access_list6", "test", `name = "tf-test"`, `rule = { 20 = { action = "permit", source_any = true } }`)),
			Check: b.on(base, v4+"rule 10 source any", "!"+v4+"rule 10 source network", "!"+v4+"rule 20", "!"+v4+"description",
				"!"+v6+"rule 10", v6+"rule 20 action permit"),
		},
	)
}

// nat has the steps for the simulated server and for the test router.
func (b bench) nat(iface string) {
	b.t.Helper()
	var root []string
	group := func(kind string, lines ...string) string {
		return block("firewall_"+kind+"_group", "test", append([]string{`name = "tf-test"`}, lines...)...)
	}
	groups := func(address string) string {
		return group("address", fmt.Sprintf("addresses = [%q, \"192.0.2.20-192.0.2.30\"]", address), `description = "one two"`) +
			group("network", `networks = ["198.51.100.0/24"]`) + group("port", `ports = ["443", "8000-8010", "http"]`) +
			group("domain", `addresses = ["example.com"]`) + group("mac", `mac_addresses = ["02:00:00:00:00:10"]`) +
			group("interface", "interfaces = [vyos_interface_dummy."+iface+".name]")
	}
	source := func(rule int, lines ...string) string {
		return block("nat_source_rule", fmt.Sprintf("r%d", rule), append([]string{fmt.Sprintf("rule = %d", rule)}, lines...)...)
	}
	destination := func(rule int, lines ...string) string {
		return block("nat_destination_rule", fmt.Sprintf("r%d", rule), append([]string{fmt.Sprintf("rule = %d", rule)}, lines...)...)
	}
	static := func(translation string) string {
		return block("nat_static_rule", "test", "rule = 10", "inbound_interface = vyos_interface_dummy."+iface+".name",
			`destination_address = "203.0.113.10"`, fmt.Sprintf("translation_address = %q", translation))
	}
	dummy := dummyConfig(iface, `addresses = ["192.0.2.1/24"]`)
	step := func(paths []string, resources ...string) resource.TestStep {
		return resource.TestStep{Config: b.config(append(resources, dummy)...), Check: b.on(root, paths...)}
	}
	absent := [][]string{{"nat", "source", "rule"}, {"nat", "destination", "rule"}, {"nat", "static", "rule"}, {"interfaces", "dummy", iface}}
	for _, kind := range []string{"address", "network", "port", "domain", "mac", "interface"} {
		absent = append(absent, []string{"firewall", "group", kind + "-group", "tf-test"})
	}
	b.testPaths(absent,
		step([]string{"nat source rule 100 translation address masquerade", "nat source rule 100 outbound-interface name " + iface,
			"nat source rule 110 source group network-group tf-test", "nat source rule 110 outbound-interface group tf-test", "nat source rule 120 exclude",
			"nat destination rule 100 destination group port-group tf-test", "nat destination rule 110 translation redirect port 8080",
			"nat destination rule 120 load-balance backend 198.51.100.11 weight 60", "nat destination rule 130 source group address-group !tf-test",
			"nat static rule 10 translation address 198.51.100.10", "firewall group port-group tf-test port 8000-8010"},
			groups("192.0.2.10"),
			source(100, "outbound_interface_name = vyos_interface_dummy."+iface+".name", `source_address = "198.51.100.0/24"`, `translation_address = "masquerade"`),
			source(110, "outbound_interface_group = vyos_firewall_interface_group.test.name", "source_group_network_group = vyos_firewall_network_group.test.name",
				`translation_address = "192.0.2.1"`, `translation_options_address_mapping = "persistent"`, "log = true"),
			source(120, `outbound_interface_name = "`+iface+`"`, `destination_address = "!203.0.113.0/24"`, "exclude = true"),
			destination(100, "inbound_interface_name = vyos_interface_dummy."+iface+".name", `protocol = "tcp"`,
				"destination_group_port_group = vyos_firewall_port_group.test.name", `translation_address = "198.51.100.10"`, `translation_port = "443"`),
			destination(110, `protocol = "tcp_udp"`, `destination_port = "80,8000-8010"`, `translation_redirect = { port = "8080" }`),
			destination(120, `protocol = "tcp"`, `destination_address = "203.0.113.20"`, `load_balance_hash = ["source-address"]`,
				`load_balance_backend = { "198.51.100.11" = { weight = 60 }, "198.51.100.12" = { weight = 40 } }`),
			destination(130, "source_group_address_group = \"!${vyos_firewall_address_group.test.name}\"", `translation_address = "198.51.100.13"`, "disable = true"),
			static("198.51.100.10")),
		b.importBy("vyos_nat_source_rule.r110", "110", "rule"), b.importBy("vyos_nat_destination_rule.r100", "100", "rule"),
		b.importBy("vyos_nat_destination_rule.r110", "110", "rule"), b.importBy("vyos_nat_destination_rule.r120", "120", "rule"),
		b.importBy("vyos_nat_static_rule.test", "10", "rule"), b.importStep("vyos_firewall_address_group.test", "tf-test"),
		b.importStep("vyos_firewall_port_group.test", "tf-test"),
		step([]string{"nat source rule 100 translation address 192.0.2.1", "!nat source rule 100 source", "!nat source rule 110", "!nat source rule 120",
			"nat destination rule 110 translation redirect", "!nat destination rule 110 translation redirect port", "!nat destination rule 120",
			"nat static rule 10 translation address 198.51.100.11", "!firewall group address-group tf-test address 192.0.2.10"},
			groups("192.0.2.11"),
			source(100, "outbound_interface_name = vyos_interface_dummy."+iface+".name", `translation_address = "192.0.2.1"`),
			destination(110, `protocol = "tcp"`, `destination_port = "80"`, "translation_redirect = {}"),
			static("198.51.100.11")),
		step([]string{"!nat source rule 100", "!nat destination rule 110", "firewall group address-group tf-test"}, groups("192.0.2.11")), // the last rules go away
	)
}

// monitoring has the steps for the simulated server and for the test router.
func (b bench) monitoring(iface string) {
	b.t.Helper()
	root := []string{"service", "monitoring"}
	dummy := dummyConfig(iface, `addresses = ["192.0.2.1/24"]`)
	depends := "depends_on = [vyos_interface_dummy." + iface + "]"
	exporter := func(kind string, lines ...string) string {
		return block("monitoring_"+kind+"_exporter", "test", append(lines, depends)...)
	}
	telegraf := func(lines ...string) string { return block("monitoring_telegraf", "test", append(lines, depends)...) }
	token := strings.Repeat("t", 86) + "==" // VyOS accepts only this length
	const prometheus = "service monitoring prometheus "
	b.testPaths([][]string{append(root, "telegraf"), append(root, "prometheus", "node-exporter"), append(root, "prometheus", "frr-exporter"),
		append(root, "prometheus", "blackbox-exporter"), {"interfaces", "dummy", iface}},
		resource.TestStep{
			Config: b.config(dummy, telegraf(`influxdb = { url = "http://192.0.2.5", authentication_organization = "lab", authentication_token = "`+token+`", bucket = "vyos" }`,
				`prometheus_client = { listen_address = "192.0.2.1", allow_from = ["192.0.2.0/24"], port = 9273 }`),
				exporter("node", "collectors_textfile = true"), exporter("frr", `listen_addresses = ["192.0.2.1"]`, "port = 9343"),
				exporter("blackbox", `dns_modules = { test = { query_name = "example.com", query_type = "A", timeout = 3 } }`,
					`icmp_modules = { test = { preferred_ip_protocol = "ipv4", ip_protocol_fallback = true } }`)),
			Check: b.on(root, "telegraf influxdb authentication token "+token, "telegraf prometheus-client allow-from 192.0.2.0/24",
				"prometheus node-exporter collectors textfile", "prometheus frr-exporter port 9343",
				"prometheus blackbox-exporter modules dns name test query-name example.com", "prometheus blackbox-exporter modules icmp name test ip-protocol-fallback"),
		},
		b.importBy("vyos_monitoring_telegraf.test", "service monitoring telegraf", "influxdb.url"),
		b.importBy("vyos_monitoring_frr_exporter.test", prometheus+"frr-exporter", "port"),
		b.importBy("vyos_monitoring_blackbox_exporter.test", prometheus+"blackbox-exporter", "dns_modules.test.query_name"),
		resource.TestStep{
			Config: b.config(dummy, telegraf("prometheus_client = {}"), exporter("node"), exporter("blackbox", "port = 9116")),
			Check: b.on(root, "telegraf prometheus-client", "!telegraf prometheus-client port", "!telegraf influxdb", "prometheus node-exporter",
				"!prometheus node-exporter collectors textfile", "!prometheus frr-exporter", "prometheus blackbox-exporter port 9116", "!prometheus blackbox-exporter modules dns name"),
		},
	)
}

func TestAccessLists(t *testing.T) {
	_, b := simulated(t)
	b.accessLists()
}

func TestNAT(t *testing.T) {
	_, b := simulated(t)
	b.nat("dum0")
}

func TestMonitoring(t *testing.T) {
	_, b := simulated(t)
	b.monitoring("dum0")
}

func TestNATRuleExists(t *testing.T) {
	s, b := simulated(t)
	s.Set("nat", "source", "rule", "100", "translation", "address", "masquerade")
	b.testPaths(nil,
		resource.TestStep{
			Config:      b.config(block("nat_source_rule", "test", "rule = 100", `translation_address = "192.0.2.1"`)),
			ExpectError: matches("import it with this ID: 100"),
		},
		resource.TestStep{Config: b.config(block("nat_source_rule", "test", "rule = 0")), ExpectError: matches("rule")},
	)
	if s.Count("/configure") != 0 {
		t.Error("the provider changed the router")
	}
}

// VyOS rejects the removal of a group that is in use. Thus a new name needs create_before_destroy.
func (b bench) renameGroup() {
	b.t.Helper()
	config := func(name string) string {
		return b.config(block("firewall_address_group", "test", fmt.Sprintf("name = %q", name), `addresses = ["192.0.2.9"]`, "lifecycle { create_before_destroy = true }"),
			block("nat_destination_rule", "test", "rule = 100", "destination_group_address_group = vyos_firewall_address_group.test.name", `translation_address = "198.51.100.1"`))
	}
	groups := []string{"firewall", "group", "address-group"}
	b.testPaths([][]string{append(groups[:3:3], "tf-test"), append(groups[:3:3], "tf-test2"), {"nat", "destination", "rule"}},
		resource.TestStep{Config: config("tf-test"), Check: b.on(groups, "tf-test")},
		resource.TestStep{Config: config("tf-test2"), Check: b.on(groups, "tf-test2", "!tf-test")},
	)
}

func TestRenameGroup(t *testing.T) {
	_, b := simulated(t)
	b.renameGroup()
}
