package provider

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
	"github.com/freezippo/terraform-provider-vyos/internal/engine"
)

// The acceptance tests use only the interfaces from dum900 to dum999.

// testRouter reads and changes the test router directly.
type testRouter struct {
	t      *testing.T
	client *client.Client
}

func (r testRouter) Set(path ...string) {
	if err := r.client.Configure(context.Background(), []client.Command{{Op: "set", Path: path}}); err != nil {
		r.t.Fatal(err)
	}
}

func (r testRouter) Exists(path ...string) bool {
	// The exists request of the router does not find a value that contains a space. Thus read the configuration.
	data, err := r.client.ShowConfig(context.Background(), []string{})
	if err != nil {
		r.t.Fatal(err)
	}
	tree, err := engine.FromJSON(data)
	if err != nil {
		r.t.Fatal(err)
	}
	if tree.Get(path...) != nil {
		return true
	}
	last := len(path) - 1
	leaf := tree.Get(path[:last]...)
	return leaf != nil && slices.Contains(leaf.Values, path[last])
}

func acceptance(t *testing.T) bench {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("set TF_ACC=1 to use the test router")
	}
	c, err := client.New(client.Config{
		URL: os.Getenv("VYOS_URL"), APIKey: os.Getenv("VYOS_API_KEY"),
		CACertFile: os.Getenv("VYOS_CA_CERT_FILE"), Insecure: os.Getenv("VYOS_INSECURE") == "true",
	})
	if err != nil {
		t.Fatal(err)
	}
	return bench{t: t, router: testRouter{t, c}, run: func(tc resource.TestCase) { t.Helper(); resource.Test(t, tc) }}
}

func TestAccDummyLifecycle(t *testing.T) { acceptance(t).lifecycle("dum900") }

func TestAccDummyThreeInterfaces(t *testing.T) { acceptance(t).threeInterfaces(910) }

func TestAccDummyRename(t *testing.T) { acceptance(t).rename("dum940", "dum941") }

func TestAccDummyRejectedCommit(t *testing.T) {
	b := acceptance(t)
	b.test([]string{"dum920"},
		resource.TestStep{
			Config:      b.config(dummyConfig("dum920", "mtu = 1400", `vrf = "absent"`)),
			ExpectError: matches("VyOS rejected the request"),
		},
		// If the router kept the interface and the state did not contain it, this step fails.
		resource.TestStep{Config: b.config(dummyConfig("dum920", "mtu = 1400")), Check: b.exists(true, "dum920", "mtu", "1400")},
	)
}

func TestAccDummyAllAttributes(t *testing.T) {
	b := acceptance(t)
	b.test([]string{"dum930"}, resource.TestStep{
		Config: b.config(dummyConfig("dum930",
			`mac = "02:00:00:00:09:30"`, `ip_source_validation = "strict"`, `ipv6_disable_forwarding = true`,
			`ipv6_address_eui64 = ["2001:db8:930::/64"]`)),
		Check: resource.ComposeAggregateTestCheckFunc(
			b.exists(true, "dum930", "mac"), b.exists(true, "dum930", "ip", "source-validation"),
			b.exists(true, "dum930", "ipv6", "address", "eui64", "2001:db8:930::/64"),
		),
	})
}
