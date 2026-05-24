package inmem

import (
	"context"
	"errors"
	"sync"

	"github.com/miladsoleymani/uow/internal/domain/entity"
)

type UserRepository struct {
	mu    sync.RWMutex
	store map[string]*entity.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{store: make(map[string]*entity.User)}
}

func (r *UserRepository) Save(_ context.Context, user *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[user.ID] = user
	return nil
}

func (r *UserRepository) FindByID(_ context.Context, id string) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.store[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return u, nil
}

func (r *UserRepository) FindByEmail(_ context.Context, email string) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.store {
		if u.Email.String() == email {
			return u, nil
		}
	}
	return nil, errors.New("user not found")
}
