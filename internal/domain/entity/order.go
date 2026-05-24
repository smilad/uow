package entity

import (
	"errors"
	"time"

	"github.com/miladsoleymani/uow/internal/domain/event"
	"github.com/miladsoleymani/uow/internal/domain/valueobject"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type OrderItem struct {
	ProductID string
	Name      string
	Quantity  int
	Price     valueobject.Money
}

type Order struct {
	ID          string
	UserID      string
	Items       []OrderItem
	TotalAmount valueobject.Money
	Status      OrderStatus
	CreatedAt   time.Time
	events      []event.DomainEvent
}

func NewOrder(id, userID string, items []OrderItem) (*Order, error) {
	if len(items) == 0 {
		return nil, errors.New("order must have at least one item")
	}
	total := valueobject.Money{Currency: items[0].Price.Currency}
	for _, item := range items {
		subtotal := valueobject.Money{Amount: item.Price.Amount * int64(item.Quantity), Currency: item.Price.Currency}
		var err error
		total, err = total.Add(subtotal)
		if err != nil {
			return nil, err
		}
	}
	o := &Order{
		ID:          id,
		UserID:      userID,
		Items:       items,
		TotalAmount: total,
		Status:      OrderStatusPending,
		CreatedAt:   time.Now(),
	}
	o.record(event.OrderPlaced{
		OrderID: id, UserID: userID,
		TotalAmount: total.Amount, Currency: total.Currency,
		At: o.CreatedAt,
	})
	return o, nil
}

func (o *Order) Confirm() error {
	if o.Status != OrderStatusPending {
		return errors.New("only pending orders can be confirmed")
	}
	o.Status = OrderStatusConfirmed
	return nil
}

// ReconstituteOrder rebuilds an Order from persistence without firing domain events.
func ReconstituteOrder(id, userID string, items []OrderItem, total valueobject.Money, status OrderStatus, createdAt time.Time) *Order {
	return &Order{ID: id, UserID: userID, Items: items, TotalAmount: total, Status: status, CreatedAt: createdAt}
}

func (o *Order) DomainEvents() []event.DomainEvent { return o.events }
func (o *Order) ClearEvents()                       { o.events = nil }
func (o *Order) record(e event.DomainEvent)         { o.events = append(o.events, e) }
