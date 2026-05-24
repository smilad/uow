package model

import "time"

// OrderModel is the persistence representation — separate from domain entity.
type OrderModel struct {
	ID          string    `db:"id"`
	UserID      string    `db:"user_id"`
	TotalAmount int64     `db:"total_amount"`
	Currency    string    `db:"currency"`
	Status      string    `db:"status"`
	CreatedAt   time.Time `db:"created_at"`
}

type OrderItemModel struct {
	ID        string `db:"id"`
	OrderID   string `db:"order_id"`
	ProductID string `db:"product_id"`
	Name      string `db:"name"`
	Quantity  int    `db:"quantity"`
	Price     int64  `db:"price"`
	Currency  string `db:"currency"`
}
