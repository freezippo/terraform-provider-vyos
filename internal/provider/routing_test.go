package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func block(kind, name string, lines ...string) string {
	return fmt.Sprintf("resource \"vyos_%s\" %q {\n  %s\n}\n", kind, name, strings.Join(lines, "\n  "))
}

// vrrp has the steps for the simulated server and for the test router.
func (b bench) vrrp(iface string) {
	b.t.Helper()
	root := []string{"high-availability"}
	base := append(root, "vrrp", "group", "tf-test")
	config := func(lines ...string) string {
		lines = append([]string{`name = "tf-test"`, "interface = vyos_interface_dummy." + iface + ".name", "vrid = 77"}, lines...)
		return b.config(dummyConfig(iface, `addresses = ["192.0.2.1/24"]`), block("vrrp_group", "test", lines...))
	}
	b.testPaths([][]string{root, {"interfaces", "dummy", iface}},
		resource.TestStep{
			Config: config(`addresses = { "192.0.2.10/24" = {}, "192.0.2.11/24" = {} }`, "priority = 200", "no_preempt = true",
				`authentication_type = "plaintext-password"`, `authentication_password = "tf-secr"`),
			Check: b.on(base, "address 192.0.2.10/24", "address 192.0.2.11/24", "priority 200", "no-preempt", "authentication password tf-secr"),
		},
		b.importStep("vyos_vrrp_group.test", "tf-test"),
		resource.TestStep{
			Config: config(`addresses = { "192.0.2.10/24" = {} }`, "priority = 150", "advertise_interval = 2"),
			Check:  b.on(base, "!address 192.0.2.11/24", "priority 150", "advertise-interval 2", "!no-preempt", "!authentication"),
		},
	)
}

// bgp has the steps for the simulated server and for the test router.
func (b bench) bgp() {
	b.t.Helper()
	root := []string{"protocols", "bgp"}
	policies := block("prefix_list", "test", `name = "tf-test"`, `rule = {
		10 = { action = "permit", prefix = "198.51.100.0/24", le = 28 }
		20 = { action = "deny", prefix = "0.0.0.0/0", le = 32 }
	}`) + block("prefix_list6", "test", `name = "tf-test"`, `rule = { 10 = { action = "permit", prefix = "2001:db8::/32", ge = 48 } }`)
	routeMap := func(preference int) string {
		return block("route_map", "test", `name = "tf-test"`, fmt.Sprintf(`rule = {
			10 = { action = "permit", match_ip_address_prefix_list = vyos_prefix_list.test.name, set_local_preference = %d, set_community_add = ["65000:1"] }
			20 = { action = "permit", match_ipv6_address_prefix_list = vyos_prefix_list6.test.name, set_as_path_prepend = "65000 65000" }
			30 = { action = "deny" }
		}`, preference))
	}
	bgp := func(lines ...string) string {
		return block("bgp", "test", append([]string{"system_as = 65000", `parameters_router_id = "192.0.2.1"`}, lines...)...)
	}
	neighbor := func(lines ...string) string {
		return block("bgp_neighbor", "test", append([]string{`address = "192.0.2.250"`, "depends_on = [vyos_bgp.test]"}, lines...)...)
	}
	importBGP := b.importStep("vyos_bgp.test", "protocols bgp")
	importBGP.ImportStateVerifyIdentifierAttribute = "system_as"
	importNeighbor := b.importStep("vyos_bgp_neighbor.test", "192.0.2.250")
	importNeighbor.ImportStateVerifyIdentifierAttribute = "address"
	b.testPaths([][]string{root, {"policy", "route-map", "tf-test"}, {"policy", "prefix-list", "tf-test"}, {"policy", "prefix-list6", "tf-test"}},
		resource.TestStep{
			Config: b.config(policies, routeMap(200),
				bgp(`ipv4_unicast = { network = { "198.51.100.0/24" = {} }, redistribute_connected = {}, redistribute_static = { route_map = vyos_route_map.test.name } }`,
					`peer_group = { TF-RANGE = { remote_as = "external", ipv4_unicast = {} } }`,
					`listen_range = { "203.0.113.0/24" = { peer_group = "TF-RANGE" } }`),
				neighbor(`remote_as = "65001"`, `password = "tf-secret"`, "ebgp_multihop = 2",
					`ipv4_unicast = { route_map_export = vyos_route_map.test.name, nexthop_self = {}, soft_reconfiguration_inbound = true }`,
					"ipv6_unicast = {}")),
			Check: b.on(root, "system-as 65000", "address-family ipv4-unicast network 198.51.100.0/24",
				"address-family ipv4-unicast redistribute connected", "address-family ipv4-unicast redistribute static route-map tf-test",
				"peer-group TF-RANGE address-family ipv4-unicast", "listen range 203.0.113.0/24 peer-group TF-RANGE",
				"neighbor 192.0.2.250 address-family ipv4-unicast nexthop-self", "neighbor 192.0.2.250 address-family ipv6-unicast"),
		},
		importBGP, importNeighbor,
		b.importStep("vyos_route_map.test", "tf-test"), b.importStep("vyos_prefix_list.test", "tf-test"),
		resource.TestStep{
			Config: b.config(policies, routeMap(300), bgp(`ipv4_unicast = { redistribute_connected = { metric = 5 } }`, "timers_holdtime = 30", "timers_keepalive = 10"),
				neighbor(`remote_as = "internal"`, `description = "one two"`, "shutdown = true", `ipv4_unicast = { route_map_export = vyos_route_map.test.name }`)),
			Check: b.on(root, "!listen range", "!peer-group", "!address-family ipv4-unicast network", "address-family ipv4-unicast redistribute connected metric 5",
				"!address-family ipv4-unicast redistribute static", "neighbor 192.0.2.250 shutdown", "!neighbor 192.0.2.250 password",
				"!neighbor 192.0.2.250 address-family ipv6-unicast", "!neighbor 192.0.2.250 address-family ipv4-unicast nexthop-self"),
		},
		resource.TestStep{ // the neighbor goes away, BGP stays
			Config: b.config(policies, routeMap(300), bgp()),
			Check:  b.on(root, "system-as 65000", "!neighbor 192.0.2.250", "!address-family ipv4-unicast"),
		},
	)
}

