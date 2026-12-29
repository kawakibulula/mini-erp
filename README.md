# StockFlow

Simple inventory and sales order app using Go, PostgreSQL, Redis, React, TypeScript, and Vite.

## How to run locally

With Docker Compose:

```sh
docker compose up --build
```

That runs PostgreSQL, applies migrations + seed data (12 products, 2 sample orders), starts Redis, runs the Go API at `http://127.0.0.1:8080`, and runs the frontend at `http://127.0.0.1:5173`.

### Running Go and React outside Compose

Copy `.env.example` to `.env` if you don't have one yet:

```sh
cp .env.example .env
```

Start PostgreSQL and Redis:

```sh
docker compose up -d db redis
```

Run migrations and start the backend:

```sh
cd backend
go run ./cmd/migrate
go run ./cmd/api
```

Start the frontend:

```sh
cd frontend
bun install
bun run dev
```

For local dev, `frontend/vite.config.ts` proxies `/api` to `http://127.0.0.1:8080` (or `API_PROXY_TARGET` inside Docker), so the frontend hits the same origin and doesn't need CORS config.

## Checks and tests

Same commands as `.github/workflows/checks.yml`:

```sh
# Frontend
cd frontend
bun run lint
bun --bun run test
bun --bun run build

# Backend (needs TEST_DATABASE_URL and TEST_REDIS_URL for integration tests)
cd backend
go vet ./...
go test -race -count=1 -v ./...
```

## API examples

```sh
# Health check
curl http://127.0.0.1:8080/api/health

# List products (filter: all | active | inactive | low-stock)
curl "http://127.0.0.1:8080/api/products?search=box&filter=active&page=1&limit=20"

# Summary numbers
curl http://127.0.0.1:8080/api/products/summary

# Create product
curl -X POST http://127.0.0.1:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{"sku":"TAPE-24","name":"Masking tape, 24 mm","price":9500,"is_active":true}'

# Update product
curl -X PUT http://127.0.0.1:8080/api/products/1 \
  -H "Content-Type: application/json" \
  -d '{"sku":"BOX-S","name":"Small shipping carton","price":5000,"is_active":true}'

# Delete product (returns 409 PRODUCT_HAS_HISTORY if it already has movements/orders)
curl -X DELETE http://127.0.0.1:8080/api/products/1

# Adjust stock (type: in | out)
curl -X POST http://127.0.0.1:8080/api/products/1/stock \
  -H "Content-Type: application/json" \
  -d '{"type":"out","qty":2,"note":"Manual adjustment"}'

# Stock history (newest first)
curl http://127.0.0.1:8080/api/products/1/movements

# Create order (same Idempotency-Key returns the same order instead of creating another one)
curl -X POST http://127.0.0.1:8080/api/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-demo-1" \
  -d '{"customer":"Nusa Fulfillment","items":[{"sku":"BOX-S","qty":2}]}'

# Get order
curl http://127.0.0.1:8080/api/orders/1

# Cancel order (restores stock; cancelling again returns 409)
curl -X POST http://127.0.0.1:8080/api/orders/1/cancel

# Daily sales report (defaults to today UTC if date is empty)
curl "http://127.0.0.1:8080/api/reports/daily-sales?date=2026-12-29"
```

## How `last_movement_at` works

`GET /api/products` gets `last_movement_at` with a subquery on `stock_movements`:

```sql
(SELECT created_at FROM stock_movements WHERE product_id = p.id ORDER BY created_at DESC LIMIT 1)
```

There's an index on `stock_movements (product_id, created_at DESC)` so it stays fast. If a product has no movements yet, it returns `null`.

## Notes on design

- Prices use `INTEGER` in IDR and order totals use `BIGINT`. Totals like `stock_value` and `total_sales` come back as strings so big numbers don't break JS precision (formatted with `BigInt` on the frontend).
- Stock adjustments, order creation, and order cancellation run in DB transactions with `SELECT ... FOR UPDATE`. When locking multiple SKUs we sort by `id` to avoid deadlocks. If one item doesn't have enough stock, nothing gets written.
- `POST /api/orders` ignores client-side prices (and rejects unknown JSON fields). It reads unit prices from the `products` table and calculates the total on the server.
- Retrying `POST /api/orders` with the same `Idempotency-Key` locks that key for the transaction (`pg_advisory_xact_lock`) and returns the original order if it already exists.
- All API calls and error parsing go through `frontend/src/utils/api.ts`, and shared types live in `frontend/src/types/types.ts`.
- Search uses `useDebounce` (`frontend/src/hooks/useDebounce.ts`), and the products table shows skeleton rows while loading.

## If I have more time

- Deploy this to GCP using Terraform and put Cloudflare in front to mitigate DDoS.
- Add auth / roles so not everyone can adjust stock or cancel orders.
- Add a date picker in the UI for the daily sales card instead of only showing today (UTC).
- Paginate stock movement history for products that get updated a lot.

## Hours spent

7+ hours including rest and scrolling tiktok
