# StockFlow requirements checklist

Use the checkboxes to record verified behavior. Check transaction safety and the path from the API’s stock conflict to the UI first.

## Repository and database

- [ ] `backend/` contains the Go service with `cmd/` and `internal/`.
- [ ] `frontend/` contains the React and TypeScript app built with Vite.
- [ ] The repository root contains `docker-compose.yml` and `README.md`.
- [ ] PostgreSQL stores products, stock movements, sales orders, and sales order items with foreign keys.
- [ ] The schema enforces unique SKUs, nonnegative stock and prices, positive movement and order quantities, valid movement directions, and valid order statuses.
- [ ] Product prices, item prices, and order totals use integers in IDR.
- [ ] A fresh database contains at least 12 realistic products and at least two sample orders.

## Backend API

### Products and stock

- [ ] `GET /api/products?search=&page=&limit=` returns `{data, page, limit, total}` and searches SKU and name case-insensitively.
- [ ] Each listed product includes `last_movement_at` as an ISO timestamp or `null`. The README explains how it is obtained.
- [ ] `POST /api/products` returns `201` and validates a required, unique SKU, a required name, and a nonnegative integer price.
- [ ] `PUT /api/products/{id}` updates the product and returns `404` for a missing product.
- [ ] `DELETE /api/products/{id}` returns `204` on success. Products with movement history return `409` with `error.code: PRODUCT_HAS_HISTORY`, and their history is preserved.
- [ ] `POST /api/products/{id}/stock` accepts `{type, qty, note}`, with `type` set to `in` or `out` and a positive integer quantity. The stock change and movement commit together.
- [ ] An overdraw returns `409` with `error.code: INSUFFICIENT_STOCK` and `error.available`. Stock and movement history remain intact.
- [ ] `GET /api/products/{id}/movements` returns `{data: [...]}` with movements newest first.

### Orders and transaction safety

- [ ] `POST /api/orders` accepts `{customer, items: [{sku, qty}]}` and returns `201` with the created order, item unit prices, and server-computed total.
- [ ] Empty items, unknown SKUs, duplicate SKUs, and quantities of zero or less each return `400` with a clear message before any writes.
- [ ] The server reads unit prices from the products table and computes the total without accepting client-supplied prices.
- [ ] All items, stock decrements, and the order itself commit in one transaction.
- [ ] If any item is short, the API returns `409` with `error.code: INSUFFICIENT_STOCK`, `error.sku`, and `error.available`. Every item's stock stays at its original quantity and no order is created.
- [ ] Concurrent orders targeting the same SKU cannot drive stock negative. The transaction guards the update or locks the affected rows.
- [ ] `GET /api/orders/{id}` returns the order, items, status, and total.
- [ ] `POST /api/orders/{id}/cancel` restores stock and marks the order cancelled. A repeated cancellation returns `409` and restores no further stock.

## Frontend

1. **Products page**
   - [ ] The table shows SKU, name, price formatted like `Rp 1.234.567`, stock, a status badge, relative last movement such as `2h ago`, and actions.
   - [ ] Search is debounced. Filters include All, Active, Inactive, and Low stock (≤ 10).
   - [ ] Loading, empty, and error states are reachable. The error state offers retry.
2. **Adjust stock**
   - [ ] The modal accepts direction, quantity, and note. It validates a positive whole quantity and disables submission while saving.
   - [ ] An API `409 INSUFFICIENT_STOCK` is shown in the modal with the available quantity.
3. **Create an order**
   - [ ] The user can enter a customer name and one or more SKU and quantity lines.
   - [ ] Success opens the created order and shows the server-computed total.
   - [ ] An API `409` highlights the exact SKU and shows its available quantity. API `400` messages are visible.
4. **Order detail**
   - [ ] The detail view shows items, status, and total.
   - [ ] Cancellation requires confirmation. Returning to the products list shows the restored stock.
5. **Inventory summary**
   - [ ] Cards show total products, active products, total stock value, and low-stock count from server data.
   - [ ] The summary refreshes after mutations.

### Frontend integration

- [ ] TypeScript strict mode is enabled. Shared API types live in one module, and domain data uses no `any`.
- [ ] One API client owns fetch calls, endpoint URLs, and error-envelope parsing.
- [ ] The frontend uses the real API. The README documents the Vite proxy or CORS setup.

## Engineering and delivery

- [ ] A fresh checkout runs in five minutes or less. Verify that plain `docker compose up` starts PostgreSQL and applies migrations and seed data.
- [ ] If Go and React run outside Compose, the README clearly gives the commands for both.
- [ ] A backend test verifies that insufficient stock writes nothing.
- [ ] A backend test verifies that a successful adjustment writes a movement and updates stock.
- [ ] Vitest covers frontend validation or other pure logic.
- [ ] Git history contains meaningful backend and frontend commits across the work.
- [ ] The README includes step-by-step setup, API curl examples, design decisions, future improvements, and actual hours spent.

## Bonus

- [ ] A backend concurrency test passes with `go test -race`.
- [ ] Retrying `POST /api/orders` with the same `Idempotency-Key` never creates a second order.
- [ ] Docker Compose runs PostgreSQL, the Go API, and the React frontend together end to end.
- [ ] `GET /api/reports/daily-sales?date=` feeds a daily sales summary card.
- [ ] The interface includes skeleton loading rows, a reusable `useDebounce` hook, and polished styling.