// ipsec has the steps for the simulated server and for the test router.
func (b bench) ipsec(iface string) {
	b.t.Helper()
	root := []string{"vpn", "ipsec"}
	groups := func(ike, esp string) string {
		return block("ipsec_ike_group", "test", `name = "tf-test"`, `key_exchange = "ikev2"`, ike) +
			block("ipsec_esp_group", "test", `name = "tf-test"`, esp)
	}
	psk := func(secret string) string {
		return block("ipsec_psk", "test", `name = "tf-test"`, `ids = ["192.0.2.1", "192.0.2.251"]`, fmt.Sprintf("secret = %q", secret))
	}
	peer := func(lines ...string) string {
		return block("ipsec_site_to_site_peer", "test", append([]string{`name = "tf-test"`, "ike_group = vyos_ipsec_ike_group.test.name",
			"default_esp_group = vyos_ipsec_esp_group.test.name", `authentication_mode = "pre-shared-secret"`, `local_address = "192.0.2.1"`,
			`remote_addresses = ["192.0.2.251"]`, "depends_on = [vyos_ipsec_psk.test, vyos_interface_dummy." + iface + "]"}, lines...)...)
	}
	dummy := dummyConfig(iface, `addresses = ["192.0.2.1/24"]`)
	step := func(paths []string, resources ...string) resource.TestStep {
		return resource.TestStep{Config: b.config(append(resources, dummy)...), Check: b.on(root, paths...)}
	}
	var absent [][]string
	for _, path := range []string{"ike-group", "esp-group", "authentication psk", "site-to-site peer"} {
		absent = append(absent, append(append([]string{}, root...), append(strings.Fields(path), "tf-test")...))
	}
	b.testPaths(append(absent, []string{"interfaces", "dummy", iface}),
		step([]string{"ike-group tf-test dead-peer-detection", "ike-group tf-test proposal 1 dh-group 14", "esp-group tf-test proposal 1 encryption aes256",
			"authentication psk tf-test secret tf-secret-1", "site-to-site peer tf-test tunnel 0 local prefix 198.51.100.0/25",
			"site-to-site peer tf-test tunnel 1 remote port 443"},
			groups(`dead_peer_detection = {}
  proposal = { 1 = { dh_group = 14, encryption = "aes256", hash = "sha256" } }`, `proposal = { 1 = { encryption = "aes256", hash = "sha256" } }`),
			psk("tf-secret-1"), peer(`connection_type = "none"`, `authentication_remote_id = "192.0.2.251"`, `tunnel = {
				0 = { local_prefixes = ["198.51.100.0/25"], remote_prefixes = ["198.51.100.128/25"] }
				1 = { local_prefixes = ["203.0.113.0/25"], remote_prefixes = ["203.0.113.128/25"], protocol = "tcp", remote_port = 443 }
			}`)),
		b.importStep("vyos_ipsec_ike_group.test", "tf-test"), b.importStep("vyos_ipsec_esp_group.test", "tf-test"),
		b.importStep("vyos_ipsec_psk.test", "tf-test"), b.importStep("vyos_ipsec_site_to_site_peer.test", "tf-test"),
		step([]string{"ike-group tf-test dead-peer-detection action restart", "ike-group tf-test lifetime 3600", "!ike-group tf-test proposal 2",
			"authentication psk tf-test secret tf-secret-2", "!authentication psk tf-test secret tf-secret-1", "!site-to-site peer tf-test tunnel 1",
			"site-to-site peer tf-test disable"},
			groups(`dead_peer_detection = { action = "restart" }
  lifetime = 3600
  proposal = { 1 = { dh_group = 19, encryption = "aes256gcm128", hash = "sha256" } }`, `proposal = { 1 = { encryption = "aes256gcm128", hash = "sha256" } }`),
			psk("tf-secret-2"), peer(`connection_type = "none"`, "disable = true", `tunnel = {
				0 = { local_prefixes = ["198.51.100.0/25"], remote_prefixes = ["198.51.100.128/25"] }
			}`)),
	)
}

func TestIPsec(t *testing.T) {
	_, b := simulated(t)
	b.ipsec("dum0")
}

func TestVRRP(t *testing.T) {
	_, b := simulated(t)
	b.vrrp("dum0")
}

func TestBGP(t *testing.T) {
	_, b := simulated(t)
	b.bgp()
}

func TestBGPPasswordInError(t *testing.T) {
	s, b := simulated(t)
	b.testPaths(nil, resource.TestStep{
		PreConfig: func() { s.FailNextCommit("the password hunter2 is not correct", 0) },
		Config:    b.config(block("bgp_neighbor", "test", `address = "192.0.2.250"`, `password = "hunter2"`)), ExpectError: matches("the password *** is not correct"),
	})
}
