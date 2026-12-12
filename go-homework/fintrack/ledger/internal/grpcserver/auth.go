package grpcserver

import (
	"context"
	"strconv"

	"go-homework/fintrack/ledger/internal/domain"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func UserInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	if info.FullMethod == "/grpc.health.v1.Health/Check" {
		return handler(ctx, req)
	}

	md, ok := metadata.FromIncomingContext(ctx)

	if !ok {
		return nil, status.Error(codes.Unauthenticated, "user ID required")
	}

	values := md.Get("user-id")

	if len(values) != 1 {
		return nil, status.Error(codes.Unauthenticated, "user ID required")
	}

	id, err := strconv.ParseInt(values[0], 10, 64)

	if err != nil || id <= 0 {
		return nil, status.Error(codes.Unauthenticated, "invalid user ID")
	}

	return handler(domain.WithUserID(ctx, id), req)
}
