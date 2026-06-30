package main

import (
	"context"
	"fmt"
	"math/big"
	"sqlc/products"

	"github.com/jackc/pgx/v5/pgtype"
)

type ProductResponse struct {
	ID        int32  `json:"id"`
	Name      string `json:"name"`
	Price     string `json:"price"`
	Available bool   `json:"available"`
	Created   string `json:"created"`
}

type CreateProductRequest struct {
	Name      string `json:"name" binding:"required"`
	Price     string `json:"price" binding:"required"`
	Available *bool  `json:"available" binding:"required"`
}

type UpdateProductRequest struct {
	Name      string `json:"name" binding:"required"`
	Price     string `json:"price" binding:"required"`
	Available *bool  `json:"available" binding:"required"`
}

type ProductService interface {
	CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error)
	GetProduct(ctx context.Context, id int32) (*ProductResponse, error)
	ListProducts(ctx context.Context) ([]ProductResponse, error)
	UpdateProduct(ctx context.Context, id int32, req UpdateProductRequest) (*ProductResponse, error)
	DeleteProduct(ctx context.Context, id int32) error
}

type productService struct {
	repo ProductRepository
}

func NewProductService(repo ProductRepository) ProductService {
	return &productService{repo: repo}
}

func mapToResponse(p products.Product) ProductResponse {
	// Convert pgtype.Numeric to string
	priceStr := "0"
	if p.Price.Valid {
        val, _ := p.Price.Float64Value()
		priceStr = fmt.Sprintf("%.2f", val.Float64)
	}

	createdStr := ""
	if p.Created.Valid {
		createdStr = p.Created.Time.Format("2006-01-02T15:04:05Z07:00")
	}

	return ProductResponse{
		ID:        p.ID,
		Name:      p.Name,
		Price:     priceStr,
		Available: p.Available,
		Created:   createdStr,
	}
}

func parseNumeric(s string) pgtype.Numeric {
	var num pgtype.Numeric
    // simple way to parse string to pgtype.Numeric using big.Rat
    _, ok := new(big.Rat).SetString(s)
    if !ok {
        return pgtype.Numeric{Valid: false}
    }
    // Alternatively, just scan it
    err := num.Scan(s)
    if err != nil {
        return pgtype.Numeric{Valid: false}
    }
	return num
}

func (s *productService) CreateProduct(ctx context.Context, req CreateProductRequest) (*ProductResponse, error) {
	arg := products.CreateProductParams{
		Name:      req.Name,
		Price:     parseNumeric(req.Price),
		Available: *req.Available,
	}

	product, err := s.repo.CreateProduct(ctx, arg)
	if err != nil {
		return nil, err
	}

	res := mapToResponse(product)
	return &res, nil
}

func (s *productService) GetProduct(ctx context.Context, id int32) (*ProductResponse, error) {
	product, err := s.repo.GetProduct(ctx, id)
	if err != nil {
		return nil, err
	}
	res := mapToResponse(product)
	return &res, nil
}

func (s *productService) ListProducts(ctx context.Context) ([]ProductResponse, error) {
	productsList, err := s.repo.ListProducts(ctx)
	if err != nil {
		return nil, err
	}

	var responses []ProductResponse
	for _, p := range productsList {
		responses = append(responses, mapToResponse(p))
	}
	return responses, nil
}

func (s *productService) UpdateProduct(ctx context.Context, id int32, req UpdateProductRequest) (*ProductResponse, error) {
	arg := products.UpdateProductParams{
		ID:        id,
		Name:      req.Name,
		Price:     parseNumeric(req.Price),
		Available: *req.Available,
	}

	product, err := s.repo.UpdateProduct(ctx, arg)
	if err != nil {
		return nil, err
	}

	res := mapToResponse(product)
	return &res, nil
}

func (s *productService) DeleteProduct(ctx context.Context, id int32) error {
	return s.repo.DeleteProduct(ctx, id)
}
