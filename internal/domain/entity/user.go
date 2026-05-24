package entity

import (
	"time"

	"github.com/miladsoleymani/uow/internal/domain/event"
	"github.com/miladsoleymani/uow/internal/domain/valueobject"
)

type User struct {
	ID        string
	Email     valueobject.Email
	Name      string
	CreatedAt time.Time
	events    []event.DomainEvent
}

func NewUser(id, name string, email valueobject.Email) *User {
	u := &User{
		ID:        id,
		Email:     email,
		Name:      name,
		CreatedAt: time.Now(),
	}
	u.record(event.UserCreated{UserID: id, Email: email.String(), Name: name, At: u.CreatedAt})
	return u
}

// ReconstituteUser rebuilds a User from persistence without firing domain events.
func ReconstituteUser(id, name string, email valueobject.Email, createdAt time.Time) *User {
	return &User{ID: id, Name: name, Email: email, CreatedAt: createdAt}
}

func (u *User) DomainEvents() []event.DomainEvent { return u.events }
func (u *User) ClearEvents()                       { u.events = nil }
func (u *User) record(e event.DomainEvent)         { u.events = append(u.events, e) }
