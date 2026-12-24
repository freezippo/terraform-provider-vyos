package provider

import (
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// area is a create, import, update and destroy test of one resource. The table is for the simulated server and
// for the test router. In the texts, "resource.name.attribute" refers to a resource in shared.
type area struct {
	name   string
	shared string   // other resources, which are the same in the two configurations
	kind   string   // the resource type without "vyos_"
	key    []string // the lines that are the same in the two configurations
	id, by string   // the import ID, and an attribute that has a value
	root   []string // the path of the checks
	first  []string
	check1 []string
	second []string
	check2 []string
	absent [][]string // more paths that must be absent after the test
}

func (a area) run(b bench) {
	b.t.Helper()
	config := func(lines []string) string {
		return b.config(a.shared, block(a.kind, "test", append(append([]string{}, a.key...), lines...)...))
	}
	b.testPaths(append([][]string{a.root}, a.absent...),
		resource.TestStep{Config: config(a.first), Check: b.on(a.root, a.check1...)},
		b.importBy("vyos_"+a.kind+".test", a.id, a.by),
		resource.TestStep{Config: config(a.second), Check: b.on(a.root, a.check2...)},
	)
}

func words(text string) []string { return strings.Fields(text) }

const (
	lan = `addresses = ["192.0.2.1/24", "2001:db8::1/64"]`
	wan = `addresses = ["198.51.100.1/24"]`
)

func depends(names ...string) string { return "depends_on = [" + strings.Join(names, ", ") + "]" }

func firewallAreas() []area {
	groups := block("firewall_dynamic_address_group", "test", `name = "tf-dyn"`) + block("firewall_ipv6_dynamic_address_group", "test", `name = "tf-dyn6"`) +
		block("firewall_mac_group", "test", `name = "tf-mac"`, `mac_addresses = ["02:00:00:00:00:01"]`)
	return []area{
		{
			name: "raw", kind: "firewall_ipv4_prerouting_raw", id: "firewall ipv4 prerouting raw", by: "default_action", root: words("firewall ipv4 prerouting raw"),
			first:  []string{`default_action = "accept"`, `rules = { 10 = { action = "notrack", protocol = "udp", destination_port = "53" }, 20 = { action = "drop", source_address = "203.0.113.0/24" } }`},
			check1: []string{"rule 10 action notrack", "rule 10 destination port 53", "rule 20 action drop"},
			second: []string{`default_action = "accept"`, `rules = { 10 = { action = "notrack", protocol = "udp", destination_port = "123" } }`},
			check2: []string{"rule 10 destination port 123", "!rule 10 destination port 53", "!rule 20"},
		},
		{
			name: "raw output", kind: "firewall_ipv6_output_raw", id: "firewall ipv6 output raw", by: "default_action", root: words("firewall ipv6 output raw"),
			first:  []string{`default_action = "accept"`, `description = "one two"`, `rules = { 10 = { action = "notrack", protocol = "udp", source_port = "53" } }`},
			check1: []string{"rule 10 source port 53"},
			second: []string{`default_action = "accept"`},
			check2: []string{"!rule 10", "!description"},
		},
		{
			name: "bridge", shared: groups + block("firewall_bridge_ruleset", "test", `name = "tf-bridge"`, `default_action = "return"`, `rules = { 5 = { action = "drop", ethernet_type = "arp" } }`),
			kind: "firewall_bridge_forward", id: "firewall bridge forward filter", by: "default_action", root: words("firewall bridge forward filter"),
			first: []string{`default_action = "accept"`, "default_log = true", `rules = {
				10 = { action = "drop", vlan_id = "100", source_group_mac_group = vyos_firewall_mac_group.test.name }
				20 = { action = "jump", jump_target = vyos_firewall_bridge_ruleset.test.name }
				30 = { action = "accept", destination_mac_address = "02:00:00:00:00:02" } }`},
			check1: []string{"rule 10 vlan id 100", "rule 10 source group mac-group tf-mac", "rule 20 jump-target tf-bridge", "default-log"},
			second: []string{`default_action = "accept"`, `rules = { 20 = { action = "jump", jump_target = vyos_firewall_bridge_ruleset.test.name } }`},
			check2: []string{"!rule 10", "!rule 30", "!default-log", "rule 20"},
			absent: [][]string{words("firewall bridge name tf-bridge"), words("firewall group dynamic-group address-group tf-dyn"), words("firewall group dynamic-group ipv6-address-group tf-dyn6")},
		},
		{
			name: "bridge input", kind: "firewall_bridge_input", id: "firewall bridge input filter", by: "default_action", root: words("firewall bridge input filter"),
			first: []string{`default_action = "accept"`, `rules = { 10 = { action = "drop", ethernet_type = "ipv6" } }`}, check1: []string{"rule 10 ethernet-type ipv6"},
			second: []string{`default_action = "accept"`}, check2: []string{"!rule 10"},
		},
		{
			name: "flowtable", kind: "firewall_flowtable", key: []string{`name = "tf-flow"`}, id: "tf-flow", by: "name", root: words("firewall flowtable tf-flow"),
			first: []string{`interfaces = ["eth2", "eth3"]`, `offload = "software"`, `description = "one two"`}, check1: []string{"interface eth2", "interface eth3", "offload software"},
			second: []string{`interfaces = ["eth2"]`}, check2: []string{"!interface eth3", "!offload", "!description"},
		},
		{
			name: "dynamic group", shared: groups, kind: "firewall_ipv4_forward", id: "firewall ipv4 forward filter", by: "default_action", root: words("firewall ipv4 forward filter"),
			first: []string{`default_action = "accept"`, `rules = { 10 = { action = "accept", protocol = "tcp", destination_port = "2222",
				add_address_to_group_source_address_address_group = vyos_firewall_dynamic_address_group.test.name, add_address_to_group_source_address_timeout = "5m" }
				20 = { action = "drop", source_group_dynamic_address_group = vyos_firewall_dynamic_address_group.test.name } }`},
			check1: []string{"rule 10 add-address-to-group source-address address-group tf-dyn", "rule 20 source group dynamic-address-group tf-dyn"},
			second: []string{`default_action = "accept"`}, check2: []string{"!rule 10", "!rule 20"},
		},
		{
			name: "remote group", kind: "firewall_remote_group", key: []string{`name = "tf-remote"`}, id: "tf-remote", by: "name", root: words("firewall group remote-group tf-remote"),
			first: []string{`url = "https://192.0.2.9/list.txt"`, `description = "one two"`}, check1: []string{"url https://192.0.2.9/list.txt"},
			second: []string{`url = "https://192.0.2.9/new.txt"`}, check2: []string{"url https://192.0.2.9/new.txt", "!description"},
		},
		{
			name: "policy route", shared: dummyConfig("dum970", lan), kind: "policy_route", key: []string{`name = "tf-pbr"`}, id: "tf-pbr", by: "name", root: words("policy route tf-pbr"),
			first:  []string{"interfaces = [vyos_interface_dummy.dum970.name]", "default_log = true", `rules = { 10 = { protocol = "tcp", destination_port = "443", set_table = "100" }, 20 = { source_address = "192.0.2.0/25", set_dscp = "10" } }`},
			check1: []string{"interface dum970", "rule 10 set table 100", "rule 20 source address 192.0.2.0/25"},
			second: []string{"interfaces = [vyos_interface_dummy.dum970.name]", `rules = { 10 = { protocol = "tcp", destination_port = "443", set_table = "main" } }`},
			check2: []string{"rule 10 set table main", "!rule 20", "!default-log"},
		},
		{
			name: "policy route6", kind: "policy_route6", key: []string{`name = "tf-pbr6"`}, id: "tf-pbr6", by: "name", root: words("policy route6 tf-pbr6"),
			first: []string{`rules = { 10 = { source_address = "2001:db8::/64", set_table = "100" } }`}, check1: []string{"rule 10 set table 100"},
			second: []string{`rules = { 20 = { source_address = "2001:db8::/64", set_table = "101" } }`}, check2: []string{"!rule 10", "rule 20 set table 101"},
		},
		{
			name: "local route", kind: "policy_local_route", id: "policy local-route", by: "rules.%", root: words("policy local-route"),
			first: []string{`rules = { 10 = { source_addresses = ["192.0.2.1", "192.0.2.2"], set_table = "100" }, 20 = { fwmark = 5, set_table = "101" } }`}, check1: []string{"rule 10 source address 192.0.2.2", "rule 20 fwmark 5"},
			second: []string{`rules = { 10 = { source_addresses = ["192.0.2.1"], set_table = "102" } }`}, check2: []string{"!rule 10 source address 192.0.2.2", "rule 10 set table 102", "!rule 20"},
		},
		{
			name: "local route6", kind: "policy_local_route6", id: "policy local-route6", by: "rules.%", root: words("policy local-route6"),
			first: []string{`rules = { 10 = { destination_addresses = ["2001:db8:1::/64"], set_table = "100" } }`}, check1: []string{"rule 10 destination address 2001:db8:1::/64"},
			second: []string{`rules = { 10 = { destination_addresses = ["2001:db8:2::/64"], set_table = "100" } }`}, check2: []string{"!rule 10 destination address 2001:db8:1::/64"},
		},
	}
}

func routingAreas() []area {
	red := block("vrf", "test", `name = "tf-red"`, "table = 1900") + dummyConfig("dum971", lan, "vrf = vyos_vrf.test.name")
	vrf, inVRF := "vrf = vyos_vrf.test.name", words("vrf name tf-red protocols")
	dummy := dummyConfig("dum971", lan)
	need := depends("vyos_interface_dummy.dum971")
	absent := [][]string{words("vrf name tf-red"), words("interfaces dummy dum971")}
	isis1 := []string{`net = "49.0001.1920.0200.2001.00"`, `level = "level-2"`, "log_adjacency_changes = true", `area_password_md5 = "tf-secret"`, "redistribute_ipv4_connected_level_2 = {}",
		"redistribute_ipv4_static_level_2 = { metric = 20 }", `interfaces = { dum971 = { metric = 30, network_point_to_point = true, bfd = {}, fast_reroute_ti_lfa_level_2 = {} } }`, need}
	isis2 := []string{`net = "49.0001.1920.0200.2001.00"`, `interfaces = { dum971 = {} }`, need}
	check1 := []string{"level level-2", "area-password md5 tf-secret", "redistribute ipv4 connected level-2", "redistribute ipv4 static level-2 metric 20", "interface dum971 network point-to-point", "interface dum971 bfd", "interface dum971 fast-reroute ti-lfa level-2"}
	check2 := []string{"interface dum971", "!interface dum971 network point-to-point", "!interface dum971 bfd", "!interface dum971 fast-reroute ti-lfa level-2", "!level", "!area-password md5", "!redistribute ipv4 connected"}
	return []area{
		{name: "isis", shared: dummy, kind: "isis", id: "protocols isis", by: "net", root: words("protocols isis"), first: isis1, check1: check1, second: isis2, check2: check2},
		{name: "vrf isis", shared: red, kind: "vrf_isis", key: []string{vrf}, id: "tf-red", by: "vrf", root: append(inVRF[:4:4], "isis"), first: isis1, check1: check1, second: isis2, check2: check2, absent: absent},
		{
			name: "vrf bgp", shared: red + block("vrf_bgp_neighbor", "test", "vrf = vyos_vrf_bgp.test.vrf", `address = "192.0.2.250"`, `remote_as = "65001"`, `password = "tf-secret"`, "ipv4_unicast = {}"),
			kind: "vrf_bgp", key: []string{vrf, `system_as = "65000"`}, id: "tf-red", by: "vrf", root: append(inVRF[:4:4], "bgp"),
			first:  []string{`parameters_router_id = "192.0.2.1"`, `ipv4_unicast = { network = { "192.0.2.0/24" = {} }, redistribute_connected = {} }`},
			check1: []string{"parameters router-id 192.0.2.1", "neighbor 192.0.2.250 remote-as 65001", "address-family ipv4-unicast redistribute connected"},
			second: []string{}, check2: []string{"!parameters router-id", "!address-family ipv4-unicast redistribute connected", "neighbor 192.0.2.250 remote-as 65001"}, absent: absent,
		},
		{
			name: "vrf ospf", shared: red, kind: "vrf_ospf", key: []string{vrf, need}, id: "tf-red", by: "vrf", root: append(inVRF[:4:4], "ospf"),
			first: []string{`areas = { "0" = { networks = ["192.0.2.0/24"] } }`, "redistribute_connected = {}", `parameters_router_id = "192.0.2.1"`}, check1: []string{"area 0 network 192.0.2.0/24", "redistribute connected"},
			second: []string{`areas = { "0" = { networks = ["192.0.2.0/25"] } }`}, check2: []string{"area 0 network 192.0.2.0/25", "!redistribute connected"}, absent: absent,
		},
		{
			name: "vrf ospfv3", shared: red, kind: "vrf_ospfv3", key: []string{vrf, need}, id: "tf-red", by: "vrf", root: append(inVRF[:4:4], "ospfv3"),
			first: []string{`parameters_router_id = "192.0.2.1"`, `interfaces = { dum971 = { area = "0", passive = true } }`}, check1: []string{"interface dum971 area 0", "interface dum971 passive"},
			second: []string{`interfaces = { dum971 = { area = "0" } }`}, check2: []string{"!interface dum971 passive", "!parameters router-id"}, absent: absent,
		},
		{
			name: "rpki", kind: "rpki", id: "protocols rpki", by: "cache.%", root: words("protocols rpki"),
			first: []string{`cache = { "192.0.2.10" = { port = 3323, preference = 1 }, "192.0.2.11" = { port = 3323, preference = 2 } }`, "polling_period = 600"}, check1: []string{"cache 192.0.2.10 port 3323", "cache 192.0.2.11 preference 2", "polling-period 600"},
			second: []string{`cache = { "192.0.2.10" = { port = 8282, preference = 1 } }`}, check2: []string{"cache 192.0.2.10 port 8282", "!cache 192.0.2.11", "!polling-period"},
		},
		{
			name: "mpls", shared: dummy, kind: "mpls", id: "protocols mpls", by: "ldp_router_id", root: words("protocols mpls"), key: []string{need, `interfaces = ["dum971"]`, `ldp_router_id = "192.0.2.1"`, `ldp_discovery_transport_ipv4_address = "192.0.2.1"`, `ldp_interfaces = { dum971 = {} }`},
			first: []string{`ldp_neighbor = { "192.0.2.250" = { password = "tf-secret" } }`, "parameters_no_propagate_ttl = true"}, check1: []string{"interface dum971", "ldp interface dum971", "ldp neighbor 192.0.2.250 password tf-secret", "parameters no-propagate-ttl"},
			second: []string{}, check2: []string{"!ldp neighbor 192.0.2.250", "!parameters no-propagate-ttl", "ldp interface dum971"},
		},
	}
}

func serviceAreas(certificates string) []area {
	dummies := dummyConfig("dum972", lan) + dummyConfig("dum973", wan)
	need := depends("vyos_interface_dummy.dum972", "vyos_interface_dummy.dum973")
	key := strings.Repeat("0123456789abcdef", 32)
	return []area{
		{
			name: "snmp", shared: dummies, kind: "snmp", key: []string{need}, id: "service snmp", by: "location", root: words("service snmp"),
			first: []string{`location = "Rack 1"`, `contact = "ops@example.com"`, `communities = { tfpublic = { networks = ["192.0.2.0/24"], authorization = "ro" } }`, `listen_addresses = { "192.0.2.1" = { port = 161 } }`,
				`trap_targets = { "192.0.2.20" = { community = "tf-secret" } }`, `v3_views = { tfview = { oids = { "1" = {} } } }`, `v3_groups = { tfgroup = { mode = "ro", view = "tfview" } }`},
			check1: []string{"community tfpublic network 192.0.2.0/24", "listen-address 192.0.2.1 port 161", "trap-target 192.0.2.20 community tf-secret", "v3 view tfview oid 1", "v3 group tfgroup view tfview"},
			second: []string{`location = "Rack 2"`, `communities = { tfpublic = {} }`}, check2: []string{"community tfpublic", "!community tfpublic network 192.0.2.0/24", "!listen-address 192.0.2.1", "!v3 group tfgroup", "!contact"},
		},
		{
			name: "dhcp relay", shared: dummies, kind: "dhcp_relay", key: []string{need, `listen_interfaces = ["dum972"]`, `upstream_interfaces = ["dum973"]`}, id: "service dhcp-relay", by: "servers.#", root: words("service dhcp-relay"),
			first: []string{`servers = ["198.51.100.10", "198.51.100.11"]`, "relay_options_hop_count = 5"}, check1: []string{"server 198.51.100.11", "relay-options hop-count 5", "listen-interface dum972"},
			second: []string{`servers = ["198.51.100.10"]`}, check2: []string{"!server 198.51.100.11", "!relay-options hop-count"},
		},
		{
			name: "dhcpv6 relay", shared: dummies, kind: "dhcpv6_relay", key: []string{need, "listen_interfaces = { dum972 = {} }"}, id: "service dhcpv6-relay", by: "upstream_interfaces.%", root: words("service dhcpv6-relay"),
			first: []string{`upstream_interfaces = { dum973 = { addresses = ["2001:db8:9::1", "2001:db8:9::2"] } }`, "max_hop_count = 5"}, check1: []string{"upstream-interface dum973 address 2001:db8:9::2", "max-hop-count 5"},
			second: []string{`upstream_interfaces = { dum973 = { addresses = ["2001:db8:9::1"] } }`}, check2: []string{"!upstream-interface dum973 address 2001:db8:9::2", "!max-hop-count"},
		},
		{
			name: "vxlan", shared: dummies, kind: "interface_vxlan", key: []string{need, `name = "vxlan900"`, "vni = 900", `source_address = "192.0.2.1"`}, id: "vxlan900", by: "name", root: words("interfaces vxlan vxlan900"),
			first: []string{`remotes = ["192.0.2.2", "192.0.2.3"]`, "mtu = 1450", `addresses = ["10.90.0.1/24"]`, "parameters_nolearning = true"}, check1: []string{"remote 192.0.2.3", "address 10.90.0.1/24", "parameters nolearning"},
			second: []string{`remotes = ["192.0.2.2"]`, "mtu = 1450"}, check2: []string{"!remote 192.0.2.3", "!address", "!parameters nolearning"},
		},
		{
			name: "pppoe", kind: "interface_pppoe", key: []string{`name = "pppoe900"`, `source_interface = "eth3"`}, id: "pppoe900", by: "name", root: words("interfaces pppoe pppoe900"),
			first:  []string{`authentication_username = "tf-user"`, `authentication_password = "tf-secret"`, "mtu = 1480", "no_peer_dns = true", `dhcpv6_options_pd = { "0" = { length = 56, interfaces = { eth2 = { sla_id = 1 } } } }`},
			check1: []string{"authentication password tf-secret", "mtu 1480", "dhcpv6-options pd 0 length 56", "dhcpv6-options pd 0 interface eth2 sla-id 1"},
			second: []string{`authentication_username = "tf-user"`, `authentication_password = "tf-secret2"`, "disable = true"}, check2: []string{"authentication password tf-secret2", "!mtu", "!no-peer-dns", "!dhcpv6-options pd 0", "disable"},
		},
		{
			name: "openvpn site", shared: dummies + block("pki_openvpn_shared_secret", "test", `name = "tf-static"`, `key = "`+key+`"`, `version = "1"`), kind: "interface_openvpn", id: "vtun900", by: "name", root: words("interfaces openvpn vtun900"),
			key:   []string{need, `name = "vtun900"`, `mode = "site-to-site"`, `local_addresses = { "10.91.0.1" = {} }`, `remote_addresses = ["10.91.0.2"]`, "shared_secret_key = vyos_pki_openvpn_shared_secret.test.name", `remote_hosts = ["192.0.2.9"]`},
			first: []string{"local_port = 1195", "remote_port = 1195", `encryption_cipher = "aes256"`, `openvpn_option = ["verb 3"]`, "persistent_tunnel = true"}, check1: []string{"local-port 1195", "encryption cipher aes256", "persistent-tunnel", "shared-secret-key tf-static"},
			second: []string{`encryption_cipher = "aes256"`, `description = "one two"`}, check2: []string{"!local-port", "!persistent-tunnel", "!openvpn-option", "description"}, absent: [][]string{words("pki openvpn shared-secret tf-static")},
		},
		{
			name: "openvpn server", shared: certificates, kind: "interface_openvpn", id: "vtun901", by: "name", root: words("interfaces openvpn vtun901"),
			key:    []string{`name = "vtun901"`, `mode = "server"`, "tls_ca_certificates = [vyos_pki_ca.test.name]", "tls_certificate = vyos_pki_certificate.test.name", `tls_dh_params = vyos_pki_dh.test.name`, `server_subnets = ["10.92.0.0/24"]`},
			first:  []string{`server_topology = "subnet"`, `server_name_servers = ["192.0.2.53", "192.0.2.52"]`, `server_push_routes = { "192.0.2.0/24" = {} }`, `server_clients = { alice = { ip = ["10.92.0.10"], push_routes = ["198.51.100.0/24"] } }`, `encryption_data_ciphers = ["aes256gcm", "aes128gcm"]`},
			check1: []string{"server name-server 192.0.2.52", "server push-route 192.0.2.0/24", "server client alice ip 10.92.0.10", "encryption data-ciphers aes256gcm"},
			second: []string{"server_max_connections = 10"}, check2: []string{"server max-connections 10", "!server client alice", "!server name-server", "!server push-route 192.0.2.0/24"},
		},
	}
}

func trafficAreas() []area {
	dummies := dummyConfig("dum974", lan) + dummyConfig("dum975", wan)
	need := depends("vyos_interface_dummy.dum974", "vyos_interface_dummy.dum975")
	policy := func(kind, name string, first, check1, second, check2 string, shared ...string) area {
		// VyOS examines and applies a policy only if an interface uses it.
		resourceType, direction := "qos_policy_"+strings.ReplaceAll(kind, "-", "_"), "egress"
		if kind == "limiter" {
			direction = "ingress"
		}
		shared = append(shared, block("qos_interface", "test", `name = "eth2"`, direction+" = vyos_"+resourceType+".test.name"))
		return area{name: "qos " + kind, shared: strings.Join(shared, ""), kind: resourceType, absent: [][]string{words("qos interface eth2")}, key: []string{`name = "` + name + `"`}, id: name, by: "name",
			root: words("qos policy " + kind + " " + name), first: strings.Split(first, ";"), check1: strings.Split(check1, ";"), second: strings.Split(second, ";"), check2: strings.Split(check2, ";")}
	}
	shaper := policy("shaper", "tf-shaper", `bandwidth = "100mbit";default_bandwidth = "50%";default_queue_type = "fair-queue";classes = { "10" = { bandwidth = "20%", ceiling = "50%", priority = 1, matches = { web = { ip_destination_port = 443, ip_protocol = "tcp" } } }, "20" = { bandwidth = "10%", match_groups = [vyos_qos_traffic_match_group.test.name] } }`,
		"class 10 match web ip destination port 443;class 20 match-group tf-voice;default bandwidth 50%", `bandwidth = "200mbit";default_bandwidth = "50%"`, "bandwidth 200mbit;!class 10;!class 20",
		block("qos_traffic_match_group", "test", `name = "tf-voice"`, `matches = { sip = { ip_dscp = "EF" } }`))
	shaper.absent = append(shaper.absent, words("qos traffic-match-group tf-voice"))
	return []area{
		shaper,
		policy("limiter", "tf-limiter", `default_bandwidth = "10mbit";default_burst = "20k";classes = { "10" = { bandwidth = "1mbit", matches = { dns = { ip_destination_port = 53, ip_protocol = "udp" } } } }`, "default bandwidth 10mbit;class 10 bandwidth 1mbit",
			`default_bandwidth = "20mbit"`, "default bandwidth 20mbit;!class 10;!default burst"),
		policy("cake", "tf-cake", `bandwidth = "50mbit";rtt = 50;flow_isolation_nat = true`, "bandwidth 50mbit;rtt 50;flow-isolation nat", `bandwidth = "60mbit"`, "bandwidth 60mbit;!rtt;!flow-isolation nat"),
		policy("fq-codel", "tf-codel", `flows = 2048;target = 6`, "flows 2048;target 6", `flows = 4096`, "flows 4096;!target"),
		policy("fair-queue", "tf-fair", `hash_interval = 10;queue_limit = 64`, "hash-interval 10;queue-limit 64", `queue_limit = 32`, "queue-limit 32;!hash-interval"),
		policy("drop-tail", "tf-tail", `queue_limit = 500;description = "one two"`, "queue-limit 500", `queue_limit = 600`, "queue-limit 600;!description"),
		policy("rate-control", "tf-rate", `bandwidth = "10mbit";latency = 60`, "bandwidth 10mbit;latency 60", `bandwidth = "20mbit"`, "bandwidth 20mbit;!latency"),
		policy("network-emulator", "tf-emulator", `delay = 100;loss = 1`, "delay 100;loss 1", `delay = 50`, "delay 50;!loss"),
		policy("random-detect", "tf-red", `bandwidth = "10mbit";precedences = { "0" = { queue_limit = 100, maximum_threshold = 20, minimum_threshold = 10 } }`, "bandwidth 10mbit;precedence 0 queue-limit 100", `bandwidth = "20mbit"`, "bandwidth 20mbit;!precedence 0"),
		policy("priority-queue", "tf-priority", `default_queue_type = "drop-tail";classes = { "1" = { matches = { voip = { ip_dscp = "EF" } } } }`, "class 1 match voip ip dscp EF", `default_queue_type = "fair-queue"`, "!class 1;default queue-type fair-queue"),
		policy("round-robin", "tf-round", `default_queue_type = "fair-queue";classes = { "1" = { quantum = 1500, matches = { a = { ip_source_address = "192.0.2.0/24" } } } }`, "class 1 quantum 1500", `default_queue_type = "drop-tail";classes = { "2" = { matches = { a = { ip_source_address = "192.0.2.0/25" } } } }`, "!class 1;class 2 match a;default queue-type drop-tail"),
		policy("shaper-hfsc", "tf-hfsc", `bandwidth = "100mbit";default_linkshare_m2 = "10mbit";classes = { "10" = { linkshare_m2 = "20mbit", matches = { a = { ip_source_address = "192.0.2.0/24" } } } }`, "class 10 linkshare m2 20mbit", `bandwidth = "100mbit";default_linkshare_m2 = "20mbit";classes = { "20" = { linkshare_m2 = "30mbit", matches = { a = { ip_source_address = "192.0.2.0/24" } } } }`, "!class 10;class 20 linkshare m2 30mbit;default linkshare m2 20mbit"),
		{
			name: "qos interface", shared: block("qos_policy_fq_codel", "test", `name = "tf-egress"`) + block("qos_policy_limiter", "test", `name = "tf-ingress"`, `default_bandwidth = "10mbit"`), kind: "qos_interface", key: []string{`name = "eth2"`}, id: "eth2", by: "name", root: words("qos interface eth2"),
			first: []string{"egress = vyos_qos_policy_fq_codel.test.name", "ingress = vyos_qos_policy_limiter.test.name"}, check1: []string{"egress tf-egress", "ingress tf-ingress"},
			second: []string{"egress = vyos_qos_policy_fq_codel.test.name"}, check2: []string{"!ingress"},
		},
		{
			name: "haproxy", kind: "haproxy", id: "load-balancing haproxy", by: "services.%", root: words("load-balancing haproxy"),
			first: []string{`backends = { tf-web = { balance = "least-connection", http_check = { method = "get", uri = "/health" }, servers = { a = { address = "192.0.2.10", port = 80, check = {} }, b = { address = "192.0.2.11", port = 80, backup = true } } } }`,
				`services = { tf-http = { port = 8080, mode = "http", backends = ["tf-web"], rules = { 10 = { url_path_begin = ["/old"], set_redirect_location = "/new" } } } }`, "global_parameters_max_connections = 1000"},
			check1: []string{"backend tf-web server a check", "backend tf-web server b backup", "backend tf-web http-check uri /health", "service tf-http backend tf-web", "service tf-http rule 10 set redirect-location /new"},
			second: []string{`backends = { tf-web = { servers = { a = { address = "192.0.2.10", port = 80 } } } }`, `services = { tf-http = { port = 8081, backends = ["tf-web"] } }`},
			check2: []string{"service tf-http port 8081", "!backend tf-web server b", "!backend tf-web server a check", "!service tf-http rule 10", "!global-parameters max-connections"},
		},
		{
			name: "wan", shared: dummies, kind: "wan_load_balancing", key: []string{need}, id: "load-balancing wan", by: "interface_health.%", root: words("load-balancing wan"),
			first: []string{`interface_health = { dum974 = { nexthop = "192.0.2.254", failure_count = 3, tests = { 10 = { type = "ping", target = "192.0.2.253" } } }, dum975 = { nexthop = "198.51.100.254" } }`,
				`rules = { 10 = { inbound_interface = "eth2", interfaces = { dum974 = { weight = 10 }, dum975 = {} }, protocol = "all" } }`, "flush_connections = true"},
			check1: []string{"interface-health dum974 test 10 target 192.0.2.253", "rule 10 interface dum974 weight 10", "rule 10 interface dum975", "flush-connections"},
			second: []string{`interface_health = { dum975 = { nexthop = "198.51.100.254" } }`, `rules = { 10 = { inbound_interface = "eth2", interfaces = { dum975 = {} } } }`},
			check2: []string{"!interface-health dum974", "!rule 10 interface dum974", "!flush-connections"},
		},
	}
}

func remoteAccessAreas(certificates string) []area {
	dummy := dummyConfig("dum976", lan)
	groups := block("ipsec_ike_group", "test", `name = "tf-ra"`, `key_exchange = "ikev2"`, `proposal = { 10 = { dh_group = "14", encryption = "aes256", hash = "sha256" } }`) +
		block("ipsec_esp_group", "test", `name = "tf-ra"`, `proposal = { 10 = { encryption = "aes256", hash = "sha256" } }`)
	pools := `client_ip_pools = { tf-pool = { ranges = ["10.93.0.0/24"] } }`
	user := `authentication_local_users = { alice = { password = "tf-secret", static_ip = "10.93.0.5" } }`
	need := depends("vyos_interface_dummy.dum976")
	return []area{
		{
			name: "openconnect", shared: dummy + certificates, kind: "openconnect", id: "vpn openconnect", by: "network_settings_client_ip_settings_subnet", root: words("vpn openconnect"),
			key:    []string{need, `authentication_mode_local = "password"`, "ssl_ca_certificates = [vyos_pki_ca.test.name]", "ssl_certificate = vyos_pki_certificate.test.name", `network_settings_client_ip_settings_subnet = "10.94.0.0/24"`, "listen_ports_tcp = 8443", "listen_ports_udp = 8443"},
			first:  []string{`authentication_local_users = { alice = { password = "tf-secret" }, bob = { password = "tf-secret" } }`, `network_settings_name_servers = ["192.0.2.53", "192.0.2.52"]`, `network_settings_push_routes = ["192.0.2.0/24"]`},
			check1: []string{"authentication local-users username bob password tf-secret", "network-settings push-route 192.0.2.0/24"},
			second: []string{`authentication_local_users = { alice = { password = "tf-secret2" } }`}, check2: []string{"!authentication local-users username bob", "authentication local-users username alice password tf-secret2", "!network-settings push-route"},
		},
		{
			name: "sstp", shared: certificates, kind: "sstp", id: "vpn sstp", by: "gateway_address", root: words("vpn sstp"),
			key:   []string{`gateway_address = "10.93.0.254"`, pools, `default_pool = "tf-pool"`, "ssl_ca_certificate = vyos_pki_ca.test.name", "ssl_certificate = vyos_pki_certificate.test.name", "port = 9443", `authentication_mode = "local"`},
			first: []string{user, `name_servers = ["192.0.2.53"]`, `ppp_options_mppe = "deny"`}, check1: []string{"authentication local-users username alice static-ip 10.93.0.5", "ppp-options mppe deny", "client-ip-pool tf-pool range 10.93.0.0/24"},
			second: []string{`authentication_local_users = { bob = { password = "tf-secret" } }`}, check2: []string{"!authentication local-users username alice", "authentication local-users username bob", "!name-server"},
		},
		{
			name: "l2tp", shared: dummy + block("ipsec", "test", `interfaces = ["dum976"]`, need), kind: "l2tp", id: "vpn l2tp remote-access", by: "gateway_address", root: words("vpn l2tp"),
			key:   []string{depends("vyos_ipsec.test"), `gateway_address = "10.93.0.254"`, pools, `default_pool = "tf-pool"`, `outside_address = "192.0.2.1"`, `authentication_mode = "local"`},
			first: []string{user, `ipsec_settings_authentication_mode = "pre-shared-secret"`, `ipsec_settings_authentication_pre_shared_secret = "tf-secret"`, "mtu = 1400"}, check1: []string{"remote-access authentication local-users username alice", "remote-access ipsec-settings authentication pre-shared-secret tf-secret"},
			second: []string{user}, check2: []string{"!remote-access ipsec-settings authentication pre-shared-secret", "!remote-access mtu"},
		},
		{
			name: "ipsec", shared: dummy + certificates + groups + block("ipsec_remote_access_pool", "test", `name = "tf-pool"`, `prefix = "10.95.0.0/24"`, `name_servers = ["192.0.2.53"]`),
			kind: "ipsec_remote_access_connection", id: "tf-ra", by: "name", root: words("vpn ipsec remote-access connection tf-ra"),
			key: []string{need, `name = "tf-ra"`, "ike_group = vyos_ipsec_ike_group.test.name", "esp_group = vyos_ipsec_esp_group.test.name", `local_address = "192.0.2.1"`, "pools = [vyos_ipsec_remote_access_pool.test.name]", `authentication_server_mode = "x509"`,
				"authentication_x509_ca_certificates = [vyos_pki_ca.test.name]", "authentication_x509_certificate = vyos_pki_certificate.test.name", `authentication_local_id = "192.0.2.1"`, `authentication_client_mode = "eap-mschapv2"`},
			first: []string{`authentication_local_users = { alice = { password = "tf-secret" }, bob = { password = "tf-secret" } }`, "timeout = 3600", `local_prefixes = ["192.0.2.0/24"]`}, check1: []string{"authentication local-users username bob", "timeout 3600", "pool tf-pool"},
			second: []string{`authentication_local_users = { alice = { password = "tf-secret" } }`}, check2: []string{"!authentication local-users username bob", "!timeout", "!local prefix"},
			absent: [][]string{words("vpn ipsec remote-access pool tf-pool"), words("vpn ipsec ike-group tf-ra")},
		},
		{
			name: "ipsec radius", kind: "ipsec_remote_access", id: "vpn ipsec remote-access", by: "radius_timeout", root: words("vpn ipsec remote-access radius server"), key: []string{"radius_timeout = 5"},
			first: []string{`radius_servers = { "192.0.2.60" = { key = "tf-secret" }, "192.0.2.61" = { key = "tf-secret" } }`}, check1: []string{"192.0.2.60 key tf-secret", "192.0.2.61"},
			second: []string{`radius_servers = { "192.0.2.60" = { key = "tf-secret2" } }`}, check2: []string{"192.0.2.60 key tf-secret2", "!192.0.2.61"},
		},
	}
}

func runAreas(t *testing.T, areas []area, prepare func(*testing.T) bench) {
	for _, a := range areas {
		t.Run(a.name, func(t *testing.T) { a.run(prepare(t)) })
	}
}

func offline(t *testing.T) bench {
	_, b := simulated(t)
	return b
}

// newAreas needs a temporary router with the ports eth2 and eth3.
func newAreas(t *testing.T) bench {
	if os.Getenv("VYOS_TEST_AREAS") != "1" {
		t.Skip("set VYOS_TEST_AREAS=1 to add and remove the configuration in areas_test.go on a temporary router")
	}
	return acceptance(t)
}

func TestFirewallAreas(t *testing.T)     { runAreas(t, firewallAreas(), offline) }
func TestRoutingAreas(t *testing.T)      { runAreas(t, routingAreas(), offline) }
func TestServiceAreas(t *testing.T)      { runAreas(t, serviceAreas(pkiConfig(t)), offline) }
func TestTrafficAreas(t *testing.T)      { runAreas(t, trafficAreas(), offline) }
func TestRemoteAccessAreas(t *testing.T) { runAreas(t, remoteAccessAreas(pkiConfig(t)), offline) }

func TestAccFirewallAreas(t *testing.T)     { runAreas(t, firewallAreas(), newAreas) }
func TestAccRoutingAreas(t *testing.T)      { runAreas(t, routingAreas(), newAreas) }
func TestAccServiceAreas(t *testing.T)      { runAreas(t, serviceAreas(pkiConfig(t)), newAreas) }
func TestAccTrafficAreas(t *testing.T)      { runAreas(t, trafficAreas(), newAreas) }
func TestAccRemoteAccessAreas(t *testing.T) { runAreas(t, remoteAccessAreas(pkiConfig(t)), newAreas) }

// pkiConfig gives a CA, a certificate and DH parameters with the name "tf-area".
func pkiConfig(t *testing.T) string {
	ca, _, cert, key := certificates(t)
	name := `name = "tf-area"`
	return block("pki_ca", "test", name, `certificate = "`+ca+`"`) + block("pki_certificate", "test", name, `certificate = "`+cert+`"`, `private_key = "`+key+`"`) +
		block("pki_dh", "test", name, `parameters = "`+dhParameters+`"`)
}
