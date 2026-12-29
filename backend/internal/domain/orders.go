package domain

import "time"

type OrderItemInput struct {
	SKU string `json:"sku"`
	Qty int32  `json:"qty"`
}

type OrderItem struct {
	SKU       string `json:"sku"`
	Qty       int32  `json:"qty"`
	UnitPrice int32  `json:"unit_price"`
}

type Order struct {
	ID          int32       `json:"id"`
	Customer    string      `json:"customer"`
	Status      string      `json:"status"`
	Total       int64       `json:"total"`
	CreatedAt   time.Time   `json:"created_at"`
	CancelledAt *time.Time  `json:"cancelled_at"`
	Items       []OrderItem `json:"items"`
}

type OrderInput struct {
	Customer string           `json:"customer"`
	Items    []OrderItemInput `json:"items"`
}

type DailySalesReport struct {
	Date       string `json:"date"`
	OrderCount int64  `json:"order_count"`
	ItemsSold  int64  `json:"items_sold"`
	TotalSales string `json:"total_sales"`
}
