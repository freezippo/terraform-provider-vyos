package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// dhcp has the steps for the simulated server and for the test router.
func (b bench) dhcp(dummy string) {
	b.t.Helper()
	service := []string{"service", "dhcp-server"}
	base := append(service, "shared-network-name", "tf-test")
	subnet := "subnet 192.0.2.0/25 "
	config := func(network string, lines ...string) string {
		return b.config(dummyConfig(dummy, `addresses = ["192.0.2.1/25"]`), fmt.Sprintf(
			"resource \"vyos_dhcp_server_network\" \"test\" {\n  name = %q\n  subnet = { \"192.0.2.0/25\" = {\n    subnet_id = 1\n    %s\n  } }\n  depends_on = [%s.%s]\n}\n",
			network, strings.Join(lines, "\n    "), dummyType, dummy))
	}
	full := func(servers string) string {
		return config("tf-test", `lease = 3600`, `option_default_router = "192.0.2.1"`, `option_name_servers = [`+servers+`]`,
			`range = { main = { start = "192.0.2.10", stop = "192.0.2.20" } }`,
			`static_mapping = { printer = { mac = "02:00:00:00:00:10", ip_address = "192.0.2.30" } }`,
			`option_static_route = { "198.51.100.0/24" = { next_hop = "192.0.2.2" } }`)
	}
	first := full(`"192.0.2.9", "192.0.2.8"`)
	servers := func(values ...string) resource.TestCheckFunc {
		var checks []resource.TestCheckFunc
		for i, v := range values {
			checks = append(checks, resource.TestCheckResourceAttr("vyos_dhcp_server_network.test",
				fmt.Sprintf("subnet.192.0.2.0/25.option_name_servers.%d", i), v))
		}
		return resource.ComposeAggregateTestCheckFunc(checks...)
	}
	b.testPaths([][]string{service, {"interfaces", "dummy", dummy}},
		resource.TestStep{Config: first, Check: resource.ComposeAggregateTestCheckFunc(
			b.on(base, subnet+"lease 3600", subnet+"range main start 192.0.2.10", subnet+"static-mapping printer mac"),
			servers("192.0.2.9", "192.0.2.8"),
		)},
		b.importStep("vyos_dhcp_server_network.test", "tf-test"),
		resource.TestStep{Config: full(`"192.0.2.8", "192.0.2.9"`), Check: servers("192.0.2.8", "192.0.2.9")}, // a different sequence
		resource.TestStep{
			Config: config("tf-test", `range = { main = { start = "192.0.2.11", stop = "192.0.2.20" } }`),
			Check:  b.on(base, subnet+"range main start 192.0.2.11", "!"+subnet+"static-mapping", "!"+subnet+"option", "!"+subnet+"lease"),
		},
		resource.TestStep{ // this step removes the last network and then adds a network
			Config: config("tf-test2", `range = { main = { start = "192.0.2.11", stop = "192.0.2.20" } }`),
			Check:  b.on(service, "shared-network-name tf-test2", "!shared-network-name tf-test"),
		},
	)
}

// dns has the steps for the simulated server and for the test router.
func (b bench) dns(dummy string) {
	b.t.Helper()
	base := []string{"service", "dns", "forwarding"}
	const address = "vyos_dns_forwarding.test"
	config := func(lines ...string) string {
		return b.config(dummyConfig(dummy, `addresses = ["192.0.2.129/25"]`), fmt.Sprintf(
			"resource \"vyos_dns_forwarding\" \"test\" {\n  listen_addresses = [\"192.0.2.129\"]\n  allow_from = [\"192.0.2.128/25\"]\n  %s\n  depends_on = [%s.%s]\n}\n",
			strings.Join(lines, "\n  "), dummyType, dummy))
	}
	importStep := b.importStep(address, "service dns forwarding")
	importStep.ImportStateVerifyIdentifierAttribute = "cache_size"
	b.testPaths([][]string{base, {"interfaces", "dummy", dummy}},
		resource.TestStep{
			Config: config(`cache_size = 5000`, `name_server = { "192.0.2.200" = {}, "192.0.2.201" = { port = 5353 } }`,
				`domain = { "example.com" = { name_server = { "192.0.2.202" = {} }, recursion_desired = true } }`,
				`authoritative_domain = { "example.net" = { records_a = { www = { addresses = ["192.0.2.140"], ttl = 60 } } } }`),
			Check: b.on(base, "name-server 192.0.2.200", "name-server 192.0.2.201 port 5353", "domain example.com recursion-desired",
				"authoritative-domain example.net records a www address 192.0.2.140"),
		},
		importStep,
		resource.TestStep{
			Config: config(`cache_size = 6000`, `name_server = { "192.0.2.200" = {} }`, `no_serve_rfc1918 = true`),
			Check:  b.on(base, "cache-size 6000", "no-serve-rfc1918", "!name-server 192.0.2.201", "!domain", "!authoritative-domain"),
		},
	)
}

func TestDHCP(t *testing.T) {
	_, b := simulated(t)
	b.dhcp("dum0")
}

func TestDNS(t *testing.T) {
	_, b := simulated(t)
	b.dns("dum0")
}

func TestServiceErrors(t *testing.T) {
	s, b := simulated(t)
	s.Set("service", "dns", "forwarding", "system")
	const dns = "resource \"vyos_dns_forwarding\" \"test\" {\n  listen_addresses = [\"192.0.2.1\"]\n  allow_from = [\"192.0.2.0/24\"]\n}\n"
	const dhcp = "resource \"vyos_dhcp_server_network\" \"test\" {\n  name = \"lan\"\n  subnet = { \"192.0.2.0/24\" = { %s } }\n}\n"
	b.testPaths(nil,
		resource.TestStep{Config: b.config(dns), ExpectError: matches("import it with this ID: service dns forwarding")},
		resource.TestStep{Config: b.config(dns), ResourceName: "vyos_dns_forwarding.test", ImportState: true, ImportStateId: "dns", ExpectError: matches("Use this ID: service dns forwarding")},
		resource.TestStep{Config: b.config(fmt.Sprintf(dhcp, "")), ExpectError: matches(`"subnet_id" is required`)},
		resource.TestStep{Config: b.config(fmt.Sprintf(dhcp, `subnet_id = 1, option_name_servers = ["192.0.2.1", "192.0.2.1"]`)), ExpectError: matches("duplicate")},
	)
	if s.Count("/configure") != 0 {
		t.Error("the provider changed the router")
	}
}
