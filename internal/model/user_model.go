package model

import "time"

// UserModel is the persistence representation — separate from domain entity.
type UserModel struct {
	ID        string    `db:"id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	CreatedAt time.Time `db:"created_at"`
}
