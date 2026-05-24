package port

import (
	"context"

	"github.com/miladsoleymani/uow/internal/usecase/dto"
)

type UserCommandService interface {
	Create(ctx context.Context, input dto.CreateUserInput) (*dto.UserOutput, error)
}

type UserQueryService interface {
	GetByID(ctx context.Context, id string) (*dto.UserOutput, error)
}
