import { useEffect, useState } from "react";
import {
  errorMessage,
  getDailySales,
  getSummary,
  listProducts,
} from "./utils/api";
import { useDebounce } from "./hooks/useDebounce";
import { dateTime, relativeTime, rupiah } from "./utils/format";
import {
  CreateOrderDialog,
  LookupOrderDialog,
  OrderDetailsDialog,
} from "./components/OrderDialogs";
import {
  DeleteProductDialog,
  HistoryDialog,
  ProductEditor,
  StockDialog,
} from "./components/ProductDialogs";
import type {
  DailySalesReport,
  Order,
  Product,
  ProductFilter,
  ProductPage,
  ProductSummary,
} from "./types/types";

type Modal =
  | { kind: "product"; product?: Product }
  | { kind: "stock" | "history" | "delete"; product: Product }
  | { kind: "new-order" | "find-order" }
  | { kind: "order"; order: Order };

type LoadState =
  | { status: "loading" }
  | { status: "error"; message: string }
  | {
      status: "ready";
      products: ProductPage;
      summary: ProductSummary;
      dailySales: DailySalesReport;
    };

const skeletonRows = ["sk-1", "sk-2", "sk-3", "sk-4", "sk-5"];

const filters: { value: ProductFilter; label: string }[] = [
  { value: "all", label: "All" },
  { value: "active", label: "Active" },
  { value: "inactive", label: "Inactive" },
  { value: "low-stock", label: "Low stock" },
];

