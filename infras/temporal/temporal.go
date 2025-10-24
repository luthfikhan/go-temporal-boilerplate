package temporal

import (
	"context"
	"log"
	"scheduler-service/configs"

	"go.temporal.io/sdk/client"
)

func NewClient(ctx context.Context, conf *configs.Config) client.Client {
	temporalClient, err := client.DialContext(ctx, client.Options{
		HostPort: conf.Infrastructures.Temporal.Connection,
	})

	if err != nil {
		log.Fatalf("Failed to create Temporal client: %v", err)
	}

	return temporalClient
}
