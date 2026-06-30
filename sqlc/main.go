package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	connStr := "postgres://postgres:573636@localhost:5432/sqlctest?sslmode=disable"

	// Connect to postgres using pgxpool
	ctx := context.Background()
	dbPool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("Unable to create connection pool: %v\n", err)
	}
	defer dbPool.Close()

	// Verify connection
	if err := dbPool.Ping(ctx); err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}
	log.Println("Successfully connected to the database!")

	// Initialize Repository, Service, and Handler
	repo := NewProductRepository(dbPool)
	service := NewProductService(repo)
	handler := NewProductHandler(service)

	// Setup Gin Engine
	r := gin.Default()

	// Setup Routes
	SetupRoutes(r, handler)

	// Start Server
	log.Println("Starting server on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
