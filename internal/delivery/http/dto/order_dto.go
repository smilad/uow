package dto

type OrderItemRequest struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	Price     int64  `json:"price"`
	Currency  string `json:"currency"`
}

type PlaceOrderRequest struct {
	ID     string             `json:"id"`
	UserID string             `json:"user_id"`
	Items  []OrderItemRequest `json:"items"`
}

type OrderResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	TotalAmount int64  `json:"total_amount"`
	Currency    string `json:"currency"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}
