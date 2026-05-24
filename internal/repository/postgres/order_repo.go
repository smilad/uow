package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/miladsoleymani/uow/internal/domain/entity"
	"github.com/miladsoleymani/uow/internal/model"
)

type OrderRepository struct{ q querier }

func NewOrderRepository(q querier) *OrderRepository { return &OrderRepository{q: q} }

func (r *OrderRepository) Save(ctx context.Context, order *entity.Order) error {
	om, items := orderEntityToModel(order)
	_, err := r.q.Exec(ctx,
		`INSERT INTO orders (id, user_id, total_amount, currency, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status`,
		om.ID, om.UserID, om.TotalAmount, om.Currency, om.Status, om.CreatedAt,
	)
	if err != nil {
		return err
	}
	for _, it := range items {
		_, err := r.q.Exec(ctx,
			`INSERT INTO order_items (id, order_id, product_id, name, quantity, price, currency)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (id) DO NOTHING`,
			it.ID, it.OrderID, it.ProductID, it.Name, it.Quantity, it.Price, it.Currency,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *OrderRepository) FindByID(ctx context.Context, id string) (*entity.Order, error) {
	row := r.q.QueryRow(ctx,
		`SELECT id, user_id, total_amount, currency, status, created_at
		 FROM orders WHERE id = $1`, id)
	om, err := scanOrderRow(row)
	if err != nil {
		return nil, err
	}
	items, err := r.loadItems(ctx, om.ID)
	if err != nil {
		return nil, err
	}
	return orderModelToEntity(om, items), nil
}

func (r *OrderRepository) FindByUserID(ctx context.Context, userID string) ([]*entity.Order, error) {
	rows, err := r.q.Query(ctx,
		`SELECT id, user_id, total_amount, currency, status, created_at
		 FROM orders WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		om, err := scanOrderRow(rows)
		if err != nil {
			return nil, err
		}
		items, err := r.loadItems(ctx, om.ID)
		if err != nil {
			return nil, err
		}
		orders = append(orders, orderModelToEntity(om, items))
	}
	return orders, rows.Err()
}

func (r *OrderRepository) loadItems(ctx context.Context, orderID string) ([]model.OrderItemModel, error) {
	rows, err := r.q.Query(ctx,
		`SELECT id, order_id, product_id, name, quantity, price, currency
		 FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.OrderItemModel
	for rows.Next() {
		var it model.OrderItemModel
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.Name, &it.Quantity, &it.Price, &it.Currency); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func scanOrderRow(row interface {
	Scan(dest ...any) error
}) (model.OrderModel, error) {
	var m model.OrderModel
	if err := row.Scan(&m.ID, &m.UserID, &m.TotalAmount, &m.Currency, &m.Status, &m.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return m, fmt.Errorf("order not found")
		}
		return m, err
	}
	return m, nil
}
