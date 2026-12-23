// Command terraform-provider-vyos is an OpenTofu provider for VyOS routers.
package main

import (
	"context"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"local/terraform-provider-vyos/internal/provider"
)

func main() {
	err := providerserver.Serve(context.Background(), provider.New, providerserver.ServeOpts{
		Address: "registry.opentofu.org/local/vyos",
	})
	if err != nil {
		log.Fatal(err)
	}
}
