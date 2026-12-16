package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-homework/fintrack/ledger"
	"go-homework/fintrack/ledger/internal/cache"
	"go-homework/fintrack/ledger/internal/grpcserver"
	pb "go-homework/fintrack/ledger/ledger/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	svc, closeFn, err := ledger.NewService(ctx)
	cancel()

	if err != nil {
		log.Fatal("Ledger connection error: ", err)
	}

	defer closeFn()

	log.Println("Ledger connected to PostgreSQL")

	port := os.Getenv("LEDGER_PORT")
	if port == "" {
		port = "50051"
	}

	listener, err := net.Listen("tcp", "0.0.0.0:"+port)
	if err != nil {
		log.Fatal("Listen error: ", err)
	}

	server := grpc.NewServer(grpc.UnaryInterceptor(grpcserver.UserInterceptor))

	pb.RegisterLedgerServiceServer(
		server,
		grpcserver.New(svc),
	)

	healthServer := health.NewServer()

	healthpb.RegisterHealthServer(server, healthServer)

	healthServer.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_SERVING,
	)

	healthServer.SetServingStatus(
		"ledger.v1.LedgerService",
		healthpb.HealthCheckResponse_SERVING,
	)

	reflection.Register(server)

	metricsMux := http.NewServeMux()

	metricsMux.HandleFunc("GET /metrics", cache.MetricsHandler)

	metricsAddr := os.Getenv("LEDGER_METRICS_ADDR")
	if metricsAddr == "" {
		metricsAddr = "127.0.0.1:9090"
	}

	metricsServer := &http.Server{
		Addr:              metricsAddr,
		Handler:           metricsMux,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      2 * time.Second,
	}

	defer metricsServer.Close()

	go func() {
		log.Printf("Metrics server started on %s", metricsAddr)

		err := metricsServer.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Printf("Metrics server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("Ledger gRPC server started on port %s", port)
		serverErrors <- server.Serve(listener)
	}()

	select {
	case sig := <-stop:
		log.Printf("Received signal: %s", sig)

	case err := <-serverErrors:
		if err != nil {
			log.Printf("gRPC server error: %v", err)
		}
	}

	healthServer.Shutdown()

	log.Println("Ledger graceful shutdown started")

	done := make(chan struct{})

	go func() {
		server.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Ledger graceful shutdown completed")

	case <-time.After(5 * time.Second):
		log.Println("Shutdown timeout, forcing stop")
		server.Stop()
		<-done
	}

	log.Println("Ledger service stopped")
}
