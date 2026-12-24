package provider

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccConfig(t *testing.T) { acceptance(t).raw("dum970", "dum971") }

func TestAccConfigRejectedCommit(t *testing.T) {
	b := acceptance(t)
	b.test([]string{"dum972"},
		resource.TestStep{
			Config:      b.config(rawConfig("interfaces dummy dum972", `jsonencode({ mtu = 1400, vrf = "absent" })`)),
			ExpectError: matches("VyOS rejected the request"),
		},
		resource.TestStep{
			Config: b.config(rawConfig("interfaces dummy dum972", `jsonencode({ mtu = 1400 })`)),
			Check:  b.on([]string{"interfaces", "dummy", "dum972"}, "mtu 1400"),
		},
	)
}

// ports gives access to the loopback interface, eth1, eth2, eth3 and bond900. The tests remove their configuration.
func ports(t *testing.T) bench {
	t.Helper()
	if os.Getenv("VYOS_TEST_PORTS") != "1" {
		t.Skip("set VYOS_TEST_PORTS=1 to change lo, eth1, eth2, eth3 and bond900 on the test router")
	}
	return acceptance(t)
}

// services gives access to the DHCP server and the DNS forwarder. The tests remove these services.
func services(t *testing.T) bench {
	t.Helper()
	if os.Getenv("VYOS_TEST_SERVICES") != "1" {
		t.Skip("set VYOS_TEST_SERVICES=1 to add and remove service dhcp-server and service dns forwarding on the test router")
	}
	return absent(acceptance(t), []string{"service", "dhcp-server"}, []string{"service", "dns", "forwarding"})
}

// absent stops the test if one of the paths is on the router, because the test would remove it.
func absent(b bench, paths ...[]string) bench {
	b.t.Helper()
	for _, path := range paths {
		if b.router.Exists(path...) {
			b.t.Fatalf("%v is on the router. This test would remove it", path)
		}
	}
	return b
}

func TestAccVRRP(t *testing.T) {
	if os.Getenv("VYOS_TEST_VRRP") != "1" {
		t.Skip("set VYOS_TEST_VRRP=1 to add and remove high-availability on the test router")
	}
	absent(acceptance(t), []string{"high-availability"}).vrrp("dum985")
}

// VyOS keeps some empty nodes, for example "vpn ipsec site-to-site". Thus the tests look for the entries.
var ipsecPaths = [][]string{
	{"vpn", "ipsec", "ike-group"}, {"vpn", "ipsec", "esp-group"}, {"vpn", "ipsec", "authentication", "psk"}, {"vpn", "ipsec", "site-to-site", "peer"},
	{"vpn", "ipsec", "options"}, {"vpn", "ipsec", "log"}, {"vpn", "ipsec", "interface"}, {"vpn", "ipsec", "disable-uniqreqids"},
}

func TestAccIPsec(t *testing.T) {
	if os.Getenv("VYOS_TEST_IPSEC") != "1" {
		t.Skip("set VYOS_TEST_IPSEC=1 to add and remove the names tf-test below vpn ipsec on the test router")
	}
	absent(acceptance(t), ipsecPaths...).ipsec("dum986")
}

func TestAccAccessLists(t *testing.T) {
	if os.Getenv("VYOS_TEST_NAT") != "1" {
		t.Skip("set VYOS_TEST_NAT=1 to add and remove access-list 150 and access-list6 tf-test on the test router")
	}
	absent(acceptance(t), []string{"policy", "access-list", "150"}, []string{"policy", "access-list6", "tf-test"}).accessLists()
}

func TestAccNAT(t *testing.T) {
	if os.Getenv("VYOS_TEST_NAT") != "1" {
		t.Skip("set VYOS_TEST_NAT=1 to add and remove NAT rules and firewall groups on the test router")
	}
	paths := [][]string{{"nat", "source", "rule"}, {"nat", "destination", "rule"}, {"nat", "static", "rule"}}
	for _, kind := range []string{"address", "network", "port", "domain", "mac", "interface"} {
		paths = append(paths, []string{"firewall", "group", kind + "-group", "tf-test"})
	}
	absent(acceptance(t), paths...).nat("dum987")
}

