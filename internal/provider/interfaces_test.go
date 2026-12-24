package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// interfaceConfig writes one interface. The OpenTofu name is always "test".
func interfaceConfig(kind, name string, lines ...string) string {
	return fmt.Sprintf("resource \"vyos_interface_%s\" \"test\" {\n  name = %q\n  %s\n}\n", kind, name, strings.Join(lines, "\n  "))
}

// on examines paths below one interface. A path that starts with "!" must be absent.
func (b bench) on(base []string, paths ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		for _, text := range paths {
			items, absent := strings.CutPrefix(text, "!")
			path := append(append([]string{}, base...), strings.Fields(items)...)
			if b.router.Exists(path...) == absent {
				return fmt.Errorf("%v: absent is not %v", path, absent)
			}
		}
		return nil
	}
}

func (b bench) importStep(address, id string) resource.TestStep {
	return resource.TestStep{
		ResourceName: address, ImportState: true, ImportStateId: id,
		ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "name",
	}
}

// vlans changes the VLANs of an ethernet or bonding interface. The extra lines are in each configuration.
func (b bench) vlans(kind, name string, absent [][]string, extra ...string) {
	b.t.Helper()
	base := []string{"interfaces", kind, name}
	address := "vyos_interface_" + kind + ".test"
	config := func(lines ...string) string { return b.config(interfaceConfig(kind, name, append(lines, extra...)...)) }
	last := config(`description = "one two"`, `vif = { "900" = { addresses = ["198.51.100.1/25"], description = "first vlan" } }`)
	var steps []resource.TestStep
	if b.router.Exists(append(base, "offload")...) {
		// VyOS writes the offload settings of a new port. Thus the port must be imported.
		steps = append(steps,
			resource.TestStep{Config: config(), ExpectError: matches("import it with this ID: " + name)},
			resource.TestStep{Config: config(), ResourceName: address, ImportState: true, ImportStateId: name, ImportStatePersist: true})
	}
	b.testPaths(absent, append(steps,
		resource.TestStep{
			Config: config(`description = "one two"`, `vif = {
				"900" = { addresses = ["198.51.100.1/25"], mtu = 1400, ip_adjust_mss = "clamp-mss-to-pmtu" }
				"901" = { disable = true }
				"902" = {}
			}`),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "vif.%", "3"),
				resource.TestCheckResourceAttr(address, "vif.900.mtu", "1400"),
				resource.TestCheckResourceAttr(address, "vif.900.disable", "false"),
				b.on(base, "vif 900 address 198.51.100.1/25", "vif 900 ip adjust-mss", "vif 901 disable", "vif 902"),
			),
		},
		resource.TestStep{
			Config: last,
			Check: b.on(base, "vif 900 address 198.51.100.1/25", "vif 900 description", "!vif 900 mtu", "!vif 900 ip",
				"!vif 901", "!vif 902"),
		},
		b.importStep(address, name),
		resource.TestStep{ // a person adds a VLAN
			PreConfig: func() { b.router.Set(append(base, "vif", "905", "description", "manual")...) },
			Config:    last, PlanOnly: true, ExpectNonEmptyPlan: true,
		},
		resource.TestStep{Config: last, Check: b.on(base, "vif 900", "!vif 905")},
		resource.TestStep{Config: config(`description = "one two"`), Check: b.on(base, "description", "!vif 900")},
	)...)
}

func (b bench) loopback() {
	b.t.Helper()
	base := []string{"interfaces", "loopback", "lo"}
	b.testPaths([][]string{append(base, "address"), append(base, "description"), append(base, "ip")},
		resource.TestStep{
			Config: b.config(interfaceConfig("loopback", "lo", `addresses = ["192.0.2.200/32", "2001:db8::200/128"]`, `ip_source_validation = "loose"`)),
			Check:  b.on(base, "address 192.0.2.200/32", "address 2001:db8::200/128", "ip source-validation"),
		},
		resource.TestStep{
			Config: b.config(interfaceConfig("loopback", "lo", `addresses = ["192.0.2.200/32"]`, `description = "loop"`)),
			Check:  b.on(base, "address 192.0.2.200/32", "!address 2001:db8::200/128", "!ip", "description loop"),
		},
		b.importStep("vyos_interface_loopback.test", "lo"),
	)
}

