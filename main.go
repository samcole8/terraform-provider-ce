package main

import (
	"context"
	"log"

	"terraform-provider-ice/internal/provider"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// set via ldflags at build time.
var version string = "dev"

func main() {
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/samcole8/ice",
	})
	if err != nil {
		log.Fatal(err.Error())
	}
}
