package provider

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/freezippo/terraform-provider-vyos/internal/vyostest"
)

const dummyType = "vyos_interface_dummy"

// The tests use OpenTofu, also without make. They do not read the configuration file of the user.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "vyos-provider-test")
	if err != nil {
		panic(err)
	}
	file := filepath.Join(dir, "empty.tfrc")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		panic(err)
	}
	tofu, err := exec.LookPath("tofu")
	if err != nil {
		panic("the tests need the tofu command")
	}
	for name, value := range map[string]string{
		"TF_CLI_CONFIG_FILE":        file,
		"TF_ACC_TERRAFORM_PATH":     tofu,
		"TF_ACC_PROVIDER_HOST":      "registry.opentofu.org",
		"TF_ACC_PROVIDER_NAMESPACE": "freezippo",
	} {
		_ = os.Setenv(name, value)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// router is the simulated server or the test router.
type router interface {
	Set(path ...string)
	Exists(path ...string) bool
}

type bench struct {
	adapt  func(string) string // changes an example for the test router
	t      *testing.T
	router router
	block  string // provider arguments
	run    func(resource.TestCase)
}

// simulated makes a simulated router for one test. Each test has its own router, thus the tests can run at the same time.
func simulated(t *testing.T) (*vyostest.Server, bench) {
	t.Helper()
	t.Parallel()
	s := vyostest.New(t)
	return s, bench{
		t: t, router: s,
		block: fmt.Sprintf("url = %q\napi_key = %q\ninsecure = true", s.URL(), s.Key()),
		run:   func(c resource.TestCase) { t.Helper(); resource.UnitTest(t, c) },
	}
}

// test does the steps. At the end, no dummy interface with these names can stay on the router.
func (b bench) test(names []string, steps ...resource.TestStep) {
	b.t.Helper()
	var absent [][]string
	for _, name := range names {
		absent = append(absent, []string{"interfaces", "dummy", name})
	}
	b.testPaths(absent, steps...)
}

// testPaths does the steps. At the end, these paths must not be on the router.
func (b bench) testPaths(absent [][]string, steps ...resource.TestStep) {
	b.t.Helper()
	b.run(resource.TestCase{
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"vyos": providerserver.NewProtocol6WithError(&vyosProvider{settle: 10 * time.Second, poll: 50 * time.Millisecond}),
		},
		CheckDestroy: func(*terraform.State) error {
			for _, path := range absent {
				if b.router.Exists(path...) {
					return fmt.Errorf("%v stays on the router", path)
				}
			}
			return nil
		},
		Steps: steps,
	})
}

func (b bench) config(resources ...string) string {
	return "terraform {\n  required_providers {\n    vyos = { source = \"freezippo/vyos\" }\n  }\n}\n" +
		"provider \"vyos\" {\n" + b.block + "\n}\n" + strings.Join(resources, "\n")
}

func dummyConfig(name string, lines ...string) string {
	return fmt.Sprintf("resource %q %q {\n  name = %q\n  %s\n}\n", dummyType, name, name, strings.Join(lines, "\n  "))
}

func (b bench) exists(want bool, path ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if b.router.Exists(append([]string{"interfaces", "dummy"}, path...)...) != want {
			return fmt.Errorf("%v exists: %v", path, !want)
		}
		return nil
	}
}

// matches ignores the line breaks that OpenTofu adds to an error.
func matches(text string) *regexp.Regexp {
	words := strings.Fields(text)
	for i := range words {
		words[i] = regexp.QuoteMeta(words[i])
	}
	return regexp.MustCompile(strings.Join(words, `[\s│]+`))
}

