package event

import "time"

type UserCreated struct {
	UserID string
	Email  string
	Name   string
	At     time.Time
}

func (e UserCreated) EventName() string     { return "user.created" }
func (e UserCreated) OccurredAt() time.Time { return e.At }
