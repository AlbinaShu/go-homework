package grpcserver

import (
	"context"
	"errors"
	"log"

	pb "go-homework/fintrack/auth/auth/v1"
	"go-homework/fintrack/auth/internal/domain"
	"go-homework/fintrack/auth/internal/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedAuthServiceServer
	service *service.Service
}

func New(svc *service.Service) *Server {
	return &Server{service: svc}
}

func (s *Server) Register(
	ctx context.Context,
	req *pb.RegisterRequest,
) (*pb.AuthResponse, error) {
	if err := domain.ValidateCredentials(
		req.GetLogin(), req.GetPassword(),
	); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	result, err := s.service.Register(
		ctx, req.GetLogin(), req.GetPassword(),
	)

	if err != nil {
		return nil, mapError(err)
	}

	return toResponse(result), nil
}

func (s *Server) Login(
	ctx context.Context,
	req *pb.LoginRequest,
) (*pb.AuthResponse, error) {
	result, err := s.service.Login(
		ctx, req.GetLogin(), req.GetPassword(),
	)

	if err != nil {
		return nil, mapError(err)
	}

	return toResponse(result), nil
}

func toResponse(result service.AuthResult) *pb.AuthResponse {
	return &pb.AuthResponse{
		UserId: result.UserID,
		Login:  result.Login,
		Token:  result.Token,
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrUserExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request timeout")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	default:
		log.Printf("Auth error: %v", err)
		return status.Error(codes.Internal, "internal server error")
	}
}
