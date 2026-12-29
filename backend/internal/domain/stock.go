package domain

import "time"

type Movement struct {
	ID        int32     `json:"id"`
	ProductID int32     `json:"product_id"`
	Type      string    `json:"type"`
	Qty       int32     `json:"qty"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

type StockProduct struct {
	ID    int32
	SKU   string
	Price int32
	Stock int32
}

type StockInput struct {
	Type string `json:"type"`
	Qty  int32  `json:"qty"`
	Note string `json:"note"`
}
