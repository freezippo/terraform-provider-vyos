// Command terraform-provider-vyos is an OpenTofu provider for VyOS routers.
package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/freezippo/terraform-provider-vyos/internal/provider"
)

func main() {
	err := providerserver.Serve(context.Background(), provider.New, providerserver.ServeOpts{
		Address: "registry.opentofu.org/freezippo/vyos",
	})
	if err != nil {
		log.Fatal(err)
	}
}
