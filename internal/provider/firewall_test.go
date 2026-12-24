package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// firewall has the steps for the simulated server and for the test router. The management network keeps its access.
func (b bench) firewall(management string) {
	b.t.Helper()
	root := []string{"firewall"}
	groups := block("firewall_network_group", "test", `name = "tf-test"`, `networks = ["198.51.100.0/24"]`) +
		block("firewall_ipv6_address_group", "test", `name = "tf-test6"`, `addresses = ["2001:db8::1", "2001:db8::10-2001:db8::20"]`, `description = "one two"`) +
		block("firewall_ipv6_network_group", "test", `name = "tf-net6"`, `networks = ["2001:db8:1::/48"]`)
	input := func(rules string) string {
		return block("firewall_ipv4_input", "test", `default_action = "drop"`, "default_log = true", `rules = {
			10 = { action = "accept", states = ["established", "related"] }
			20 = { action = "accept", protocol = "tcp", destination_port = "443", source_address = "`+management+`" }
			`+rules+`
		}`)
	}
	rules4 := func(lines ...string) string {
		return block("firewall_ipv4_ruleset", "test", append([]string{`name = "tf-test"`}, lines...)...)
	}
	rules6 := func(lines ...string) string {
		return block("firewall_ipv6_ruleset", "test", append([]string{`name = "tf-test"`}, lines...)...)
	}
	b.testPaths([][]string{{"firewall", "ipv4", "name", "tf-test"}, {"firewall", "ipv6", "name", "tf-test"}, {"firewall", "ipv4", "input", "filter"},
		{"firewall", "ipv4", "forward", "filter"}, {"firewall", "ipv6", "forward", "filter"}, {"firewall", "global-options"},
		{"firewall", "group", "network-group", "tf-test"}, {"firewall", "group", "ipv6-address-group", "tf-test6"}, {"firewall", "group", "ipv6-network-group", "tf-net6"}},
		resource.TestStep{
			Config: b.config(groups, input(`30 = { action = "accept", protocol = "icmp", icmp_type_name = "echo-request", limit_rate = "10/second" }`),
				rules4(`default_action = "drop"`, `description = "one two"`, `rules = {
					10 = { action = "accept", source_group_network_group = vyos_firewall_network_group.test.name, protocol = "tcp", destination_port = "80,8000-8010", tcp_flags_syn = true, tcp_flags_not_ack = true }
					20 = { action = "reject", source_address = "!192.0.2.0/24", log = true, log_options_level = "info" }
					30 = { action = "accept", protocol = "gre", gre_flags_checksum = { unset = true }, gre_flags_key = {}, gre_key = "7" }
					40 = { action = "return", time_weekdays = "Mon,Tue", disable = true, source_geoip_country_codes = ["de", "ua"] }
				}`),
				rules6(`default_action = "return"`, `rules = {
					10 = { action = "accept", source_group_address_group = vyos_firewall_ipv6_address_group.test.name, protocol = "ipv6-icmp", icmpv6_type_name = "echo-request" }
					20 = { action = "drop", destination_group_network_group = vyos_firewall_ipv6_network_group.test.name, hop_limit_lt = 5 }
				}`),
				block("firewall_ipv4_forward", "test", `default_action = "accept"`, `rules = { 10 = { action = "jump", jump_target = vyos_firewall_ipv4_ruleset.test.name, inbound_interface_name = "eth3" } }`),
				block("firewall_ipv6_forward", "test", `rules = { 10 = { action = "jump", jump_target = vyos_firewall_ipv6_ruleset.test.name, inbound_interface_name = "eth3" } }`),
				block("firewall_global_options", "test", `state_policy_established_action = "accept"`, `state_policy_invalid_action = "drop"`, `log_martians = "disable"`, "timeout_icmp = 20")),
			Check: b.on(root, "ipv4 input filter default-action drop", "ipv4 input filter rule 20 destination port 443", "ipv4 name tf-test rule 10 tcp flags not ack",
				"ipv4 name tf-test rule 30 gre flags key", "ipv6 name tf-test rule 20 hop-limit lt 5", "ipv4 forward filter rule 10 jump-target tf-test",
				"global-options state-policy invalid action drop", "group ipv6-address-group tf-test6 address 2001:db8::1"),
		},
		b.importStep("vyos_firewall_ipv4_ruleset.test", "tf-test"), b.importStep("vyos_firewall_ipv6_ruleset.test", "tf-test"),
		b.importBy("vyos_firewall_ipv4_input.test", "firewall ipv4 input filter", "default_action"),
		b.importBy("vyos_firewall_global_options.test", "firewall global-options", "timeout_icmp"),
		b.importStep("vyos_firewall_ipv6_address_group.test", "tf-test6"),
		resource.TestStep{
			PreConfig: func() { // a person adds a rule. The provider must find and remove it.
				b.router.Set("firewall", "ipv4", "name", "tf-test", "rule", "99", "action", "accept")
			},
			Config: b.config(groups, input(""), rules4(`default_action = "reject"`, `rules = { 20 = { action = "accept", states = ["new"] } }`),
				block("firewall_global_options", "test", `state_policy_established_action = "accept"`)),
			Check: b.on(root, "ipv4 name tf-test rule 20 state new", "!ipv4 name tf-test rule 20 log", "!ipv4 name tf-test rule 10", "!ipv4 name tf-test rule 99",
				"!ipv4 forward filter", "!ipv6 name tf-test", "!ipv4 input filter rule 30", "!global-options timeout", "!global-options state-policy invalid"),
		},
	)
}

