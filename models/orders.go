package models

import "time"

type OrderRequest struct {
	Pair     string  `json:"pair"`
	Side     string  `json:"side"`
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
	UserID   int     `json:"user_id"`
}
type Order struct {
	ID             int64     `json:"id"`
	UserID         int       `json:"user_id"`
	Pair           string    `json:"pair,omitempty"`
	Side           string    `json:"side,omitempty"`
	Price          float64   `json:"price,omitempty"`
	Quantity       float64   `json:"quantity,omitempty"`
	FilledQuantity float64   `json:"filled_quantity"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"createdat"`
}

type OrderResponse struct {
	OrderDetails Order  `json:"order_details,omitempty"`
	Status       string `json:"status"`
	Msg          string `json:"msg"`
}

type Depth struct {
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
}

type DepthResp struct {
	Status string  `json:"status"`
	Msg    string  `json:"msg"`
	Buy    []Depth `json:"buy,omitempty"`
	Sell   []Depth `json:"sell,omitempty"`
}

type UserOrdersResponse struct {
	Orders []Order `json:"orders,omitempty"`
	Status string  `json:"status"`
	Msg    string  `json:"msg"`
}
