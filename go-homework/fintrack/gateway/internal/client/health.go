package client

import (
	"context"
	"errors"

	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func (c *Client) Ready(ctx context.Context) error {
	healthClient := healthpb.NewHealthClient(c.conn)

	response, err := healthClient.Check(
		ctx,
		&healthpb.HealthCheckRequest{
			Service: "ledger.v1.LedgerService",
		},
	)

	if err != nil {
		return err
	}

	if response.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return errors.New("ledger is not ready")
	}

	return nil
}
