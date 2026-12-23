package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"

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
var hooks = map[string]hook{}
