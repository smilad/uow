package service

import (
	"context"

	"github.com/miladsoleymani/uow/internal/domain/entity"
	"github.com/miladsoleymani/uow/internal/domain/valueobject"
	portrepo "github.com/miladsoleymani/uow/internal/port/repository"
	"github.com/miladsoleymani/uow/internal/usecase/dto"
)

type UserCommandService struct {
	userRepo portrepo.UserRepository
}

func NewUserCommandService(userRepo portrepo.UserRepository) *UserCommandService {
	return &UserCommandService{userRepo: userRepo}
}

func (s *UserCommandService) Create(ctx context.Context, input dto.CreateUserInput) (*dto.UserOutput, error) {
	email, err := valueobject.NewEmail(input.Email)
	if err != nil {
		return nil, err
	}
	user := entity.NewUser(input.ID, input.Name, email)
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, err
	}
	return toUserOutput(user), nil
}

func toUserOutput(u *entity.User) *dto.UserOutput {
	return &dto.UserOutput{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email.String(),
		CreatedAt: u.CreatedAt.String(),
	}
}