// lifecycle has the steps for the simulated server and for the test router.
// After each step with a configuration, the test framework makes sure that the subsequent plan is empty.
func (b bench) lifecycle(name string) {
	b.t.Helper()
	address := dummyType + "." + name
	attr := func(key, value string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttr(address, key, value)
	}
	last := b.config(dummyConfig(name, `addresses = ["192.0.2.1/32"]`, `description = "one two"`, `disable = false`))
	b.test([]string{name},
		resource.TestStep{
			Config: b.config(dummyConfig(name,
				`addresses = ["192.0.2.1/32", "2001:db8::1/128"]`, `description = "one two"`, `mtu = 1400`,
				`ip_disable_forwarding = true`, `ipv6_address_no_default_link_local = true`)),
			Check: resource.ComposeAggregateTestCheckFunc(
				attr("addresses.#", "2"), attr("mtu", "1400"), attr("disable", "false"), attr("ip_disable_forwarding", "true"),
				resource.TestCheckNoResourceAttr(address, "vrf"),
				b.exists(true, name, "address", "2001:db8::1/128"), b.exists(true, name, "ip", "disable-forwarding"),
				b.exists(false, name, "disable"),
			),
		},
		resource.TestStep{
			Config: b.config(dummyConfig(name, `addresses = ["192.0.2.1/32"]`, `description = "one two"`, `disable = true`)),
			Check: resource.ComposeAggregateTestCheckFunc(
				attr("addresses.#", "1"), attr("disable", "true"), resource.TestCheckNoResourceAttr(address, "mtu"),
				b.exists(true, name, "disable"), b.exists(false, name, "mtu"), b.exists(false, name, "ip"), b.exists(false, name, "ipv6"),
				b.exists(false, name, "address", "2001:db8::1/128"),
			),
		},
		resource.TestStep{Config: last, Check: b.exists(false, name, "disable")},
		resource.TestStep{
			ResourceName: address, ImportState: true, ImportStateId: name,
			ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "name",
		},
		resource.TestStep{
			PreConfig: func() { b.router.Set("interfaces", "dummy", name, "description", "changed by a person") },
			Config:    last, PlanOnly: true, ExpectNonEmptyPlan: true,
		},
		resource.TestStep{Config: last, Check: b.exists(true, name, "description", "one two")},
		resource.TestStep{ // the interface stays without attributes
			Config: b.config(dummyConfig(name)),
			Check:  resource.ComposeAggregateTestCheckFunc(b.exists(true, name), b.exists(false, name, "description")),
		},
	)
}

func (b bench) threeInterfaces(first int) {
	b.t.Helper()
	var names, resources []string
	for i := range 3 {
		names = append(names, fmt.Sprintf("dum%d", first+i))
		resources = append(resources, dummyConfig(names[i], fmt.Sprintf(`addresses = ["192.0.2.%d/32"]`, 10+i)))
	}
	b.test(names, resource.TestStep{
		Config: b.config(resources...),
		Check:  resource.ComposeAggregateTestCheckFunc(b.exists(true, names[0]), b.exists(true, names[1]), b.exists(true, names[2])),
	})
}

// rename changes the key, thus OpenTofu must replace the interface.
func (b bench) rename(from, to string) {
	b.t.Helper()
	config := func(name string) string {
		return b.config(strings.Replace(dummyConfig(name, "mtu = 1400"), fmt.Sprintf("%q {", name), `"test" {`, 1))
	}
	b.test([]string{from, to},
		resource.TestStep{Config: config(from), Check: b.exists(true, from)},
		resource.TestStep{Config: config(to), Check: resource.ComposeAggregateTestCheckFunc(b.exists(false, from), b.exists(true, to, "mtu", "1400"))},
	)
}

func TestDummyRename(t *testing.T) {
	_, b := simulated(t)
	b.rename("dum0", "dum1")
}

func TestDummyLifecycle(t *testing.T) {
	s, b := simulated(t)
	b.lifecycle("dum0")
	if s.Overlapped() {
		t.Error("two write requests operated at the same time")
	}
}

func TestDummyThreeInterfaces(t *testing.T) {
	s, b := simulated(t)
	b.threeInterfaces(0)
	if s.Overlapped() {
		t.Error("two write requests operated at the same time")
	}
}

