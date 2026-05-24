package event

import "time"

type OrderPlaced struct {
	OrderID     string
	UserID      string
	TotalAmount int64
	Currency    string
	At          time.Time
}

func (e OrderPlaced) EventName() string     { return "order.placed" }
func (e OrderPlaced) OccurredAt() time.Time { return e.At }
