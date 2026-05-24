package service

import (
	"context"

	portrepo "github.com/miladsoleymani/uow/internal/port/repository"
	"github.com/miladsoleymani/uow/internal/usecase/dto"
)

type UserQueryService struct {
	userRepo portrepo.UserRepository
}

func NewUserQueryService(userRepo portrepo.UserRepository) *UserQueryService {
	return &UserQueryService{userRepo: userRepo}
}

func (s *UserQueryService) GetByID(ctx context.Context, id string) (*dto.UserOutput, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toUserOutput(user), nil
}
