package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:573636@localhost:5432/go_postgres1?sslmode=disable"
	}

	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	sql, err := os.ReadFile("db/002_seed.sql")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := pool.Exec(context.Background(), string(sql)); err != nil {
		log.Fatal(err)
	}

	log.Println("seed complete")
}
