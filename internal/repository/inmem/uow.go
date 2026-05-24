package inmem

import (
	"context"

	portrepo "github.com/miladsoleymani/uow/internal/port/repository"
)

type UoW struct {
	users  *UserRepository
	orders *OrderRepository
}

func NewUoW(users *UserRepository, orders *OrderRepository) *UoW {
	return &UoW{users: users, orders: orders}
}

func (u *UoW) Do(ctx context.Context, fn func(portrepo.Repositories) error) error {
	return fn(&boundRepos{users: u.users, orders: u.orders})
}

type boundRepos struct {
	users  *UserRepository
	orders *OrderRepository
}

func (r *boundRepos) Users() portrepo.UserRepository   { return r.users }
func (r *boundRepos) Orders() portrepo.OrderRepository { return r.orders }
