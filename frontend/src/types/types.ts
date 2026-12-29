export interface Product {
  id: number;
  sku: string;
  name: string;
  price: number;
  stock: number;
  is_active: boolean;
  created_at: string;
  last_movement_at: string | null;
}

export type ProductFilter = "all" | "active" | "inactive" | "low-stock";
export type ProductInput = Pick<
  Product,
  "sku" | "name" | "price" | "is_active"
>;

export interface ProductPage {
  data: Product[];
  page: number;
  limit: number;
  total: number;
}

export interface ProductSummary {
  total_products: number;
  active_products: number;
  stock_value: string;
  low_stock_count: number;
}

export interface StockInput {
  type: "in" | "out";
  qty: number;
  note: string;
}

export interface Movement extends Omit<StockInput, "note"> {
  id: number;
  product_id: number;
  note: string | null;
  created_at: string;
}

export interface OrderItemInput {
  sku: string;
  qty: number;
}

export interface OrderInput {
  customer: string;
  items: OrderItemInput[];
}

export interface Order {
  id: number;
  customer: string;
  status: "CREATED" | "CANCELLED";
  total: number;
  created_at: string;
  cancelled_at: string | null;
  items: (OrderItemInput & { unit_price: number })[];
}

export interface DailySalesReport {
  date: string;
  order_count: number;
  items_sold: number;
  total_sales: string;
}
