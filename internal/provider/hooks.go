package provider

import (
	"context"
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"local/terraform-provider-vyos/internal/engine"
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
	"vyos_firewall_ipv4_ruleset": {validate: acceptsAll},
	"vyos_firewall_ipv4_forward": {validate: acceptsAll},
	"vyos_firewall_ipv4_input":   {validate: acceptsAll},
	"vyos_firewall_ipv4_output":  {validate: acceptsAll},
	"vyos_firewall_ipv6_ruleset": {validate: acceptsAll},
	"vyos_firewall_ipv6_forward": {validate: acceptsAll},
	"vyos_firewall_ipv6_input":   {validate: acceptsAll},
	"vyos_firewall_ipv6_output":  {validate: acceptsAll},
}

// noCondition contains the attributes of a firewall rule that do not select packets.
var noCondition = []string{"action", "description", "log", "log_options_group", "log_options_level",
	"log_options_queue_threshold", "log_options_snapshot_length"}

// acceptsAll gives a warning for a firewall rule that accepts all packets. OpenTofu ignores an unknown
// attribute name in a map entry. Thus a rule with an incorrect name can lose its only condition.
func acceptsAll(_ context.Context, config tfsdk.Config) diag.Diagnostics {
	var diags diag.Diagnostics
	var values, rules map[string]tftypes.Value
	if err := config.Raw.As(&values); err != nil || !values["rules"].IsKnown() || values["rules"].As(&rules) != nil {
		return diags // the framework examines the types
	}
	for number, value := range rules {
		var rule map[string]tftypes.Value
		var action string
		if !value.IsKnown() || value.As(&rule) != nil || !rule["action"].IsKnown() || rule["action"].As(&action) != nil || action != "accept" {
			continue
		}
		conditional := false
		for name, v := range rule {
			var flag bool
			isFalse := v.IsKnown() && v.As(&flag) == nil && !flag // also for null
			conditional = conditional || !slices.Contains(noCondition, name) && !v.IsNull() && !(v.Type().Is(tftypes.Bool) && isFalse)
		}
		if !conditional {
			diags.AddAttributeWarning(path.Root("rules").AtMapKey(number), "The rule accepts all packets",
				fmt.Sprintf("Rule %s has the action accept, but no condition. If this is not correct, examine the attribute names: "+
					"OpenTofu ignores an unknown name in a rule and gives no error.", number))
		}
	}
	return diags
}
