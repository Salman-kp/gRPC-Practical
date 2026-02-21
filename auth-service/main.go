package main

import (
	"net"
	"real-world-grpc/auth-service/repository"
	"real-world-grpc/shared/config"
	"real-world-grpc/shared/logger"
	"real-world-grpc/shared/pb"

	"google.golang.org/grpc"
)

func main() {
	logger.InitLogger()
	log := logger.GetLogger("Auth-service")
   	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatal("Could not load config")
	}

	log.Infof("Attempting to listen on port: %s", cfg.Port)
	lis, err := net.Listen("tcp", cfg.Port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", cfg.Port, err)
	}

	authRepo := &repository.AuthRepository{
		Users:    make(map[string]*pb.RegisterRequest),
		JwSecret: cfg.JwtSecret,
	}

	grpcServer := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpcServer, authRepo)

	log.Infof("Auth service is running on %s", cfg.Port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal("Faild to serve gRPC")
	}
}
