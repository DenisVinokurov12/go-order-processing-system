package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/security"
	_ "github.com/lib/pq"

	pb "github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/pb/auth"
	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/repository"
	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/server"
	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/service"
	"google.golang.org/grpc"
)

func main() {
	port := os.Getenv("AUTH_SERVICE_GRPC_PORT")
	if port == "" {
		log.Fatal("$AUTH_SERVICE_GRPC_PORT environment variable must be set")
		return
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal(err)
		return
	}

	db := createDbConnection()
	defer db.Close()

	repo := repository.NewPostgresUserRepo(db)
	authService := *service.NewAuthService(repo, &security.BcryptHasher{}, getTokenManager())
	grpcServer := server.NewServer(authService)

	s := grpc.NewServer()
	pb.RegisterAuthServiceServer(s, grpcServer)

	if err = s.Serve(listener); err != nil {
		log.Fatal(err)
	}
}

func getTokenManager() security.TokenManager {
	ttl, err := strconv.ParseInt(os.Getenv("JWT_TTL_SECS"), 10, 64)

	if err != nil {
		log.Fatal(err)
		return nil
	}

	return security.NewJWTManager(os.Getenv("JWT_SECRET"), time.Duration(ttl)*time.Second)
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
