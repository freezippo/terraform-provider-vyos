package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
)

func TestParseConfig(t *testing.T) {
	for text, want := range map[string]string{
		`{}`:                                   `{}`,
		`"r1"`:                                 `"r1"`,
		`{"a": 4200000001, "b": [2, "x"]}`:     `{"a": "4200000001", "b": ["x", "2"]}`,
		`{"a": {"b": {}}, "c": 1.5, "d": -10}`: `{"a": {"b": {}}, "c": "1.5", "d": "-10"}`,
	} {
		if got, err := parseConfig(text); err != nil || !engine.Equal(got, parse(t, want)) {
			t.Errorf("%s: got %v, %v", text, got, err)
		}
	}
	for text, message := range map[string]string{
		``:                         "not correct JSON",
		`{} {}`:                    "more than one",
		`{"a": {"b": true}}`:       "a b: true and false",
		`{"a": null}`:              "a: null",
		`{"a": []}`:                "a: the list is empty",
		`{"a": [["x"]]}`:           "only texts and numbers",
		`{"a": [{}]}`:              "only texts and numbers",
		`{"a": [1, "1"]}`:          "two times",
		`{"a": ""}`:                "must not be empty",
		`{"a": "hidden \"x\""}`:    "double quote",
		`{"": {}}`:                 "the name of a node",
		`{"a": 1e9}`:               "as a text",
		`{"plaintext-password": 0`: "not correct JSON",
	} {
		_, err := parseConfig(text)
		if err == nil || !strings.Contains(err.Error(), message) || strings.Contains(err.Error(), "hidden") {
			t.Errorf("%s: got %v", text, err)
		}
	}
}

func TestCheckPath(t *testing.T) {
	for text, ok := range map[string]bool{
		"service ntp": true, "service https api": false, "service https": false, "interfaces dummy": true,
		"interfaces dummy dum0 mtu": true, "interfaces dummy dum0 mtu 1400": false, "interfaces dummy mtu mtu": true,
		"system host-name": true, "system host-name r1": false, "newer node name": true, "service newer https": true,
	} {
		if err := checkPath(strings.Fields(text)); (err == nil) != ok {
			t.Errorf("%s: got %v", text, err)
		}
	}
}

func TestImportID(t *testing.T) {
	def := newConfigResource().(*configResource).def
	if got := importID(def, []string{"service", "ntp"}); got != "service ntp" {
		t.Error(got)
	}
	if got := importID(def, []string{"a", "b c"}); got != `["a","b c"]` {
		t.Error(got)
	}
}

func rawConfig(path, config string, other ...string) string {
	return fmt.Sprintf("resource \"vyos_config\" \"test\" {\n  path = [%s]\n  config = %s\n  %s\n}\n",
		`"`+strings.Join(strings.Fields(path), `", "`)+`"`, config, strings.Join(other, "\n  "))
}

// raw has the steps for the simulated server and for the test router.
func (b bench) raw(first, second string) {
	b.t.Helper()
	base := []string{"interfaces", "dummy", first}
	at := "interfaces dummy " + first
	const address = "vyos_config.test"
	last := b.config(rawConfig(at, `jsonencode({ mtu = 1400, address = ["192.0.2.71/32", "192.0.2.70/32"] })`))
	b.test([]string{first, second},
		resource.TestStep{
			Config: b.config(rawConfig(at, `jsonencode({ mtu = 1300, description = "one two", disable = {}, ip = { "disable-forwarding" = {} } })`)),
			Check:  b.on(base, "mtu 1300", "description", "disable", "ip disable-forwarding"),
		},
		resource.TestStep{
			Config: last,
			Check:  b.on(base, "mtu 1400", "!mtu 1300", "address 192.0.2.70/32", "address 192.0.2.71/32", "!description", "!disable", "!ip"),
		},
		resource.TestStep{ // the same content in a different format
			Config:   b.config(rawConfig(at, `"{\"address\": [\"192.0.2.70/32\", \"192.0.2.71/32\"],   \"mtu\": \"1400\"}"`)),
			PlanOnly: true,
		},
		resource.TestStep{
			ResourceName: address, ImportState: true, ImportStateId: at,
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				const want = `{"address":["192.0.2.70/32","192.0.2.71/32"],"mtu":"1400"}`
				if got := states[0].Attributes["config"]; got != want {
					return fmt.Errorf("got %s", got)
				}
				return nil
			},
		},
		resource.TestStep{
			PreConfig: func() { b.router.Set("interfaces", "dummy", first, "description", "manual") },
			Config:    last, PlanOnly: true, ExpectNonEmptyPlan: true,
		},
		resource.TestStep{Config: last, Check: b.on(base, "mtu 1400", "!description")},
		resource.TestStep{ // a different path with the same content
			Config: strings.Replace(last, `"`+first+`"`, `"`+second+`"`, 1),
			Check:  b.on([]string{"interfaces", "dummy"}, "!"+first, second+" mtu 1400"),
		},
	)
}