func TestDummyIncorrectValues(t *testing.T) {
	s, b := simulated(t)
	var steps []resource.TestStep
	for _, tt := range []struct{ config, message string }{
		{dummyConfig("dum0", "mtu = 5"), "MTU must be between 68 and 16000"},
		{dummyConfig("eth0"), "Dummy interface must be named dumN"},
		{dummyConfig("dum0", `description = ""`), "must not be empty"},
		{dummyConfig("dum0", `description = "a \"b\""`), "double quote"},
		{dummyConfig("dum0", `addresses = ["dhcp"]`), "the VyOS format ip-host"},
		{dummyConfig("dum0", `addresses = []`), "at least 1"},
	} {
		steps = append(steps, resource.TestStep{Config: b.config(tt.config), ExpectError: matches(tt.message)})
	}
	b.test([]string{"dum0"}, steps...)
	if n := len(s.Requests()); n != 0 {
		t.Errorf("the provider sent %d requests", n)
	}
}

func TestDummyExistingPath(t *testing.T) {
	s, b := simulated(t)
	s.Set("interfaces", "dummy", "dum0", "description", "not mine")
	b.test(nil,
		resource.TestStep{Config: b.config(dummyConfig("dum0")), ExpectError: matches("import it with this ID: dum0")},
	)
	if !s.Exists("interfaces", "dummy", "dum0", "description", "not mine") || s.Count("/configure") != 0 {
		t.Error("the provider changed an existing interface")
	}
}

func TestDummyImportOfAbsentName(t *testing.T) {
	_, b := simulated(t)
	b.test([]string{"dum0"}, resource.TestStep{
		Config: b.config(dummyConfig("dum0")), ResourceName: dummyType + ".dum0",
		ImportState: true, ImportStateId: "dum0", ExpectError: matches("non-existent remote object"),
	})
}

func TestDummyFailedSave(t *testing.T) {
	s, b := simulated(t)
	s.FailSaves(3, "disk full")
	b.test([]string{"dum0"}, resource.TestStep{Config: b.config(dummyConfig("dum0", "mtu = 1400")), Check: b.exists(true, "dum0")})
}

func TestDummyRejectedCommit(t *testing.T) {
	s, b := simulated(t)
	config := b.config(dummyConfig("dum0", "mtu = 1400", `vrf = "red"`))
	b.test([]string{"dum0"},
		resource.TestStep{ // nothing stays on the router, thus the subsequent step must create the interface
			PreConfig: func() { s.FailNextCommit("VRF red does not exist", 0) },
			Config:    config, ExpectError: matches("VRF red does not exist"),
		},
		resource.TestStep{ // a part stays on the router, thus the state must contain the interface
			PreConfig: func() { s.FailNextCommit("VRF red does not exist", 1) },
			Config:    config, ExpectError: matches("VRF red does not exist"),
		},
		resource.TestStep{Config: config, Check: b.exists(true, "dum0", "vrf", "red")},
		resource.TestStep{
			PreConfig: func() { s.FailNextCommit("the change is not possible", 0) },
			Config:    b.config(dummyConfig("dum0", "mtu = 1300", `vrf = "red"`)), ExpectError: matches("the change is not possible"),
		},
		resource.TestStep{Config: config, PlanOnly: true}, // the state contains the actual values
	)
}

// With confirm_minutes, the provider confirms each commit. If this is not possible, the state agrees with the restored configuration.
func TestConfirmMinutes(t *testing.T) {
	s, b := simulated(t)
	b.block += "\nconfirm_minutes = 1"
	b.test([]string{"dum0"},
		resource.TestStep{Config: b.config(dummyConfig("dum0", "mtu = 1400"))},
		resource.TestStep{
			PreConfig: func() {
				if s.Pending() {
					t.Error("the commit is not confirmed")
				}
				s.NoTimer()
			},
			Config: b.config(dummyConfig("dum0", "mtu = 1300")), // gives only a warning
			Check:  resource.TestCheckResourceAttr(dummyType+".dum0", "mtu", "1300"),
		},
	)
}
