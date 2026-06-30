package main

import (
	"context"
	"sqlc/products"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository interface {
	CreateProduct(ctx context.Context, arg products.CreateProductParams) (products.Product, error)
	GetProduct(ctx context.Context, id int32) (products.Product, error)
	ListProducts(ctx context.Context) ([]products.Product, error)
	UpdateProduct(ctx context.Context, arg products.UpdateProductParams) (products.Product, error)
	DeleteProduct(ctx context.Context, id int32) error
}

type productRepository struct {
	q *products.Queries
}

func NewProductRepository(db *pgxpool.Pool) ProductRepository {
	return &productRepository{
		q: products.New(db),
	}
}

func (r *productRepository) CreateProduct(ctx context.Context, arg products.CreateProductParams) (products.Product, error) {
	return r.q.CreateProduct(ctx, arg)
}

func (r *productRepository) GetProduct(ctx context.Context, id int32) (products.Product, error) {
	return r.q.GetProduct(ctx, id)
}

func (r *productRepository) ListProducts(ctx context.Context) ([]products.Product, error) {
	return r.q.ListProducts(ctx)
}

func (r *productRepository) UpdateProduct(ctx context.Context, arg products.UpdateProductParams) (products.Product, error) {
	return r.q.UpdateProduct(ctx, arg)
}

func (r *productRepository) DeleteProduct(ctx context.Context, id int32) error {
	return r.q.DeleteProduct(ctx, id)
}
