package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	pb "go-homework/fintrack/auth/auth/v1"
	"go-homework/fintrack/auth/internal/grpcserver"
	"go-homework/fintrack/auth/internal/repository/pg"
	"go-homework/fintrack/auth/internal/service"

	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)

	err = db.PingContext(ctx)
	cancel()

	if err != nil {
		log.Fatal(err)
	}

	svc, err := service.New(
		pg.NewUserRepository(db),
		os.Getenv("JWT_SECRET"),
	)

	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("AUTH_PORT")
	if port == "" {
		port = "50052"
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()

	pb.RegisterAuthServiceServer(
		server, grpcserver.New(svc),
	)

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(server, healthServer)

	healthServer.SetServingStatus(
		"auth.v1.AuthService",
		healthpb.HealthCheckResponse_SERVING,
	)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("Auth gRPC started on port %s", port)
		serverErrors <- server.Serve(listener)
	}()

	select {
	case <-stop:
	case err := <-serverErrors:
		if err != nil {
			log.Printf("Auth server error: %v", err)
		}
	}

	healthServer.Shutdown()

	done := make(chan struct{})

	go func() {
		server.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		server.Stop()
		<-done
	}

	log.Println("Auth service stopped")
}
