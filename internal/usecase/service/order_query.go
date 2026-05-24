package service

import (
	"context"

	portrepo "github.com/miladsoleymani/uow/internal/port/repository"
	"github.com/miladsoleymani/uow/internal/usecase/dto"
)

type OrderQueryService struct {
	orderRepo portrepo.OrderRepository
}

func NewOrderQueryService(orderRepo portrepo.OrderRepository) *OrderQueryService {
	return &OrderQueryService{orderRepo: orderRepo}
}

func (s *OrderQueryService) GetByID(ctx context.Context, id string) (*dto.OrderOutput, error) {
	order, err := s.orderRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toOrderOutput(order), nil
}
