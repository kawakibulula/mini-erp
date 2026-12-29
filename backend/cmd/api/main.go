package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/achmad-dev/mini-erp/internal/handler"
	"github.com/achmad-dev/mini-erp/internal/infrastructure"
	"github.com/achmad-dev/mini-erp/internal/repository"
	"github.com/achmad-dev/mini-erp/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := infrastructure.LoadEnv(); err != nil {
		return err
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := infrastructure.OpenDatabase(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()

	cache, err := infrastructure.OpenRedis(os.Getenv("REDIS_URL"))
	if err != nil {
		return err
	}
	defer cache.Close()

	store := repository.New(db)
	products := service.NewProducts(store)
	stock := service.NewStock(store)
	orders := service.NewOrders(store)
	health := service.NewHealth(db.Ping, func(ctx context.Context) error {
		return cache.Ping(ctx).Err()
	})
	server := &http.Server{
		Addr:              addr,
		Handler:           handler.NewHandler(products, stock, orders, health),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("StockFlow API listening on %s", addr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
