package main

import (
	"log"
	"os"

	"github.com/achmad-dev/mini-erp/internal/infrastructure"
	"github.com/achmad-dev/mini-erp/migrations"
)

func main() {
	if err := infrastructure.LoadEnv(); err != nil {
		log.Fatal(err)
	}
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if err := migrations.Up(databaseURL); err != nil {
		log.Fatal(err)
	}
	log.Print("Database migrations are up to date")
}
