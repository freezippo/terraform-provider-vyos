package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// tunnels has the steps for the simulated server and for the test router.
func (b bench) tunnels(iface string) {
	b.t.Helper()
	root := []string{"interfaces"}
	// These keys are only for the tests.
	const key1, key2 = "aAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAFA=", "cAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAFA="
	const public1, public2 = "xTIBA5rboUvnH4htodjb6e697QjLERt1NAB4mZqp8Dg=", "TrMvSoP4jYQlY6RIzBgbssQqY3vxI2Pi+y71lOWWXX0="
	dummy := dummyConfig(iface, `addresses = ["192.0.2.1/24"]`)
	b.testPaths([][]string{{"interfaces", "wireguard", "wg900"}, {"interfaces", "tunnel", "tun900"}, {"interfaces", "dummy", iface}},
		resource.TestStep{
			Config: b.config(dummy,
				block("interface_wireguard", "test", `name = "wg900"`, `addresses = ["198.51.100.1/30"]`, "port = 51820", `private_key = "`+key1+`"`, `peers = {
					a = { public_key = "`+public1+`", allowed_ips = ["198.51.100.2/32", "203.0.113.0/24"], address = "192.0.2.2", port = 51820, persistent_keepalive = 25, preshared_key = "`+key2+`" }
					b = { public_key = "`+public2+`", allowed_ips = ["198.51.100.3/32"] }
				}`),
				block("interface_tunnel", "test", `name = "tun900"`, `encapsulation = "gre"`, `source_address = "192.0.2.1"`, `remote = "192.0.2.3"`,
					`addresses = ["198.51.100.5/30"]`, `parameters_ip_key = "7"`, "parameters_ip_ttl = 64", "depends_on = [vyos_interface_dummy."+iface+"]")),
			Check: b.on(root, "wireguard wg900 peer a allowed-ips 203.0.113.0/24", "wireguard wg900 peer a preshared-key", "wireguard wg900 peer b",
				"tunnel tun900 encapsulation gre", "tunnel tun900 parameters ip key 7"),
		},
		b.importStep("vyos_interface_wireguard.test", "wg900"), b.importStep("vyos_interface_tunnel.test", "tun900"),
		resource.TestStep{
			Config: b.config(dummy,
				block("interface_wireguard", "test", `name = "wg900"`, "port = 51821", `private_key = "`+key2+`"`, `peers = {
					a = { public_key = "`+public1+`", allowed_ips = ["198.51.100.2/32"], disable = true }
				}`),
				block("interface_tunnel", "test", `name = "tun900"`, `encapsulation = "gre"`, `source_address = "192.0.2.1"`, `remote = "192.0.2.4"`, "mtu = 1400",
					"depends_on = [vyos_interface_dummy."+iface+"]")),
			Check: b.on(root, "!wireguard wg900 peer b", "wireguard wg900 peer a disable", "!wireguard wg900 peer a preshared-key", "!wireguard wg900 address",
				"tunnel tun900 remote 192.0.2.4", "!tunnel tun900 parameters ip key", "!tunnel tun900 address"),
		},
	)
}

// bridge has the steps for the simulated server and for the test router. VyOS made the members.
func (b bench) bridge(first, second string) {
	b.t.Helper()
	base := []string{"interfaces", "bridge", "br900"}
	config := func(lines ...string) string {
		return b.config(block("interface_bridge", "test", append([]string{`name = "br900"`}, lines...)...))
	}
	b.testPaths([][]string{base},
		resource.TestStep{
			Config: config("enable_vlan = true", "stp = true", "igmp_snooping = true", `members = { `+first+` = { allowed_vlans = ["10", "20-30"], native_vlan = 10 }, `+second+` = { cost = 50, isolated = true } }`,
				`vif = { "10" = { addresses = ["198.51.100.1/25"], description = "one two" } }`),
			Check: b.on(base, "enable-vlan", "stp", "member interface "+first+" allowed-vlan 20-30", "member interface "+second+" isolated", "vif 10 address 198.51.100.1/25"),
		},
		b.importStep("vyos_interface_bridge.test", "br900"),
		resource.TestStep{
			Config: config(`members = { `+first+` = {} }`, `addresses = ["198.51.100.1/24"]`, "aging = 100"),
			Check: b.on(base, "member interface "+first, "!member interface "+second, "!member interface "+first+" allowed-vlan", "!vif 10", "!enable-vlan",
				"!stp", "aging 100"),
		},
	)
}

