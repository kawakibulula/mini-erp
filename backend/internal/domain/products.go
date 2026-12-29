package domain

import "time"

type Product struct {
	ID             int32      `json:"id"`
	SKU            string     `json:"sku"`
	Name           string     `json:"name"`
	Price          int32      `json:"price"`
	Stock          int32      `json:"stock"`
	Active         bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	LastMovementAt *time.Time `json:"last_movement_at"`
}

type ProductInput struct {
	SKU    string `json:"sku"`
	Name   string `json:"name"`
	Price  *int32 `json:"price"`
	Active *bool  `json:"is_active"`
}

type ProductQuery struct {
	Search string
	Filter string
	Page   int
	Limit  int
}

type ProductPage struct {
	Data  []Product `json:"data"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
	Total int64     `json:"total"`
}

type ProductSummary struct {
	Products   int64  `json:"total_products"`
	Active     int64  `json:"active_products"`
	StockValue string `json:"stock_value"`
	LowStock   int64  `json:"low_stock_count"`
}