func TestConfig(t *testing.T) {
	s, b := simulated(t)
	b.raw("dum0", "dum1")
	if s.Overlapped() {
		t.Error("two write requests operated at the same time")
	}
}

func TestConfigSensitive(t *testing.T) {
	s, b := simulated(t)
	const base = "vpn ipsec authentication psk"
	config := func(name, secret string) string {
		return b.config(rawConfig(base+" "+name, `sensitive(jsonencode({ id = ["a", "b"], secret = "`+secret+`" }))`))
	}
	b.testPaths([][]string{strings.Fields(base + " one"), strings.Fields(base + " two")},
		resource.TestStep{
			PreConfig: func() { s.FailNextCommit("the secret hunter2 is not correct", 0) },
			Config:    config("one", "hunter2"), ExpectError: matches("the secret *** is not correct"),
		},
		resource.TestStep{Config: config("one", "hunter2")},
		resource.TestStep{Config: config("two", "hunter2"), Check: b.on(strings.Fields(base), "!one", "two secret hunter2")},
	)
}

func TestConfigUnknownValue(t *testing.T) {
	_, b := simulated(t)
	base := []string{"interfaces", "dummy", "dum0"}
	config := func(input string) string {
		return b.config(fmt.Sprintf("resource \"terraform_data\" \"text\" {\n  input = %q\n  triggers_replace = %q\n}\n", input, input) +
			rawConfig("interfaces dummy dum0", `jsonencode({ description = terraform_data.text.id })`))
	}
	b.test([]string{"dum0"},
		resource.TestStep{Config: config("one"), Check: b.on(base, "description")},
		resource.TestStep{Config: config("two"), Check: b.on(base, "description")},
	)
}

func TestConfigNodeTypes(t *testing.T) {
	_, b := simulated(t)
	for _, tt := range []struct{ path, first, second, check string }{
		{"system host-name", `jsonencode("r1")`, `jsonencode("r2")`, "r2"},
		{"service ntp server", `jsonencode({ a = {}, b = { pool = {} } })`, `jsonencode({ b = {}, server = {} })`, "server"},
		{"interfaces ethernet eth1 disable", `"{}"`, `"{}"`, ""},
	} {
		base := strings.Fields(tt.path)
		b.testPaths([][]string{base},
			resource.TestStep{Config: b.config(rawConfig(tt.path, tt.first)), Check: b.on(base[:1], strings.Join(base[1:], " "))},
			resource.TestStep{Config: b.config(rawConfig(tt.path, tt.second)), Check: b.on(base, strings.Fields(tt.check)...)},
		)
	}
}

func TestConfigErrors(t *testing.T) {
	s, b := simulated(t)
	s.Set("service", "ntp", "server", "a")
	b.testPaths(nil,
		resource.TestStep{Config: b.config(rawConfig("service https", `"{}"`)), ExpectError: matches("cannot manage this path")},
		resource.TestStep{Config: b.config(rawConfig("service", `"{}"`)), ExpectError: matches("at least 2")},
		resource.TestStep{Config: b.config(rawConfig("system host-name r1", `"{}"`)), ExpectError: matches("Write the value in config")},
		resource.TestStep{Config: b.config(rawConfig("system option", `jsonencode({ a = true })`)), ExpectError: matches("a: true and false are not possible")},
		resource.TestStep{Config: b.config(rawConfig("service ntp", `"{}"`)), ExpectError: matches("import it with this ID: service ntp")},
		resource.TestStep{
			Config: b.config(rawConfig("service ntp", `"{}"`)), ResourceName: "vyos_config.test",
			ImportState: true, ImportStateId: "service https", ExpectError: matches("cannot manage this path"),
		},
	)
	if s.Count("/configure") != 0 {
		t.Error("the provider changed the router")
	}
}
