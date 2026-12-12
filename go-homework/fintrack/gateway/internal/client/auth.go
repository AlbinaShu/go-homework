package client

import (
	"context"

	pb "go-homework/fintrack/gateway/auth/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type AuthResult struct {
	UserID int64  `json:"user_id"`
	Login  string `json:"login"`
	Token  string `json:"token"`
}

type AuthClient struct {
	conn *grpc.ClientConn
	rpc  pb.AuthServiceClient
}

func NewAuthClient(addr string) (*AuthClient, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		return nil, err
	}

	return &AuthClient{
		conn: conn,
		rpc:  pb.NewAuthServiceClient(conn),
	}, nil
}

func (c *AuthClient) Close() error {
	return c.conn.Close()
}

func (c *AuthClient) Register(
	ctx context.Context,
	login, password string,
) (AuthResult, error) {
	response, err := c.rpc.Register(ctx, &pb.RegisterRequest{
		Login:    login,
		Password: password,
	})

	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		UserID: response.GetUserId(),
		Login:  response.GetLogin(),
		Token:  response.GetToken(),
	}, nil
}

func (c *AuthClient) Login(
	ctx context.Context,
	login, password string,
) (AuthResult, error) {
	response, err := c.rpc.Login(ctx, &pb.LoginRequest{
		Login:    login,
		Password: password,
	})

	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		UserID: response.GetUserId(),
		Login:  response.GetLogin(),
		Token:  response.GetToken(),
	}, nil
}
