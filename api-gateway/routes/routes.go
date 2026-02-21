package routes

import (
	"real-world-grpc/api-gateway/handlers"
	"real-world-grpc/api-gateway/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, h *handlers.GatewayHandler) {
	// Public routes
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)

	// Protected routes
	productRoutes := r.Group("/products")
	productRoutes.Use(middleware.AuthRequired(h.AuthClient))
	{
		productRoutes.POST("/", h.CreateProduct)
		productRoutes.GET("/", h.ListProducts)
		productRoutes.GET("/:id", h.GetProduct)
		productRoutes.DELETE("/:id", h.DeleteProduct)
	}
}
