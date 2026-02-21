package main

import (
	"net"
	"real-world-grpc/product-service/repository"
	"real-world-grpc/shared/config"
	"real-world-grpc/shared/logger"
	"real-world-grpc/shared/pb"

	"google.golang.org/grpc"
)

func main() {
	logger.InitLogger()
	log := logger.GetLogger("Product-service")

	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatalf("Faild to Load Product-service config")
	}

	log.Infof("Attempting to listen on port: %s", cfg.Port)
	lis, err := net.Listen("tcp", cfg.Port)
	if err != nil {
		log.Fatalf("Failed to listen on port %s: %v", cfg.Port, err)
	}

	productRepo := &repository.ProductRepository{
		Products: make(map[int64]*pb.Product),
	}

	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, productRepo)

	log.Infof("Product Service is live on %s ", cfg.Port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal("Faild to server gRPC")
	}

}
