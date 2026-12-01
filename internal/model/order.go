package model

import "time"

type Order struct {
    ID        int64      	`json:"id"`
    UserID    int64     	`json:"user_id"`
    Status    string     	`json:"status"`
    Subtotal  int64      	`json:"subtotal"`
    Total     int64      	`json:"total"`
    Items     []OrderItem 	`json:"items"`
    CreatedAt time.Time  	`json:"created_at"`
    UpdatedAt time.Time  	`json:"updated_at"`
}

type OrderItem struct {
    ID          int64  `json:"id"`
    OrderID     int64  `json:"order_id"`
    ProductID   *int64 `json:"product_id"`
    ProductName string `json:"product_name"`
    UnitPrice   int64  `json:"unit_price"`
    Quantity    int    `json:"quantity"`
    Subtotal    int64  `json:"subtotal"`
}