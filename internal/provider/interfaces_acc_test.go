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
