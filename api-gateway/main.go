package main

import (
	"real-world-grpc/api-gateway/handlers"
	"real-world-grpc/api-gateway/routes"
	"real-world-grpc/shared/config"
	"real-world-grpc/shared/logger"
	"real-world-grpc/shared/pb"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	logger.InitLogger()
	log := logger.GetLogger("api-gateway")

	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatal("Could not load config: ", err)
	}

	// ADD THESE LOGS TO SEE WHAT VIPER IS ACTUALLY DOING:
	log.Infof("Auth Addr: '%s'", cfg.AuthSrvAddr)
	log.Infof("Product Addr: '%s'", cfg.ProductSrvAddr)

	authConn, err := grpc.Dial(cfg.AuthSrvAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Could not connect to Auth Service: %v", err)
	}
	prodConn, err := grpc.Dial(cfg.ProductSrvAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Could not connect to Product Service: %v", err)
	}

	h := &handlers.GatewayHandler{
		AuthClient:    pb.NewAuthServiceClient(authConn),
		ProductClient: pb.NewProductServiceClient(prodConn),
	}

	r := gin.Default()
	routes.SetupRoutes(r, h)

	log.Infof("Gateway started on %s", cfg.Port)
	r.Run(cfg.Port)
}
