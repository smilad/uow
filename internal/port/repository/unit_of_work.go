package repository

import "context"

// Repositories bundles all repo ports inside a unit-of-work boundary.
type Repositories interface {
	Users() UserRepository
	Orders() OrderRepository
}

// UnitOfWork runs fn inside a single atomic boundary.
// Commits on nil return, rolls back on any error.
type UnitOfWork interface {
	Do(ctx context.Context, fn func(repos Repositories) error) error
}
