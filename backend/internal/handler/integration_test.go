package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/achmad-dev/mini-erp/internal/domain"
	"github.com/achmad-dev/mini-erp/internal/infrastructure"
	"github.com/achmad-dev/mini-erp/internal/repository"
	"github.com/achmad-dev/mini-erp/internal/service"
	"github.com/achmad-dev/mini-erp/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is required for the PostgreSQL integration suite")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(ctx) })
	schema := fmt.Sprintf("stockflow_test_%d", time.Now().UnixNano())
	name := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+name+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	u, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	params := u.Query()
	params.Set("search_path", schema)
	u.RawQuery = params.Encode()
	if err := migrations.Up(u.String()); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestInventoryAPI(t *testing.T) {
	db := testDatabase(t)
	store := repository.New(db)
	health := service.NewHealth(db.Ping, func(context.Context) error { return nil })
	products, orders := service.NewProducts(store), service.NewOrders(store)
	stock := service.NewStock(store)
	handler := NewHandler(products, stock, orders, health)
	request := func(method, path, body string) *httptest.ResponseRecorder {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(method, path, strings.NewReader(body)))
		return res
	}
	expectStatus := func(t *testing.T, res *httptest.ResponseRecorder, status int) {
		t.Helper()
		if res.Code != status {
			t.Fatalf("expected %d, got %d: %s", status, res.Code, res.Body)
		}
	}
	readInventory := func(t *testing.T, sku string, wantStock, wantMovements int) {
		t.Helper()
		var stock, movements int
		err := db.QueryRow(t.Context(), `SELECT stock, (SELECT count(*) FROM stock_movements WHERE product_id = p.id)
			FROM products p WHERE sku = $1`, sku).Scan(&stock, &movements)
		if err != nil || stock != wantStock || movements != wantMovements {
			t.Fatalf("expected stock=%d movements=%d; got stock=%d movements=%d (%v)", wantStock, wantMovements, stock, movements, err)
		}
	}
	insertProduct := func(t *testing.T, sku string, stock int) int {
		t.Helper()
		var id int
		err := db.QueryRow(t.Context(), `INSERT INTO products (sku, name, stock, price)
			VALUES ($1, 'Test product', $2, 1000) RETURNING id`, sku, stock).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}

	t.Run("health checks PostgreSQL and Redis", func(t *testing.T) {
		redisURL := os.Getenv("TEST_REDIS_URL")
		if redisURL == "" {
			t.Skip("TEST_REDIS_URL is required for the live Redis health check")
		}
		client, err := infrastructure.OpenRedis(redisURL)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = client.Close() })
		health := service.NewHealth(db.Ping, func(ctx context.Context) error {
			return client.Ping(ctx).Err()
		})
		res := httptest.NewRecorder()
		NewHandler(products, stock, orders, health).ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/health", nil))
		expectStatus(t, res, http.StatusOK)
	})

	t.Run("list seeded products and filter case insensitively", func(t *testing.T) {
		res := request(http.MethodGet, "/api/products?search=bOx&filter=active&page=1&limit=1", "")
		expectStatus(t, res, http.StatusOK)
		var page struct {
			Data  []domain.Product `json:"data"`
			Total int              `json:"total"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		if page.Total != 2 || len(page.Data) != 1 || page.Data[0].LastMovementAt == nil {
			t.Fatalf("unexpected page: %s", res.Body)
		}
	})

	t.Run("stock adjustment commits stock and movement together", func(t *testing.T) {
		id := insertProduct(t, "ADJUST", 3)
		path := fmt.Sprintf("/api/products/%d/stock", id)
		res := request(http.MethodPost, path, `{"type":"out","qty":4}`)
		expectStatus(t, res, http.StatusConflict)
		var envelope struct {
			Error domain.Error `json:"error"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Error.Code != "INSUFFICIENT_STOCK" || envelope.Error.Available == nil || *envelope.Error.Available != 3 {
			t.Fatalf("unexpected response: %s", res.Body)
		}
		readInventory(t, "ADJUST", 3, 0)
		expectStatus(t, request(http.MethodPost, path, `{"type":"in","qty":2,"note":"Restocked"}`), http.StatusCreated)
		readInventory(t, "ADJUST", 5, 1)
		res = request(http.MethodGet, fmt.Sprintf("/api/products/%d/movements", id), "")
		expectStatus(t, res, http.StatusOK)
		var history struct {
			Data []domain.Movement `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &history); err != nil {
			t.Fatal(err)
		}
		if len(history.Data) != 1 || history.Data[0].Qty != 2 || history.Data[0].Type != "in" {
			t.Fatalf("unexpected stock history: %s", res.Body)
		}
		expectStatus(t, request(http.MethodDelete, fmt.Sprintf("/api/products/%d", id), ""), http.StatusConflict)
	})

	t.Run("product lifecycle", func(t *testing.T) {
		res := request(http.MethodPost, "/api/products", `{"sku":"NEW","name":"New item","price":0}`)
		expectStatus(t, res, http.StatusCreated)
		var p domain.Product
		if err := json.Unmarshal(res.Body.Bytes(), &p); err != nil || !p.Active || p.LastMovementAt != nil {
			t.Fatalf("unexpected product: %s (%v)", res.Body, err)
		}
		path := fmt.Sprintf("/api/products/%d", p.ID)
		expectStatus(t, request(http.MethodPut, path, `{"sku":"NEW","name":"Updated","price":20,"is_active":false}`), http.StatusOK)
		expectStatus(t, request(http.MethodDelete, path, ""), http.StatusNoContent)
		expectStatus(t, request(http.MethodPut, path, `{"sku":"NEW","name":"Updated","price":20}`), http.StatusNotFound)
	})

	t.Run("all order items roll back when one is insufficient", func(t *testing.T) {
		insertProduct(t, "ENOUGH", 8)
		insertProduct(t, "SHORT", 0)
		res := request(http.MethodPost, "/api/orders", `{"customer":"Rollback test","items":[{"sku":"ENOUGH","qty":1},{"sku":"SHORT","qty":2}]}`)
		expectStatus(t, res, http.StatusConflict)
		var envelope struct {
			Error domain.Error `json:"error"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.Error.SKU != "SHORT" || envelope.Error.Available == nil || *envelope.Error.Available != 0 {
			t.Fatalf("unexpected response: %s", res.Body)
		}
		readInventory(t, "ENOUGH", 8, 0)
		readInventory(t, "SHORT", 0, 0)
		var count int
		if err := db.QueryRow(t.Context(), `SELECT count(*) FROM sales_orders WHERE customer = 'Rollback test'`).Scan(&count); err != nil || count != 0 {
			t.Fatalf("expected no orders, got %d (%v)", count, err)
		}
	})

	t.Run("concurrent creates and cancels consume and restore stock exactly once", func(t *testing.T) {
		insertProduct(t, "RACE", 5)
		race := func(path, body string, successStatus int) *httptest.ResponseRecorder {
			start := make(chan struct{})
			done := make(chan *httptest.ResponseRecorder, 2)
			for range 2 {
				go func() {
					<-start
					done <- request(http.MethodPost, path, body)
				}()
			}
			close(start)
			first, second := <-done, <-done
			if first.Code != successStatus {
				first, second = second, first
			}
			expectStatus(t, first, successStatus)
			expectStatus(t, second, http.StatusConflict)
			return first
		}

		res := race("/api/orders", `{"customer":"Concurrent test","items":[{"sku":"RACE","qty":4}]}`, http.StatusCreated)
		var o domain.Order
		if err := json.Unmarshal(res.Body.Bytes(), &o); err != nil || o.Total != 4000 || len(o.Items) != 1 || o.Items[0].UnitPrice != 1000 {
			t.Fatalf("unexpected order: %s (%v)", res.Body, err)
		}
		readInventory(t, "RACE", 1, 1)
		path := fmt.Sprintf("/api/orders/%d", o.ID)
		race(path+"/cancel", "", http.StatusOK)
		readInventory(t, "RACE", 5, 2)
		res = request(http.MethodGet, path, "")
		expectStatus(t, res, http.StatusOK)
		if err := json.Unmarshal(res.Body.Bytes(), &o); err != nil || o.Status != "CANCELLED" || o.CancelledAt == nil {
			t.Fatalf("unexpected cancelled order: %s (%v)", res.Body, err)
		}
		var price sql.NullInt64
		err := db.QueryRow(t.Context(), `SELECT unit_price FROM sales_order_items WHERE order_id = $1`, o.ID).Scan(&price)
		if err != nil || !price.Valid || price.Int64 != 1000 {
			t.Fatalf("expected original price, got %v (%v)", price, err)
		}
	})

	t.Run("idempotency key prevents duplicate orders", func(t *testing.T) {
		insertProduct(t, "IDEMP", 5)
		postWithKey := func(key string) *httptest.ResponseRecorder {
			req := httptest.NewRequest(http.MethodPost, "/api/orders", strings.NewReader(`{"customer":"Retry test","items":[{"sku":"IDEMP","qty":2}]}`))
			req.Header.Set("Idempotency-Key", key)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			return res
		}
		first := postWithKey("order-retry-1")
		expectStatus(t, first, http.StatusCreated)
		var created domain.Order
		if err := json.Unmarshal(first.Body.Bytes(), &created); err != nil {
			t.Fatal(err)
		}
		second := postWithKey("order-retry-1")
		expectStatus(t, second, http.StatusOK)
		var replayed domain.Order
		if err := json.Unmarshal(second.Body.Bytes(), &replayed); err != nil {
			t.Fatal(err)
		}
		if replayed.ID != created.ID {
			t.Fatalf("expected same order ID %d, got %d", created.ID, replayed.ID)
		}
		readInventory(t, "IDEMP", 3, 1)
	})

	t.Run("daily sales report returns totals for active orders", func(t *testing.T) {
		today := time.Now().UTC().Format("2006-01-02")
		expectStatus(t, request(http.MethodGet, "/api/reports/daily-sales?date=not-a-date", ""), http.StatusBadRequest)
		res := request(http.MethodGet, "/api/reports/daily-sales?date="+today, "")
		expectStatus(t, res, http.StatusOK)
		var report domain.DailySalesReport
		if err := json.Unmarshal(res.Body.Bytes(), &report); err != nil {
			t.Fatal(err)
		}
		if report.Date != today || report.OrderCount < 1 || report.ItemsSold < 2 || report.TotalSales == "0" {
			t.Fatalf("unexpected report: %s", res.Body)
		}
	})
}
