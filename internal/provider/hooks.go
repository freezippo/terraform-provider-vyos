package provider

import (
	"context"
	"fmt"
	"math/big"
	"net/netip"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
)

// hook is the manual code for one resource type. Each function is optional.
type hook struct {
	// validate examines rules between attributes. A value can be unknown.
	validate func(ctx context.Context, config tfsdk.Config) diag.Diagnostics
	// beforeWrite can change the configuration before a create or update operation.
	beforeWrite func(want *engine.Tree) error
}

// hooks contains the manual code. The key is the resource name, for example "vyos_bgp".
var hooks = map[string]hook{
	"vyos_config_sync":                  {validate: syncsAll},
	"vyos_firewall_ipv4_ruleset":        {validate: acceptsAll},
	"vyos_firewall_ipv4_forward":        {validate: acceptsAll},
	"vyos_firewall_ipv4_input":          {validate: acceptsAll},
	"vyos_firewall_ipv4_output":         {validate: acceptsAll},
	"vyos_firewall_ipv6_ruleset":        {validate: acceptsAll},
	"vyos_firewall_ipv6_forward":        {validate: acceptsAll},
	"vyos_firewall_ipv6_input":          {validate: acceptsAll},
	"vyos_firewall_ipv6_output":         {validate: acceptsAll},
	"vyos_firewall_ipv4_prerouting_raw": {validate: acceptsAll},
	"vyos_firewall_ipv4_output_raw":     {validate: acceptsAll},
	"vyos_firewall_ipv6_prerouting_raw": {validate: acceptsAll},
	"vyos_firewall_ipv6_output_raw":     {validate: acceptsAll},
	"vyos_firewall_bridge_forward":      {validate: acceptsAll},
	"vyos_firewall_bridge_input":        {validate: acceptsAll},
	"vyos_firewall_bridge_output":       {validate: acceptsAll},
	"vyos_firewall_bridge_prerouting":   {validate: acceptsAll},
	"vyos_firewall_bridge_ruleset":      {validate: acceptsAll},
	"vyos_policy_route":                 {validate: routesAll},
	"vyos_policy_route6":                {validate: routesAll},
	"vyos_segment_routing":              {validate: locatorLength},
	"vyos_system_conntrack":             {validate: ignoresAll},
}

// noCondition contains the attributes of a firewall rule that do not select packets.
var noCondition = []string{"action", "description", "log", "log_options_group", "log_options_level",
	"log_options_queue_threshold", "log_options_snapshot_length", "source_address_mask", "destination_address_mask",
	"source_geoip_inverse_match", "destination_geoip_inverse_match", "jump_target", "offload_target", "queue", "queue_options", "synproxy_tcp", "limit_burst"}

// noConditionPrefix contains the start of the names of attributes that change a packet or a group.
var noConditionPrefix = []string{"set_", "add_address_to_group_"}

func selectsPackets(attribute string) bool {
	return !slices.Contains(noCondition, attribute) &&
		!slices.ContainsFunc(noConditionPrefix, func(prefix string) bool { return strings.HasPrefix(attribute, prefix) })
}

// acceptsAll gives a warning for a firewall rule that accepts all packets, or stops the tracking of all connections. OpenTofu ignores an unknown
// attribute name in a map entry. Thus a rule with an incorrect name can lose its only condition.
func acceptsAll(_ context.Context, config tfsdk.Config) diag.Diagnostics {
	return withoutCondition(config, "rules", "The rule is applicable to all packets", func(rule map[string]tftypes.Value) bool {
		return isText(rule["action"], "accept") || isText(rule["action"], "notrack")
	})
}

// routesAll gives the same warning for a rule of a policy route.
func routesAll(_ context.Context, config tfsdk.Config) diag.Diagnostics {
	return withoutCondition(config, "rules", "The rule is applicable to all packets", func(map[string]tftypes.Value) bool { return true })
}

// ignoresAll gives the same warning for a rule that stops the connection tracking.
func ignoresAll(_ context.Context, config tfsdk.Config) diag.Diagnostics {
	all := func(map[string]tftypes.Value) bool { return true }
	diags := withoutCondition(config, "ignore_ipv4_rules", "The rule stops the tracking of all IPv4 connections", all)
	return append(diags, withoutCondition(config, "ignore_ipv6_rules", "The rule stops the tracking of all IPv6 connections", all)...)
}

