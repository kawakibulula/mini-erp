import type {
  DailySalesReport,
  Movement,
  Order,
  OrderInput,
  Product,
  ProductFilter,
  ProductInput,
  ProductPage,
  ProductSummary,
  StockInput,
} from "../types/types";

export class ApiError extends Error {
  readonly code?: string;
  readonly sku?: string;
  readonly available?: number;

  constructor(
    message: string,
    code?: string,
    sku?: string,
    available?: number,
  ) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.sku = sku;
    this.available = available;
  }
}

async function send(path: string, options?: RequestInit): Promise<Response> {
  const response = await fetch(`/api${path}`, options);
  if (!response.ok) {
    const payload: unknown = await response.json().catch(() => null);
    const fallback = `Request failed (HTTP ${response.status}).`;
    if (typeof payload === "object" && payload && "error" in payload) {
      const detail = payload.error;
      if (typeof detail === "object" && detail) {
        throw new ApiError(
          "message" in detail && typeof detail.message === "string"
            ? detail.message
            : fallback,
          "code" in detail && typeof detail.code === "string"
            ? detail.code
            : undefined,
          "sku" in detail && typeof detail.sku === "string"
            ? detail.sku
            : undefined,
          "available" in detail && typeof detail.available === "number"
            ? detail.available
            : undefined,
        );
      }
    }
    throw new ApiError(fallback);
  }
  return response;
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await send(path, options);
  return response.json() as Promise<T>;
}

function json(method: string, body: unknown): RequestInit {
  return {
    method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
}

export function listProducts(
  search: string,
  filter: ProductFilter,
  page: number,
  signal?: AbortSignal,
  limit = 20,
) {
  const params = new URLSearchParams({
    search,
    filter,
    page: String(page),
    limit: String(limit),
  });
  return request<ProductPage>(`/products?${params}`, { signal });
}

export async function listProductOptions(signal: AbortSignal) {
  const products: Product[] = [];
  for (let page = 1; ; page++) {
    const result = await listProducts("", "all", page, signal, 100);
    products.push(...result.data);
    if (
      result.data.length < result.limit ||
      page * result.limit >= result.total
    ) {
      return products;
    }
  }
}

export const getSummary = (signal?: AbortSignal) =>
  request<ProductSummary>("/products/summary", { signal });
export const saveProduct = (data: ProductInput, id?: number) =>
  id === undefined
    ? request<Product>("/products", json("POST", data))
    : request<Product>(`/products/${id}`, json("PUT", data));
export const deleteProduct = (id: number) =>
  send(`/products/${id}`, { method: "DELETE" });
export const adjustStock = (id: number, data: StockInput) =>
  request<Movement>(`/products/${id}/stock`, json("POST", data));
export const getMovements = (id: number, signal: AbortSignal) =>
  request<{ data: Movement[] }>(`/products/${id}/movements`, { signal });
export const createOrder = (data: OrderInput, idempotencyKey?: string) => {
  const init = json("POST", data);
  if (idempotencyKey) {
    init.headers = { ...init.headers, "Idempotency-Key": idempotencyKey };
  }
  return request<Order>("/orders", init);
};
export const getOrder = (id: number, signal?: AbortSignal) =>
  request<Order>(`/orders/${id}`, { signal });
export const cancelOrder = (id: number) =>
  request<Order>(`/orders/${id}/cancel`, { method: "POST" });
export const getDailySales = (date?: string, signal?: AbortSignal) => {
  const query = date ? `?${new URLSearchParams({ date })}` : "";
  return request<DailySalesReport>(`/reports/daily-sales${query}`, { signal });
};

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError && error.code === "INSUFFICIENT_STOCK") {
    return error.sku
      ? `${error.sku} has only ${error.available ?? 0} available.`
      : `Only ${error.available ?? 0} units are available.`;
  }
  return error instanceof Error
    ? error.message
    : "The request could not be completed.";
}
