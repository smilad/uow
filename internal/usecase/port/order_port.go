package port

import (
	"context"

	"github.com/miladsoleymani/uow/internal/usecase/dto"
)

type OrderCommandService interface {
	Place(ctx context.Context, input dto.PlaceOrderInput) (*dto.OrderOutput, error)
}

type OrderQueryService interface {
	GetByID(ctx context.Context, id string) (*dto.OrderOutput, error)
}
