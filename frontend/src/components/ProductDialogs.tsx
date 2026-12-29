import { useEffect, useState, type FormEvent } from "react";
import {
  adjustStock,
  deleteProduct,
  errorMessage,
  getMovements,
  saveProduct,
} from "../utils/api";
import { Dialog } from "./Dialog";
import { dateTime } from "../utils/format";
import type { Movement, Product, StockInput } from "../types/types";
import { useMutation } from "../hooks/useMutation";
import { parseInteger } from "../validation";

interface ProductDialogProps {
  product: Product;
  onClose: () => void;
  onSaved: () => void;
}

export function StockDialog({ product, onClose, onSaved }: ProductDialogProps) {
  const { busy, error, setError, submit } = useMutation();
  const [direction, setDirection] = useState<StockInput["type"]>("in");
  const [quantity, setQuantity] = useState("");
  const [note, setNote] = useState("");

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const qty = parseInteger(quantity, 1);
    if (qty === null) {
      setError(new Error("Quantity must be a positive whole number."));
      return;
    }
    void submit(async () => {
      await adjustStock(product.id, {
        type: direction,
        qty,
        note: note.trim(),
      });
      onSaved();
    });
  }

  return (
    <Dialog title="Adjust stock" busy={busy} onClose={onClose}>
      <p className="muted">
        {product.sku} · {product.name} · {product.stock} in stock
      </p>
      <form className="form" onSubmit={save} noValidate>
        <label>
          Direction
          <select
            value={direction}
            onChange={(e) =>
              setDirection(e.target.value === "out" ? "out" : "in")
            }
          >
            <option value="in">Stock in</option>
            <option value="out">Stock out</option>
          </select>
        </label>
        <label>
          Quantity
          <input
            inputMode="numeric"
            value={quantity}
            onChange={(e) => setQuantity(e.target.value)}
            required
          />
        </label>
        <label>
          Note{" "}
          <textarea
            value={note}
            onChange={(e) => setNote(e.target.value)}
            rows={2}
          />
        </label>
        {error && (
          <p className="error" role="alert">
            {errorMessage(error)}
          </p>
        )}
        <div className="form-actions">
          <button type="button" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={busy}>
            {busy ? "Saving…" : "Save adjustment"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}

export function ProductEditor({
  product,
  onClose,
  onSaved,
}: Omit<ProductDialogProps, "product"> & {
  product?: Product;
}) {
  const [sku, setSKU] = useState(product?.sku ?? "");
  const [name, setName] = useState(product?.name ?? "");
  const [price, setPrice] = useState(product ? String(product.price) : "");
  const [active, setActive] = useState(product?.is_active ?? true);
  const { busy, error, setError, submit } = useMutation();

  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const parsed = parseInteger(price, 0);
    if (!sku.trim() || !name.trim() || parsed === null) {
      setError(
        new Error("Enter a SKU, a name, and a non-negative whole price."),
      );
      return;
    }
    void submit(async () => {
      await saveProduct(
        {
          sku: sku.trim(),
          name: name.trim(),
          price: parsed,
          is_active: active,
        },
        product?.id,
      );
      onSaved();
    });
  }

  return (
    <Dialog
      title={product ? "Edit product" : "New product"}
      busy={busy}
      onClose={onClose}
    >
      <form className="form" onSubmit={save} noValidate>
        <label>
          SKU{" "}
          <input
            value={sku}
            onChange={(e) => setSKU(e.target.value)}
            required
          />
        </label>
        <label>
          Name{" "}
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
          />
        </label>
        <label>
          Price (IDR)
          <input
            inputMode="numeric"
            value={price}
            onChange={(e) => setPrice(e.target.value)}
            required
          />
        </label>
        <label className="checkbox">
          <input
            type="checkbox"
            checked={active}
            onChange={(e) => setActive(e.target.checked)}
          />{" "}
          Active
        </label>
        {error && (
          <p className="error" role="alert">
            {errorMessage(error)}
          </p>
        )}
        <div className="form-actions">
          <button type="button" onClick={onClose} disabled={busy}>
            Cancel
          </button>
          <button type="submit" className="primary" disabled={busy}>
            {busy ? "Saving…" : "Save product"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}

export function DeleteProductDialog({
  product,
  onClose,
  onSaved,
}: ProductDialogProps) {
  const { busy, error, submit } = useMutation();
  return (
    <Dialog title="Delete product" busy={busy} onClose={onClose}>
      <p>
        Delete {product.name} ({product.sku})?
      </p>
      {error && (
        <p className="error" role="alert">
          {errorMessage(error)}
        </p>
      )}
      <div className="form-actions">
        <button type="button" onClick={onClose} disabled={busy}>
          Keep product
        </button>
        <button
          type="button"
          className="danger"
          disabled={busy}
          onClick={() =>
            void submit(async () => {
              await deleteProduct(product.id);
              onSaved();
            })
          }
        >
          {busy ? "Deleting…" : "Delete product"}
        </button>
      </div>
    </Dialog>
  );
}

export function HistoryDialog({
  product,
  onClose,
}: Omit<ProductDialogProps, "onSaved">) {
  const [movements, setMovements] = useState<Movement[] | null>(null);
  const [error, setError] = useState("");
  const [attempt, retry] = useState(0);
  // biome-ignore lint/correctness/useExhaustiveDependencies: attempt triggers a retry for the same product.
  useEffect(() => {
    const controller = new AbortController();
    getMovements(product.id, controller.signal)
      .then((result) => {
        if (!controller.signal.aborted) setMovements(result.data);
      })
      .catch((error) => {
        if (!controller.signal.aborted) setError(errorMessage(error));
      });
    return () => controller.abort();
  }, [product.id, attempt]);

  return (
    <Dialog title="Stock history" onClose={onClose}>
      <p className="muted">
        {product.sku} · {product.name}
      </p>
      {error ? (
        <div className="state">
          <p className="error" role="alert">
            {error}
          </p>
          <button
            type="button"
            onClick={() => {
              setError("");
              retry(attempt + 1);
            }}
          >
            Retry
          </button>
        </div>
      ) : movements === null ? (
        <p role="status">Loading movements…</p>
      ) : movements.length === 0 ? (
        <p>No stock movements yet.</p>
      ) : (
        <div className="table-scroll">
          <table>
            <thead>
              <tr>
                <th>When</th>
                <th>Quantity</th>
                <th>Note</th>
              </tr>
            </thead>
            <tbody>
              {movements.map((m) => (
                <tr key={m.id}>
                  <td>{dateTime(m.created_at)}</td>
                  <td>
                    {m.type === "in" ? "+" : "−"}
                    {m.qty}
                  </td>
                  <td>{m.note || "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Dialog>
  );
}
