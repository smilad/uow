package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/miladsoleymani/uow/internal/domain/entity"
	"github.com/miladsoleymani/uow/internal/model"
)

type UserRepository struct{ q querier }

func NewUserRepository(q querier) *UserRepository { return &UserRepository{q: q} }

func (r *UserRepository) Save(ctx context.Context, user *entity.User) error {
	m := userEntityToModel(user)
	_, err := r.q.Exec(ctx,
		`INSERT INTO users (id, name, email, created_at)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`,
		m.ID, m.Name, m.Email, m.CreatedAt,
	)
	return err
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*entity.User, error) {
	row := r.q.QueryRow(ctx,
		`SELECT id, name, email, created_at FROM users WHERE id = $1`, id)
	return scanUser(row)
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	row := r.q.QueryRow(ctx,
		`SELECT id, name, email, created_at FROM users WHERE email = $1`, email)
	return scanUser(row)
}

func scanUser(row pgx.Row) (*entity.User, error) {
	var m model.UserModel
	if err := row.Scan(&m.ID, &m.Name, &m.Email, &m.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	return userModelToEntity(m)
}
