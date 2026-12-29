import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  ApiError,
  cancelOrder,
  createOrder,
  errorMessage,
  getOrder,
  listProductOptions,
} from "../utils/api";
import { Dialog } from "./Dialog";
import { dateTime, rupiah } from "../utils/format";
import type { Order, Product } from "../types/types";
import { useMutation } from "../hooks/useMutation";
import { parseInteger, validateOrder } from "../validation";

interface Line {
  id: number;
  sku: string;
  qty: string;
}

export function CreateOrderDialog({
  onClose,
  onCreated,
}: {
  onClose: () => void;
  onCreated: (order: Order) => void;
}) {
  const [customer, setCustomer] = useState("");
  const [lines, setLines] = useState<Line[]>([{ id: 0, sku: "", qty: "1" }]);
  const [nextId, setNextId] = useState(1);
  const [products, setProducts] = useState<Product[]>([]);
  const [optionsError, setOptionsError] = useState("");
  const [attempt, setAttempt] = useState(0);
  const { busy, error, setError, submit } = useMutation();
  const idempotencyKeyRef = useRef<{ payload: string; key: string } | null>(
    null,
  );

  // biome-ignore lint/correctness/useExhaustiveDependencies: attempt triggers a retry for the same product suggestions.
  useEffect(() => {
    const controller = new AbortController();
    listProductOptions(controller.signal)
      .then((products) => {
        if (!controller.signal.aborted) setProducts(products);
      })
      .catch((error) => {
        if (!controller.signal.aborted) setOptionsError(errorMessage(error));
      });
    return () => controller.abort();
  }, [attempt]);

  const failedSku =
    error instanceof ApiError && error.code === "INSUFFICIENT_STOCK"
      ? error.sku
      : null;

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const result = validateOrder(customer, lines);
    if (result.error) {
      setError(new Error(result.error));
      return;
    }
    const input = result.input;
    const payload = JSON.stringify(input);
    if (idempotencyKeyRef.current?.payload !== payload) {
      idempotencyKeyRef.current = {
        payload,
        key:
          typeof crypto.randomUUID === "function"
            ? crypto.randomUUID()
            : `${Date.now()}-${Math.random()}`,
      };
    }
    const key = idempotencyKeyRef.current.key;
    void submit(async () => onCreated(await createOrder(input, key)));
  }

  function changeLine(id: number, key: "sku" | "qty", value: string) {
    setLines(
      lines.map((line) => (line.id === id ? { ...line, [key]: value } : line)),
    );
  }

  return (
    <Dialog title="Create sales order" busy={busy} onClose={onClose}>
      <form className="form" onSubmit={save} noValidate>
        <label>
          Customer{" "}
          <input
            value={customer}
            onChange={(e) => setCustomer(e.target.value)}
            required
          />
        </label>
        <datalist id="order-products">
          {products.map((product) => (
            <option key={product.id} value={product.sku}>
              {product.name}
            </option>
          ))}
        </datalist>
        {optionsError && (
          <div className="state">
            <p role="alert">
              Product suggestions are unavailable. {optionsError}
            </p>
            <button
              type="button"
              onClick={() => {
                setOptionsError("");
                setAttempt(attempt + 1);
              }}
            >
              Retry suggestions
            </button>
          </div>
        )}
        {lines.map((line, index) => {
          const failed = Boolean(failedSku && failedSku === line.sku.trim());
          return (
            <div
              className={failed ? "order-line failed-line" : "order-line"}
              key={line.id}
            >
              <label>
                SKU
                <input
                  list="order-products"
                  aria-label={`Item ${index + 1} SKU`}
                  aria-invalid={failed}
                  value={line.sku}
                  onChange={(e) => changeLine(line.id, "sku", e.target.value)}
                  required
                />
              </label>
              <label>
                Quantity
                <input
                  inputMode="numeric"
                  aria-label={`Item ${index + 1} quantity`}
                  aria-invalid={failed}
                  value={line.qty}
                  onChange={(e) => changeLine(line.id, "qty", e.target.value)}
                  required
                />
              </label>
              <button
                type="button"
                disabled={lines.length === 1 || busy}
                aria-label={`Remove item ${index + 1}`}
                onClick={() =>
                  setLines(lines.filter((other) => other.id !== line.id))
                }
              >
                Remove
              </button>
            </div>
          );
        })}
        <div>
          <button
            type="button"
            disabled={busy}
            onClick={() => {
              setLines([...lines, { id: nextId, sku: "", qty: "1" }]);
              setNextId(nextId + 1);
            }}
          >
            Add item
          </button>
        </div>
        {error && (
          <p className="error" role="alert">
            {errorMessage(error)}
          </p>
        )}
        <div className="form-actions">
          <button type="button" onClick={onClose} disabled={busy}>
            Close
          </button>
          <button type="submit" className="primary" disabled={busy}>
            {busy ? "Creating…" : "Create order"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}

export function LookupOrderDialog({
  onClose,
  onFound,
}: {
  onClose: () => void;
  onFound: (order: Order) => void;
}) {
  const [value, setValue] = useState("");
  const { busy, error, setError, submit } = useMutation();

  function lookup(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const id = parseInteger(value, 1);
    if (id === null) {
      setError(new Error("Enter a positive whole order ID."));
      return;
    }
    void submit(async () => onFound(await getOrder(id)));
  }

  return (
    <Dialog title="Find an order" busy={busy} onClose={onClose}>
      <form className="form" onSubmit={lookup} noValidate>
        <label>
          Order ID{" "}
          <input
            inputMode="numeric"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            required
          />
        </label>
        {error && (
          <p className="error" role="alert">
            {errorMessage(error)}
          </p>
        )}
        <div className="form-actions">
          <button type="submit" className="primary" disabled={busy}>
            {busy ? "Opening…" : "Open order"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}

export function OrderDetailsDialog({
  order,
  onClose,
  onCancelled,
}: {
  order: Order;
  onClose: () => void;
  onCancelled: (order: Order) => void;
}) {
  const { busy, error, setError, submit } = useMutation();
  const [confirming, setConfirming] = useState(false);

  return (
    <Dialog title={`Order #${order.id}`} busy={busy} onClose={onClose}>
      <p>
        {order.customer} · {dateTime(order.created_at)}
      </p>
      <p>
        <span className={order.status === "CREATED" ? "badge active" : "badge"}>
          {order.status}
        </span>
      </p>
      {order.cancelled_at && (
        <p className="muted">
          Cancelled {dateTime(order.cancelled_at)}. Stock restored.
        </p>
      )}
      <div className="table-scroll">
        <table>
          <thead>
            <tr>
              <th>SKU</th>
              <th>Qty</th>
              <th>Unit price</th>
            </tr>
          </thead>
          <tbody>
            {order.items.map((item) => (
              <tr key={item.sku}>
                <td>{item.sku}</td>
                <td>{item.qty}</td>
                <td>{rupiah(item.unit_price)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="order-total">
        Total <strong>{rupiah(order.total)}</strong>
      </p>
      {error && (
        <p className="error" role="alert">
          {errorMessage(error)}
        </p>
      )}
      {order.status === "CANCELLED" ? (
        <div className="form-actions">
          <button type="button" className="primary" onClick={onClose}>
            Back to products
          </button>
        </div>
      ) : confirming ? (
        <>
          <p>Cancel this order and restore its stock?</p>
          <div className="form-actions">
            <button
              type="button"
              disabled={busy}
              onClick={() => {
                setConfirming(false);
                setError(null);
              }}
            >
              Keep order
            </button>
            <button
              type="button"
              className="danger"
              disabled={busy}
              onClick={() =>
                void submit(async () => {
                  onCancelled(await cancelOrder(order.id));
                  setConfirming(false);
                })
              }
            >
              {busy ? "Cancelling…" : "Confirm cancellation"}
            </button>
          </div>
        </>
      ) : (
        <div className="form-actions">
          <button type="button" onClick={() => setConfirming(true)}>
            Cancel order
          </button>
        </div>
      )}
    </Dialog>
  );
}
