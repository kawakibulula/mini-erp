package service

import (
	"context"
	"time"

	"github.com/achmad-dev/mini-erp/internal/domain"
)

type Health struct {
	pingPostgres func(context.Context) error
	pingRedis    func(context.Context) error
}

func NewHealth(pingPostgres, pingRedis func(context.Context) error) *Health {
	return &Health{pingPostgres: pingPostgres, pingRedis: pingRedis}
}

func (h *Health) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := h.pingPostgres(ctx); err != nil {
		return &domain.Error{Code: "DATABASE_UNAVAILABLE", Message: "PostgreSQL is unavailable."}
	}
	if err := h.pingRedis(ctx); err != nil {
		return &domain.Error{Code: "REDIS_UNAVAILABLE", Message: "Redis is unavailable."}
	}
	return nil
}