// zones has the steps for the simulated server and for the test router.
func (b bench) zones(first, second string) {
	b.t.Helper()
	root := []string{"firewall", "zone"}
	shared := dummyConfig(first) + dummyConfig(second) +
		block("firewall_ipv4_ruleset", "test", `name = "tf-zone"`, `default_action = "drop"`, `rules = { 10 = { action = "accept", states = ["established", "related"] } }`) +
		block("firewall_ipv6_ruleset", "test", `name = "tf-zone6"`, `default_action = "drop"`)
	const rulesets = "{ ipv4_ruleset = vyos_firewall_ipv4_ruleset.test.name, ipv6_ruleset = vyos_firewall_ipv6_ruleset.test.name }"
	zone := func(name, iface string, lines ...string) string {
		return `"` + name + `" = {` + strings.Join(append([]string{"interfaces = [vyos_interface_dummy." + iface + ".name]"}, lines...), "\n") + "}\n"
	}
	zones := func(items ...string) string {
		return block("firewall_zones", "test", "zones = {\n"+strings.Join(items, "")+"}")
	}
	b.testPaths([][]string{append(root[:2:2], "tf-lan"), append(root[:2:2], "tf-wan"), {"firewall", "ipv4", "name", "tf-zone"},
		{"interfaces", "dummy", first}, {"interfaces", "dummy", second}},
		resource.TestStep{ // the two zones refer to each other
			Config: b.config(shared, zones(zone("tf-wan", second, `default_action = "drop"`, `from = { "tf-lan" = `+rulesets+` }`),
				zone("tf-lan", first, `default_action = "reject"`, "default_log = true", `intra_zone_action = "accept"`, `from = { "tf-wan" = `+rulesets+` }`))),
			Check: b.on(root, "tf-lan from tf-wan firewall name tf-zone", "tf-lan from tf-wan firewall ipv6-name tf-zone6", "tf-wan from tf-lan firewall name tf-zone",
				"tf-lan member interface "+first, "tf-lan intra-zone-filtering action accept"),
		},
		b.importBy("vyos_firewall_zones.test", "firewall", "zones.%"),
		resource.TestStep{
			Config: b.config(shared, zones(zone("tf-lan", first, `default_action = "drop"`, `description = "one two"`))),
			Check:  b.on(root, "tf-lan default-action drop", "!tf-wan", "!tf-lan from tf-wan", "!tf-lan default-log", "!tf-lan intra-zone-filtering action"),
		},
	)
}

func TestFirewall(t *testing.T) {
	_, b := simulated(t)
	b.firewall("10.99.77.0/24")
}

func TestZones(t *testing.T) {
	_, b := simulated(t)
	b.zones("dum0", "dum1")
}

func TestRuleThatAcceptsAll(t *testing.T) {
	def := definition(t, "vyos_firewall_ipv4_forward")
	schema := emptyState(t, def).Schema
	object := schema.Type().TerraformType(ctx).(tftypes.Object)
	ruleType := object.AttributeTypes["rules"].(tftypes.Map).ElementType.(tftypes.Object)
	for name, tt := range map[string]struct {
		values map[string]tftypes.Value
		want   int
	}{
		"no condition":      {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "accept"), "log": tftypes.NewValue(tftypes.Bool, true)}, 1},
		"changes a packet":  {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "accept"), "set_mark": tftypes.NewValue(tftypes.String, "10")}, 1},
		"only a mask":       {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "accept"), "source_address_mask": tftypes.NewValue(tftypes.String, "0.0.0.255")}, 1},
		"all protocols":     {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "accept"), "protocol": tftypes.NewValue(tftypes.String, "all")}, 1},
		"only a burst":      {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "accept"), "limit_burst": tftypes.NewValue(tftypes.Number, 5)}, 1},
		"false flag":        {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "accept"), "tcp_flags_syn": tftypes.NewValue(tftypes.Bool, false)}, 1},
		"condition":         {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "accept"), "protocol": tftypes.NewValue(tftypes.String, "tcp")}, 0},
		"unknown condition": {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "accept"), "protocol": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}, 0},
		"drop":              {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, "drop")}, 0},
		"unknown action":    {map[string]tftypes.Value{"action": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}, 0},
	} {
		rule, all := map[string]tftypes.Value{}, map[string]tftypes.Value{}
		for attribute, kind := range ruleType.AttributeTypes {
			rule[attribute] = tftypes.NewValue(kind, nil)
		}
		for attribute, v := range tt.values {
			rule[attribute] = v
		}
		for attribute, kind := range object.AttributeTypes {
			all[attribute] = tftypes.NewValue(kind, nil)
		}
		if d := acceptsAll(context.Background(), tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(object, all)}); len(d) != 0 {
			t.Errorf("no rules: got %v", d)
		}
		all["rules"] = tftypes.NewValue(object.AttributeTypes["rules"], map[string]tftypes.Value{"10": tftypes.NewValue(ruleType, rule)})
		if d := acceptsAll(context.Background(), tfsdk.Config{Schema: schema, Raw: tftypes.NewValue(object, all)}); d.WarningsCount() != tt.want || d.HasError() {
			t.Errorf("%s: got %v", name, d)
		}
	}
}
