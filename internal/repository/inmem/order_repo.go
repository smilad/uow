package inmem

import (
	"context"
	"errors"
	"sync"

	"github.com/miladsoleymani/uow/internal/domain/entity"
)

type OrderRepository struct {
	mu    sync.RWMutex
	store map[string]*entity.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{store: make(map[string]*entity.Order)}
}

func (r *OrderRepository) Save(_ context.Context, order *entity.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[order.ID] = order
	return nil
}

func (r *OrderRepository) FindByID(_ context.Context, id string) (*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.store[id]
	if !ok {
		return nil, errors.New("order not found")
	}
	return o, nil
}

func (r *OrderRepository) FindByUserID(_ context.Context, userID string) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var orders []*entity.Order
	for _, o := range r.store {
		if o.UserID == userID {
			orders = append(orders, o)
		}
	}
	return orders, nil
}
