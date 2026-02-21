package middleware

import (
	"fmt"
	"net/http"
	"real-world-grpc/shared/pb"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthRequired(authClient pb.AuthServiceClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		fmt.Printf("DEBUG: Received Header: [%s]\n", authHeader)
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		res, err := authClient.ValidateToken(c.Request.Context(), &pb.ValidateTokenRequest{Token: token})
		if err != nil || !res.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			return
		}

		c.Set("user_email", res.Email)
		c.Next()
	}
}
