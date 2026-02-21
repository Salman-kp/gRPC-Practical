package repository

import (
	"context"
	"errors"
	"real-world-grpc/shared/pb"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthRepository struct {
	pb.UnimplementedAuthServiceServer
	Users    map[string]*pb.RegisterRequest
	JwSecret string
}

type Claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

func (r *AuthRepository) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	if _, exists := r.Users[req.Email]; exists {
		return nil, errors.New("User already Exists")
	}
	r.Users[req.Email] = req
	return &pb.RegisterResponse{Message: "Succefuylly Registerd"}, nil
}

func (r *AuthRepository) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	user, exists := r.Users[req.Email]
	if !exists || user.Password != req.Password {
		return nil, errors.New("Invalid email or password")
	}
	claims := &Claims{
		Email: req.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(r.JwSecret))

	return &pb.LoginResponse{Token: tokenString}, nil
}

func (r *AuthRepository) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(req.Token, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(r.JwSecret), nil
	})
	if err != nil || !token.Valid {
		return &pb.ValidateTokenResponse{Valid: false}, errors.New("Invalid token")
	}
	return &pb.ValidateTokenResponse{Email: claims.Email, Valid: true}, nil
}
