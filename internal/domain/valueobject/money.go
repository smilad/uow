package valueobject

import (
	"errors"
	"fmt"
)

// Money stores amount in the smallest currency unit (e.g. cents for USD).
type Money struct {
	Amount   int64
	Currency string // ISO 4217
}

func NewMoney(amount int64, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, errors.New("money amount cannot be negative")
	}
	if len(currency) != 3 {
		return Money{}, errors.New("currency must be a 3-letter ISO 4217 code")
	}
	return Money{Amount: amount, Currency: currency}, nil
}

func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, fmt.Errorf("cannot add %s and %s", m.Currency, other.Currency)
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

func (m Money) String() string { return fmt.Sprintf("%d %s", m.Amount, m.Currency) }
