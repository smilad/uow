package service

import (
	"context"

	"github.com/miladsoleymani/uow/internal/domain/entity"
	"github.com/miladsoleymani/uow/internal/domain/valueobject"
	portrepo "github.com/miladsoleymani/uow/internal/port/repository"
	"github.com/miladsoleymani/uow/internal/usecase/dto"
)

type OrderCommandService struct {
	uow portrepo.UnitOfWork
}

func NewOrderCommandService(uow portrepo.UnitOfWork) *OrderCommandService {
	return &OrderCommandService{uow: uow}
}

func (s *OrderCommandService) Place(ctx context.Context, input dto.PlaceOrderInput) (*dto.OrderOutput, error) {
	var items []entity.OrderItem
	for _, i := range input.Items {
		price, err := valueobject.NewMoney(i.Price, i.Currency)
		if err != nil {
			return nil, err
		}
		items = append(items, entity.OrderItem{
			ProductID: i.ProductID,
			Name:      i.Name,
			Quantity:  i.Quantity,
			Price:     price,
		})
	}

	order, err := entity.NewOrder(input.ID, input.UserID, items)
	if err != nil {
		return nil, err
	}

	if err := s.uow.Do(ctx, func(repos portrepo.Repositories) error {
		if _, err := repos.Users().FindByID(ctx, input.UserID); err != nil {
			return err
		}
		return repos.Orders().Save(ctx, order)
	}); err != nil {
		return nil, err
	}

	return toOrderOutput(order), nil
}

func toOrderOutput(o *entity.Order) *dto.OrderOutput {
	return &dto.OrderOutput{
		ID:          o.ID,
		UserID:      o.UserID,
		TotalAmount: o.TotalAmount.Amount,
		Currency:    o.TotalAmount.Currency,
		Status:      string(o.Status),
		CreatedAt:   o.CreatedAt.String(),
	}
}
