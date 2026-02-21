package repository

import (
	"context"
	"errors"
	"real-world-grpc/shared/pb"
)

type ProductRepository struct {
	pb.UnimplementedProductServiceServer
	Products map[int64]*pb.Product
}

func (r *ProductRepository) CreateProduct(ctx context.Context, req *pb.CreateProductRequest) (*pb.ProductResponse, error) {
	p := req.GetProduct()
	if _, exists := r.Products[p.Id]; exists {
		return nil, errors.New("product id already exists")
	}
	r.Products[p.Id] = p
	return &pb.ProductResponse{Message: "Product created successfully"}, nil
}

func (r *ProductRepository) GetProduct(ctx context.Context, req *pb.GetProductRequest) (*pb.ProductResponse, error) {
	p, exists := r.Products[req.Id]
	if !exists {
		return nil, errors.New("product not found")
	}
	return &pb.ProductResponse{Product: p}, nil
}

func (r *ProductRepository) ListProduct(ctx context.Context, req *pb.ListProductRequest) (*pb.ListProductRespose, error) {
	var list []*pb.Product
	for _, p := range r.Products {
		list = append(list, p)
	}
	return &pb.ListProductRespose{Product: list}, nil
}

func (r *ProductRepository) DeleteProduct(ctx context.Context, req *pb.DeleteProductRequest) (*pb.ProductResponse, error) {
	if _, exists := r.Products[req.Id]; !exists {
		return nil, errors.New("cannot delete: product not found")
	}
	delete(r.Products, req.Id)
	return &pb.ProductResponse{Message: "Product deleted successfully"}, nil
}