func TestLoopback(t *testing.T) {
	s, b := simulated(t)
	s.Set("interfaces", "loopback", "lo")
	b.loopback()
	if !s.Exists("interfaces", "loopback", "lo") {
		t.Error("the entry must stay on the router")
	}
}

func TestEthernet(t *testing.T) {
	s, b := simulated(t)
	base := []string{"interfaces", "ethernet", "eth1"}
	s.Set(append(base, "hw-id", "02:00:00:00:00:01")...)
	b.vlans("ethernet", "eth1", [][]string{append(base, "vif"), append(base, "description"), append(base, "mtu")}, "mtu = 1500")
	if !s.Exists(append(base, "hw-id", "02:00:00:00:00:01")...) {
		t.Error("hw-id must stay on the router")
	}
}

func TestEthernetWithOffload(t *testing.T) {
	s, b := simulated(t)
	base := []string{"interfaces", "ethernet", "eth1"}
	s.Set(append(base, "hw-id", "02:00:00:00:00:01")...)
	s.Set(append(base, "offload", "gro")...)
	b.vlans("ethernet", "eth1", [][]string{append(base, "vif"), append(base, "offload", "gro")}, "mtu = 1500")
	if !s.Exists(append(base, "hw-id")...) {
		t.Error("hw-id must stay on the router")
	}
}

func TestBonding(t *testing.T) {
	_, b := simulated(t)
	b.vlans("bonding", "bond0", [][]string{{"interfaces", "bonding", "bond0"}},
		`members = ["eth2", "eth3"]`, `mode = "802.3ad"`, `hash_policy = "layer3+4"`, `min_links = 1`)
}

func TestPrefixDelegation(t *testing.T) {
	_, b := simulated(t)
	base := []string{"interfaces", "ethernet", "eth1"}
	config := func(sla int) string {
		return b.config(interfaceConfig("ethernet", "eth1", `addresses = ["dhcp", "dhcpv6"]`, fmt.Sprintf(`dhcpv6_options_pd = {
			"0" = { length = 56, interface = { eth2 = { sla_id = %d }, eth3 = {} } }
		}`, sla)))
	}
	b.testPaths([][]string{append(base, "dhcpv6-options")},
		resource.TestStep{Config: config(1), Check: b.on(base, "address dhcpv6", "dhcpv6-options pd 0 interface eth2 sla-id 1", "dhcpv6-options pd 0 interface eth3")},
		resource.TestStep{Config: config(2), Check: b.on(base, "dhcpv6-options pd 0 interface eth2 sla-id 2")},
	)
}

func TestEthernetErrors(t *testing.T) {
	s, b := simulated(t)
	s.Set("interfaces", "ethernet", "eth1", "description", "not mine")
	b.testPaths(nil,
		resource.TestStep{Config: b.config(interfaceConfig("ethernet", "eth1", `vif = { "5000" = {} }`)), ExpectError: matches("VLAN ID must be between 0 and 4094")},
		resource.TestStep{Config: b.config(interfaceConfig("ethernet", "eth1", `vif = {}`)), ExpectError: matches("at least 1")},
		resource.TestStep{Config: b.config(interfaceConfig("ethernet", "eth1", `vif = { "10" = { mac = "02" } }`)), ExpectError: matches("the VyOS format mac-address")},
		resource.TestStep{Config: b.config(interfaceConfig("ethernet", "eth1")), ExpectError: matches("import it with this ID: eth1")},
	)
	if s.Count("/configure") != 0 {
		t.Error("the provider changed the router")
	}
}

// A failed create operation must not put a preset entry in the state. If it does, the next apply
// operation starts with a destroy operation.
func TestEthernetRejectedCreate(t *testing.T) {
	s, b := simulated(t)
	s.Set("interfaces", "ethernet", "eth1")
	config := b.config(interfaceConfig("ethernet", "eth1", "mtu = 9000"))
	b.testPaths([][]string{{"interfaces", "ethernet", "eth1", "mtu"}},
		resource.TestStep{
			PreConfig: func() { s.FailNextCommit("the driver does not support this MTU", 0) },
			Config:    config, ExpectError: matches("the driver does not support this MTU"),
		},
		resource.TestStep{Config: config, Check: func(*terraform.State) error {
			if n := s.Count("/configure"); n != 2 {
				return fmt.Errorf("%d configure requests", n)
			}
			return nil
		}},
	)
}
