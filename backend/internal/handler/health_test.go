package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/achmad-dev/mini-erp/internal/service"
)

func TestHealthDependencies(t *testing.T) {
	unavailable := errors.New("connection failed")
	tests := []struct {
		name, code            string
		postgresErr, redisErr error
		status                int
	}{
		{name: "ready", status: http.StatusOK},
		{name: "postgres unavailable", postgresErr: unavailable, status: http.StatusServiceUnavailable, code: "DATABASE_UNAVAILABLE"},
		{name: "redis unavailable", redisErr: unavailable, status: http.StatusServiceUnavailable, code: "REDIS_UNAVAILABLE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			health := service.NewHealth(
				func(context.Context) error { return tt.postgresErr },
				func(context.Context) error { return tt.redisErr },
			)
			res := httptest.NewRecorder()
			NewHandler(nil, nil, nil, health).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/health", nil))
			if res.Code != tt.status {
				t.Fatalf("got %d, want %d: %s", res.Code, tt.status, res.Body)
			}
			var body struct {
				Status string `json:"status"`
				Error  struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error.Code != tt.code || (tt.status == http.StatusOK && body.Status != "ok") {
				t.Fatalf("unexpected response: %s", res.Body)
			}
		})
	}
}
