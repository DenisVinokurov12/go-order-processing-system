package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/client/auth"
	pb "github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/pb/order"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/repository"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/server"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/service"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	port := os.Getenv("ORDER_SERVICE_GRPC_PORT")
	if port == "" {
		log.Fatal("$ORDER_SERVICE_GRPC_PORT environment variable must be set")
		return
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal(err)
		return
	}

	db := createDbConnection()
	defer db.Close()

	authClientConn, err := getAuthClientConn()
	if err != nil {
		log.Fatal(err)
		return
	}
	defer authClientConn.Close()

	authClient := auth.NewAuthClient(authClientConn, getTimeoutFromEnv("AUTH_SERVICE_GRPC_TIMEOUT"))

	repo := repository.NewPostgresOrderRepo(db)
	orderService := service.NewOrderService(repo, authClient)
	grpcServer := server.NewOrderServer(orderService)

	s := grpc.NewServer(grpc.UnaryInterceptor(timeoutInterceptor()))
	pb.RegisterOrderServiceServer(s, grpcServer)

	if err = s.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

func getAuthClientConn() (*grpc.ClientConn, error) {
	authServiceHost := os.Getenv("AUTH_SERVICE_GRPC_HOST")
	authServicePort := os.Getenv("AUTH_SERVICE_GRPC_PORT")

	if authServiceHost == "" || authServicePort == "" {
		return nil, errors.New("AUTH_SERVICE_GRPC_HOST or AUTH_SERVICE_GRPC_PORT is not set")
	}

	conn, err := grpc.NewClient(
		authServiceHost+":"+authServicePort,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		return nil, err
	}

	return conn, nil
}

func createDbConnection() *sql.DB {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open(os.Getenv("DB_TYPE"), dsn)

	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	return db
}

func getTimeoutFromEnv(name string) time.Duration {
	rawTimeout := os.Getenv(name)
	timeoutDuration, err := time.ParseDuration(rawTimeout)

	if err != nil {
		log.Fatalf("invalid %s: %v: %v", name, rawTimeout, err)
	}
	if timeoutDuration <= 0 {
		log.Fatalf("bad %s value: it must be positive duration (e.g. \"3s\")", name)
	}

	return timeoutDuration
}

func timeoutInterceptor() grpc.UnaryServerInterceptor {
	timeout := getTimeoutFromEnv("ORDER_SERVICE_REQUEST_TIMEOUT")
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		reqCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()

		return handler(reqCtx, req)
	}
}
