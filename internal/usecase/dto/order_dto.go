package dto

type OrderItemInput struct {
	ProductID string
	Name      string
	Quantity  int
	Price     int64
	Currency  string
}

type PlaceOrderInput struct {
	ID     string
	UserID string
	Items  []OrderItemInput
}

type OrderOutput struct {
	ID          string
	UserID      string
	TotalAmount int64
	Currency    string
	Status      string
	CreatedAt   string
}