// locatorLength examines the lengths of the SRv6 locators. VyOS accepts an incorrect length, but FRR ignores the prefix and then
// cannot read its own configuration. After this, VyOS rejects each commit that changes the routing.
func locatorLength(_ context.Context, config tfsdk.Config) diag.Diagnostics {
	var diags diag.Diagnostics
	var values, locators map[string]tftypes.Value
	if err := config.Raw.As(&values); err != nil || !values["srv6_locators"].IsKnown() || values["srv6_locators"].As(&locators) != nil {
		return diags // the framework examines the types
	}
	for name, value := range locators {
		var locator map[string]tftypes.Value
		var text string
		if value.IsNull() || !value.IsKnown() || value.As(&locator) != nil || !locator["prefix"].IsKnown() || locator["prefix"].As(&text) != nil {
			continue
		}
		prefix, err := netip.ParsePrefix(text)
		block, known := number(locator["block_len"], 40)
		node, known2 := number(locator["node_len"], 24)
		function, known3 := number(locator["func_bits"], 16)
		if err != nil || !known || !known2 {
			continue
		}
		at := path.Root("srv6_locators").AtMapKey(name)
		if int64(prefix.Bits()) != block+node {
			diags.AddAttributeError(at.AtName("prefix"), "Incorrect prefix length",
				fmt.Sprintf("The prefix length must be the sum of block_len (%d) and node_len (%d): /%d.", block, node, block+node))
		}
		if known3 && block+node+function > 128 {
			diags.AddAttributeError(at.AtName("func_bits"), "Incorrect function length",
				fmt.Sprintf("The sum of block_len (%d), node_len (%d) and func_bits (%d) must not be more than 128.", block, node, function))
		}
		for format, want := range map[string][2]int64{"usid-f3216": {32, 16}, "uncompressed-f4024": {40, 24}} {
			if isText(locator["format"], format) && want != [2]int64{block, node} {
				diags.AddAttributeError(at.AtName("format"), "Incorrect locator format",
					fmt.Sprintf("The format %s needs block_len = %d and node_len = %d.", format, want[0], want[1]))
			}
		}
	}
	return diags
}

// syncsAll gives an error for a section that also contains the API keys, the users or the host name. VyOS replaces them on the secondary router.
func syncsAll(_ context.Context, config tfsdk.Config) diag.Diagnostics {
	var diags diag.Diagnostics
	var values map[string]tftypes.Value
	if err := config.Raw.As(&values); err != nil {
		return diags // the framework examines the types
	}
	for _, name := range []string{"section_service", "section_system"} {
		var parts map[string]tftypes.Value
		if section := values[name]; section.IsNull() || !section.IsKnown() || section.As(&parts) != nil {
			continue
		}
		selected := false
		for _, part := range parts {
			var flag bool
			selected = selected || !part.IsKnown() || part.As(&flag) == nil && flag
		}
		if !selected {
			diags.AddAttributeError(path.Root(name), "The section has no selected part",
				"VyOS then synchronizes the full section, with the API keys, the SSH settings, the host name and the users. "+
					"This can stop the access to the secondary router. Set one or more parts to true.")
		}
	}
	return diags
}

// number gives the value, or the default value of VyOS for null. It gives false for an unknown value.
func number(v tftypes.Value, byDefault int64) (int64, bool) {
	if v.IsNull() {
		return byDefault, true
	}
	var n big.Float
	if !v.IsKnown() || v.As(&n) != nil {
		return 0, false
	}
	i, _ := n.Int64()
	return i, true
}

func isText(v tftypes.Value, want string) bool {
	var text string
	return !v.IsNull() && v.IsKnown() && v.Type().Is(tftypes.String) && v.As(&text) == nil && text == want
}

// withoutCondition gives a warning for each applicable rule that does not select packets.
func withoutCondition(config tfsdk.Config, attribute, summary string, applicable func(map[string]tftypes.Value) bool) diag.Diagnostics {
	var diags diag.Diagnostics
	var values, rules map[string]tftypes.Value
	if err := config.Raw.As(&values); err != nil || !values[attribute].IsKnown() || values[attribute].As(&rules) != nil {
		return diags // the framework examines the types
	}
	for number, value := range rules {
		var rule map[string]tftypes.Value
		if value.IsNull() || !value.IsKnown() || value.As(&rule) != nil || !applicable(rule) {
			continue
		}
		conditional := false
		for name, v := range rule {
			var flag bool
			isFalse := v.IsKnown() && v.As(&flag) == nil && !flag // also for null
			conditional = conditional || selectsPackets(name) && !v.IsNull() && (!v.Type().Is(tftypes.Bool) || !isFalse) &&
				(name != "protocol" || !isText(v, "all"))
		}
		if !conditional {
			diags.AddAttributeWarning(path.Root(attribute).AtMapKey(number), summary,
				fmt.Sprintf("Rule %s has no condition. If this is not correct, examine the attribute names: "+
					"OpenTofu ignores an unknown name in a rule and gives no error.", number))
		}
	}
	return diags
}