func TestAccRenameGroup(t *testing.T) {
	if os.Getenv("VYOS_TEST_NAT") != "1" {
		t.Skip("set VYOS_TEST_NAT=1 to add and remove NAT rules and firewall groups on the test router")
	}
	groups := []string{"firewall", "group", "address-group"}
	absent(acceptance(t), append(groups[:3:3], "tf-test"), append(groups[:3:3], "tf-test2"), []string{"nat", "destination", "rule"}).renameGroup()
}

func TestAccMonitoring(t *testing.T) {
	if os.Getenv("VYOS_TEST_MONITORING") != "1" {
		t.Skip("set VYOS_TEST_MONITORING=1 to add and remove telegraf and the exporters on the test router")
	}
	absent(acceptance(t), []string{"service", "monitoring", "telegraf"}, []string{"service", "monitoring", "prometheus", "node-exporter"},
		[]string{"service", "monitoring", "prometheus", "frr-exporter"}, []string{"service", "monitoring", "prometheus", "blackbox-exporter"}).monitoring("dum988")
}

func TestAccBGP(t *testing.T) {
	if os.Getenv("VYOS_TEST_BGP") != "1" {
		t.Skip("set VYOS_TEST_BGP=1 to add and remove protocols bgp and the policies with the name tf-test on the test router")
	}
	absent(acceptance(t), []string{"protocols", "bgp"}, []string{"policy", "route-map", "tf-test"},
		[]string{"policy", "prefix-list", "tf-test"}, []string{"policy", "prefix-list6", "tf-test"}).bgp()
}

func TestAccDHCP(t *testing.T) { services(t).dhcp("dum980") }

func TestAccDNS(t *testing.T) { services(t).dns("dum981") }

// routes gives access to the static routes of the tests. The tests remove these routes.
func routes(t *testing.T) bench {
	t.Helper()
	if os.Getenv("VYOS_TEST_ROUTES") != "1" {
		t.Skip("set VYOS_TEST_ROUTES=1 to add and remove the routes 198.51.100.0/24 and 2001:db8:100::/48 on the test router")
	}
	return acceptance(t)
}

func TestAccStaticRoute(t *testing.T) {
	routes(t).staticRoute("", "198.51.100.0/24", "10.99.77.201", "10.99.77.202", "10.99.77.2")
}

func TestAccStaticRoute6(t *testing.T) {
	routes(t).staticRoute("6", "2001:db8:100::/48", "2001:db8::1", "2001:db8::2", "2001:db8::3")
}

func TestAccLoopback(t *testing.T) { ports(t).loopback() }

func TestAccEthernet(t *testing.T) {
	b := ports(t)
	base := []string{"interfaces", "ethernet", "eth1"}
	b.vlans("ethernet", "eth1", [][]string{append(base, "vif"), append(base, "description"), append(base, "mtu")}, "mtu = 1500")
}

func TestAccBonding(t *testing.T) {
	b := ports(t)
	b.vlans("bonding", "bond900", [][]string{{"interfaces", "bonding", "bond900"}},
		`members = ["eth2", "eth3"]`, `mode = "802.3ad"`, `hash_policy = "layer3+4"`, `min_links = 1`)
}

// systemParts gives access to the basic settings. The tests remove them, thus use a temporary router.
func systemParts(t *testing.T) bench {
	t.Helper()
	if os.Getenv("VYOS_TEST_SYSTEM") != "1" {
		t.Skip("set VYOS_TEST_SYSTEM=1 to change and remove the host name, NTP, SSH, syslog and login settings of a temporary router")
	}
	return acceptance(t)
}

func TestAccSystem(t *testing.T) {
	b := systemParts(t)
	b.router.Set("system", "host-name", "vyos") // as in a new installation
	b.system()
}

func TestAccTuning(t *testing.T) {
	b := absent(systemParts(t), []string{"system", "sysctl"}, []string{"system", "conntrack"})
	b.router.Set("system", "option", "reboot-on-upgrade-failure", "5") // as in a new installation
	b.tuning()
}

