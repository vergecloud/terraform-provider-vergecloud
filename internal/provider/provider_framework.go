package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// ProviderServer returns a protocol version 6 provider server.
func ProviderServer(ctx context.Context, version string) (tfprotov6.ProviderServer, error) {
	factory := providerserver.NewProtocol6WithError(New(version)())
	return factory()
}

// ProviderServerFactory returns a factory function for creating provider servers.
func ProviderServerFactory(version string) func() tfprotov6.ProviderServer {
	return func() tfprotov6.ProviderServer {
		server, err := ProviderServer(context.Background(), version)
		if err != nil {
			panic(fmt.Sprintf("failed to create provider server: %v", err))
		}
		return server
	}
}