// routeBased has the steps for the simulated server and for the test router: IPsec with a VTI.
func (b bench) routeBased(iface string) {
	b.t.Helper()
	root := []string{}
	shared := dummyConfig(iface, `addresses = ["192.0.2.1/24"]`) +
		block("ipsec_ike_group", "test", `name = "tf-test"`, `key_exchange = "ikev2"`, `proposal = { 1 = { dh_group = 14, encryption = "aes256", hash = "sha256" } }`) +
		block("ipsec_esp_group", "test", `name = "tf-test"`, `proposal = { 1 = { encryption = "aes256", hash = "sha256" } }`) +
		block("ipsec_psk", "test", `name = "tf-test"`, `ids = ["192.0.2.1", "192.0.2.251"]`, `secret = "tf-secret"`) +
		block("ipsec_site_to_site_peer", "test", `name = "tf-test"`, "ike_group = vyos_ipsec_ike_group.test.name", `authentication_mode = "pre-shared-secret"`,
			`authentication_remote_id = "192.0.2.251"`, `local_address = "192.0.2.1"`, `remote_addresses = ["192.0.2.251"]`, `connection_type = "none"`,
			"vti_bind = vyos_interface_vti.test.name", "vti_esp_group = vyos_ipsec_esp_group.test.name", "depends_on = [vyos_ipsec_psk.test, vyos_interface_dummy."+iface+"]")
	vti := func(lines ...string) string {
		return block("interface_vti", "test", append([]string{`name = "vti900"`, `addresses = ["198.51.100.1/30"]`}, lines...)...)
	}
	b.testPaths([][]string{{"interfaces", "vti", "vti900"}, {"vpn", "ipsec", "site-to-site", "peer", "tf-test"}, {"vpn", "ipsec", "options", "disable-route-autoinstall"},
		{"vpn", "ipsec", "log", "level"}, {"interfaces", "dummy", iface}},
		resource.TestStep{
			Config: b.config(shared, vti(`description = "one two"`), block("ipsec", "test", "options_disable_route_autoinstall = true", "log_level = 1", `log_subsystems = ["ike", "knl"]`)),
			Check: b.on(root, "vpn ipsec options disable-route-autoinstall", "vpn ipsec log subsystem knl", "vpn ipsec site-to-site peer tf-test vti bind vti900",
				"interfaces vti vti900 address 198.51.100.1/30"),
		},
		b.importStep("vyos_interface_vti.test", "vti900"), b.importBy("vyos_ipsec.test", "vpn ipsec", "log_level"),
		resource.TestStep{
			Config: b.config(shared, vti("mtu = 1400"), block("ipsec", "test", "log_level = 2")),
			Check:  b.on(root, "vpn ipsec log level 2", "!vpn ipsec options disable-route-autoinstall", "!vpn ipsec log subsystem knl", "interfaces vti vti900 mtu 1400"),
		},
		resource.TestStep{Config: b.config(shared, vti()), Check: b.on(root, "!vpn ipsec log level", "vpn ipsec site-to-site peer tf-test")}, // the peer stays
	)
}

func TestTunnels(t *testing.T) {
	_, b := simulated(t)
	b.tunnels("dum0")
}

func TestBridge(t *testing.T) {
	_, b := simulated(t)
	b.bridge("eth2", "eth3")
}

func TestRouteBasedIPsec(t *testing.T) {
	_, b := simulated(t)
	b.routeBased("dum0")
}