func TestAccSystemServices(t *testing.T) {
	b := absent(systemParts(t), []string{"service", "ssh"})
	b.router.Set("service", "ntp", "server", "time1.vyos.net") // as in a new installation
	b.router.Set("system", "syslog", "local", "facility", "all", "level", "info")
	b.systemServices()
}

func TestAccLogin(t *testing.T) {
	absent(systemParts(t), []string{"system", "login", "user", "tf-test"}, []string{"system", "login", "banner"},
		[]string{"system", "login", "radius"}, []string{"system", "login", "timeout"}).login()
}

func policies(t *testing.T) bench {
	t.Helper()
	if os.Getenv("VYOS_TEST_POLICIES") != "1" {
		t.Skip("set VYOS_TEST_POLICIES=1 to add and remove protocols bfd and the policy lists on the test router")
	}
	return acceptance(t)
}

func TestAccLists(t *testing.T) {
	absent(policies(t), []string{"policy", "as-path-list", "tf-test"}, []string{"policy", "community-list", "150"},
		[]string{"policy", "extcommunity-list", "tf-test"}, []string{"policy", "large-community-list", "tf-test"}).lists()
}

func TestAccBFD(t *testing.T) {
	absent(policies(t), []string{"protocols", "bfd", "profile"}, []string{"protocols", "bfd", "peer"}).bfd()
}

func TestAccSyncGroup(t *testing.T) {
	if os.Getenv("VYOS_TEST_VRRP") != "1" {
		t.Skip("set VYOS_TEST_VRRP=1 to add and remove high-availability on the test router")
	}
	absent(acceptance(t), []string{"high-availability"}).syncGroup("dum989")
}

func firewalls(t *testing.T) bench {
	t.Helper()
	if os.Getenv("VYOS_TEST_FIREWALL") != "1" {
		t.Skip("set VYOS_TEST_FIREWALL=1 to add and remove firewall rules, zones and options on the test router")
	}
	return acceptance(t)
}

func TestAccFirewall(t *testing.T) {
	absent(firewalls(t), []string{"firewall", "ipv4", "input", "filter"}, []string{"firewall", "ipv4", "forward", "filter"}, []string{"firewall", "ipv6", "forward", "filter"}, []string{"firewall", "global-options"}).firewall("10.99.77.0/24")
}

func TestAccZones(t *testing.T) {
	absent(firewalls(t), []string{"firewall", "zone"}).zones("dum982", "dum983")
}

func TestAccTunnels(t *testing.T) {
	absent(ports(t), []string{"interfaces", "wireguard", "wg900"}, []string{"interfaces", "tunnel", "tun900"}).tunnels("dum984")
}

func TestAccBridge(t *testing.T) {
	absent(ports(t), []string{"interfaces", "bridge", "br900"}).bridge("eth2", "eth3")
}

func TestAccRouteBasedIPsec(t *testing.T) {
	if os.Getenv("VYOS_TEST_IPSEC") != "1" {
		t.Skip("set VYOS_TEST_IPSEC=1 to add and remove vti900, the names tf-test and the options below vpn ipsec on the test router")
	}
	absent(acceptance(t), append(ipsecPaths[:len(ipsecPaths):len(ipsecPaths)], []string{"interfaces", "vti", "vti900"})...).routeBased("dum986")
}

func routing(t *testing.T) bench {
	t.Helper()
	if os.Getenv("VYOS_TEST_ROUTING") != "1" {
		t.Skip("set VYOS_TEST_ROUTING=1 to add and remove protocols ospf, protocols ospfv3, the VRF tf-red and the names tf-test below pki on the test router")
	}
	return acceptance(t)
}

func TestAccVRF(t *testing.T) { absent(routing(t), []string{"vrf", "name", "tf-red"}).vrf("dum990") }

func TestAccOSPF(t *testing.T) {
	absent(routing(t), []string{"protocols", "ospf"}, []string{"protocols", "ospfv3"}).ospf("dum991")
}

func TestAccPKI(t *testing.T) {
	absent(routing(t), []string{"pki", "ca"}, []string{"pki", "certificate"}, []string{"pki", "dh"}, []string{"pki", "key-pair"}, []string{"pki", "openssh"}).pki()
}