export default function App() {
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebounce(search.trim(), 250);
  const [filter, setFilter] = useState<ProductFilter>("all");
  const [page, setPage] = useState(1);
  const [revision, setRevision] = useState(0);
  const [inventory, setInventory] = useState<LoadState>({ status: "loading" });
  const [modal, setModal] = useState<Modal | null>(null);

  // biome-ignore lint/correctness/useExhaustiveDependencies: revision triggers a reload after mutations and retries.
  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    void Promise.all([
      listProducts(debouncedSearch, filter, page, signal),
      getSummary(signal),
      getDailySales(undefined, signal),
    ])
      .then(([products, summary, dailySales]) => {
        if (!signal.aborted)
          setInventory({ status: "ready", products, summary, dailySales });
      })
      .catch((error) => {
        if (!signal.aborted)
          setInventory({ status: "error", message: errorMessage(error) });
      });
    return () => controller.abort();
  }, [debouncedSearch, filter, page, revision]);

  function refresh() {
    setInventory({ status: "loading" });
    setRevision((value) => value + 1);
  }

  function close() {
    setModal(null);
  }

  function saveProductChange() {
    close();
    setPage(1);
    refresh();
  }

  function showOrder(order: Order) {
    setModal({ kind: "order", order });
  }

  const loading =
    inventory.status === "loading" || search.trim() !== debouncedSearch;
  const summary = inventory.status === "ready" ? inventory.summary : null;
  const dailySales = inventory.status === "ready" ? inventory.dailySales : null;
  const products =
    !loading && inventory.status === "ready" ? inventory.products : null;
  const pages = products
    ? Math.max(1, Math.ceil(products.total / products.limit))
    : 1;

  return (
    <>
      <header className="topbar">
        <div className="topbar-inner">
          <div className="brand">
            <span className="brand-mark" aria-hidden="true">
              S
            </span>{" "}
            StockFlow
          </div>
          <div className="toolbar">
            <button
              type="button"
              onClick={() => setModal({ kind: "find-order" })}
            >
              Find order
            </button>
            <button
              type="button"
              className="primary"
              onClick={() => setModal({ kind: "new-order" })}
            >
              Create order
            </button>
          </div>
        </div>
      </header>
      <main>
        <div className="page-heading">
          <h1>Inventory</h1>
          <button
            type="button"
            className="primary"
            onClick={() => setModal({ kind: "product" })}
          >
            New product
          </button>
        </div>
        <dl className="summary" aria-label="Inventory summary">
          <div>
            <dt>Total products</dt>
            <dd>{summary?.total_products ?? "—"}</dd>
          </div>
          <div>
            <dt>Active products</dt>
            <dd>{summary?.active_products ?? "—"}</dd>
          </div>
          <div>
            <dt>Total stock value</dt>
            <dd>{summary ? rupiah(summary.stock_value) : "—"}</dd>
          </div>
          <div>
            <dt>Low stock</dt>
            <dd>{summary?.low_stock_count ?? "—"}</dd>
          </div>
          <div>
            <dt>Daily sales</dt>
            <dd>{dailySales ? rupiah(dailySales.total_sales) : "—"}</dd>
            {dailySales && (
              <span className="summary-meta">
                {dailySales.order_count} order
                {dailySales.order_count === 1 ? "" : "s"} ·{" "}
                {dailySales.items_sold} sold
              </span>
            )}
          </div>
        </dl>
        <section className="panel" aria-label="Products">
          <div className="panel-toolbar">
            <label className="search">
              Search products
              <input
                type="search"
                placeholder="SKU or name"
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
              />
            </label>
            <fieldset className="filters" aria-label="Product filter">
              {filters.map((option) => (
                <button
                  key={option.value}
                  type="button"
                  aria-pressed={filter === option.value}
                  onClick={() => {
                    if (filter === option.value) return;
                    setInventory({ status: "loading" });
                    setFilter(option.value);
                    setPage(1);
                  }}
                >
                  {option.label}
                </button>
              ))}
            </fieldset>
          </div>
          {loading && (
            <div className="table-scroll" role="status" aria-label="Loading products">
              <table className="products-table">
                <thead>
                  <tr>
                    <th>SKU</th>
                    <th>Name</th>
                    <th>Price</th>
                    <th>Stock</th>
                    <th>Status</th>
                    <th>Last movement</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {skeletonRows.map((row) => (
                    <tr key={row}>
                      <td>
                        <span className="skeleton skeleton-mid" />
                      </td>
                      <td>
                        <span className="skeleton skeleton-wide" />
                      </td>
                      <td>
                        <span className="skeleton skeleton-mid" />
                      </td>
                      <td>
                        <span className="skeleton skeleton-short" />
                      </td>
                      <td>
                        <span className="skeleton skeleton-short" />
                      </td>
                      <td>
                        <span className="skeleton skeleton-short" />
                      </td>
                      <td>
                        <span className="skeleton skeleton-mid" />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          {!loading && inventory.status === "error" && (
            <div className="state">
              <p role="alert" className="error">
                {inventory.message}
              </p>
              <button type="button" onClick={refresh}>
                Retry
              </button>
            </div>
          )}
          {products &&
            (products.data.length === 0 ? (
              <p className="state" role="status">
                No products found.
              </p>
            ) : (
              <div className="table-scroll">
                <table className="products-table">
                  <thead>
                    <tr>
                      <th>SKU</th>
                      <th>Name</th>
                      <th>Price</th>
                      <th>Stock</th>
                      <th>Status</th>
                      <th>Last movement</th>
                      <th>Actions</th>
                    </tr>
                  </thead>
                  <tbody>
                    {products.data.map((product) => (
                      <tr key={product.id}>
                        <td className="sku">{product.sku}</td>
                        <td>{product.name}</td>
                        <td className="nowrap">{rupiah(product.price)}</td>
                        <td className={product.stock <= 10 ? "low-stock" : ""}>
                          {product.stock}
                        </td>
                        <td>
                          <span
                            className={`badge ${product.is_active ? "active" : ""}`}
                          >
                            {product.is_active ? "Active" : "Inactive"}
                          </span>
                        </td>
                        <td className="nowrap">
                          {product.last_movement_at ? (
                            <time
                              dateTime={product.last_movement_at}
                              title={dateTime(product.last_movement_at)}
                            >
                              {relativeTime(product.last_movement_at)}
                            </time>
                          ) : (
                            "—"
                          )}
                        </td>
                        <td>
                          <div className="row-actions">
                            <button
                              type="button"
                              aria-label={`Adjust stock for ${product.sku}`}
                              onClick={() =>
                                setModal({ kind: "stock", product })
                              }
                            >
                              Adjust
                            </button>
                            <button
                              type="button"
                              aria-label={`Stock history for ${product.sku}`}
                              onClick={() =>
                                setModal({ kind: "history", product })
                              }
                            >
                              History
                            </button>
                            <button
                              type="button"
                              aria-label={`Edit ${product.sku}`}
                              onClick={() =>
                                setModal({ kind: "product", product })
                              }
                            >
                              Edit
                            </button>
                            <button
                              type="button"
                              aria-label={`Delete ${product.sku}`}
                              onClick={() =>
                                setModal({ kind: "delete", product })
                              }
                            >
                              Delete
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            ))}
          {products && (pages > 1 || page > 1) && (
            <nav className="pagination" aria-label="Product pages">
              <button
                type="button"
                disabled={page === 1}
                onClick={() => {
                  setInventory({ status: "loading" });
                  setPage(page - 1);
                }}
              >
                Previous
              </button>
              <span>
                Page {page} of {pages}
              </span>
              <button
                type="button"
                disabled={page >= pages}
                onClick={() => {
                  setInventory({ status: "loading" });
                  setPage(page + 1);
                }}
              >
                Next
              </button>
            </nav>
          )}
        </section>
      </main>
      {modal?.kind === "product" && (
        <ProductEditor
          product={modal.product}
          onClose={close}
          onSaved={saveProductChange}
        />
      )}
      {modal?.kind === "stock" && (
        <StockDialog
          product={modal.product}
          onClose={close}
          onSaved={() => {
            close();
            refresh();
          }}
        />
      )}
      {modal?.kind === "history" && (
        <HistoryDialog product={modal.product} onClose={close} />
      )}
      {modal?.kind === "delete" && (
        <DeleteProductDialog
          product={modal.product}
          onClose={close}
          onSaved={saveProductChange}
        />
      )}
      {modal?.kind === "new-order" && (
        <CreateOrderDialog
          onClose={close}
          onCreated={(order) => {
            showOrder(order);
            refresh();
          }}
        />
      )}
      {modal?.kind === "find-order" && (
        <LookupOrderDialog onClose={close} onFound={showOrder} />
      )}
      {modal?.kind === "order" && (
        <OrderDetailsDialog
          order={modal.order}
          onClose={close}
          onCancelled={(order) => {
            showOrder(order);
            refresh();
          }}
        />
      )}
    </>
  );
}
