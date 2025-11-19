package models

import "time"

type Stock struct {
	StockID       int64     `json:"stock_id"`
	StockName     string    `json:"stock_name"`
	StockPrice    float64   `json:"stock_price"`
	StockQuantity int64     `json:"stock_quantity"`
	Company       string    `json:"company"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
