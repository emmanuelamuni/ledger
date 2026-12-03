package core

import (
	"fmt"
	// "math"
	"strings"
)

type Currency string

type Money struct {
	amount   int64
	currency Currency
}

// Map of supported currencies and their respective decimal places
// Useful for getting the number of decimal places to render
var supportedCurrencies = map[Currency]uint8{
	"USD": 2,
	"NGN": 2,
	"GBP": 2,
	"EUR": 2,
	"JPY": 0,
	"KWD": 3,
}

const DefaultCurrency = Currency("USD")

func checkSupported(currency Currency) error {
	if _, ok := supportedCurrencies[currency]; !ok {
		return &DomainError{
			Message: fmt.Sprintf("This currency is not supported: %v", currency),
			Kind:    ErrValidation,
		}
	}
	return nil
}

// Normalize input to Currency or reject unsupported currencies
func ParseCurrency(currency string) (Currency, error) {
	curr := strings.ToUpper(strings.TrimSpace(currency))

	if curr == "" {
		return DefaultCurrency, nil
	}

	parsedCurrency := Currency(curr)

	if err := checkSupported(parsedCurrency); err != nil {
		return "", err
	}

	return parsedCurrency, nil
}

// Construct new money. Reject unsupported currencies
func NewMoney(amountMinor int64, currency Currency) (Money, error) {
	if err := checkSupported(currency); err != nil {
		return Money{}, err
	}

	return Money{
		amount:   amountMinor,
		currency: currency,
	}, nil
}

func (m Money) Add(value Money) (Money, error) {
	if m.currency != value.currency {
		return Money{}, &DomainError{
			Message: fmt.Sprintf("Error adding money of %v and %v", m.currency, value.currency),
			Kind:    ErrCurrencyMismatch,
		}
	}

	return Money{
		currency: m.currency,
		amount:   m.amount + value.amount,
	}, nil
}

func (m Money) Subtract(value Money) (Money, error) {
	if m.currency != value.currency {
		return Money{}, &DomainError{
			Message: fmt.Sprintf("Error subtracting money of %v and %v", m.currency, value.currency),
			Kind:    ErrCurrencyMismatch,
		}
	}

	return Money{
		currency: m.currency,
		amount:   m.amount - value.amount,
	}, nil
}

func (m Money) IsZero() bool {
	return m.amount == 0
}

func (m Money) IsPositive() bool {
	return m.amount > 0
}

func (m Money) IsNegative() bool {
	return m.amount < 0
}

func (m Money) Currency() Currency {
	return m.currency
}

func (m Money) Amount() int64 {
	return m.amount
}

func (m Money) String() string {
	currency := m.Currency()
	amount := m.Amount()

	return fmt.Sprintf("%v %v", currency, amount)
}
