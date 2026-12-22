package main

import (
	"context"
	"flag"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/nextdigi-ai/terraform-provider-nextdigi/internal/provider"
	"log"
)

func main() {
	debug := flag.Bool("debug", false, "Enable debugging protocol")
	flag.Parse()
	if err := providerserver.Serve(context.Background(), provider.New, providerserver.ServeOpts{Address: "registry.terraform.io/nextdigi-ai/nextdigi", Debug: *debug}); err != nil {
		log.Fatal(err)
	}
}
