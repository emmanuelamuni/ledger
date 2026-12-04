package core

import (
	"fmt"
	"strings"
)

type Currency string

type Money struct {
	amount   int64
	currency Currency
}

const DefaultCurrency = Currency("USD")

// Map of supported currencies and decimals per ISO 4217 standard
var supportedCurrencies = map[Currency]uint8{
	"USD": 2,
	"NGN": 2,
	"GBP": 2,
	"EUR": 2,
	"JPY": 0,
	"KWD": 3,
}

func abs(value int64) (int64, string) {
	if value < 0 {
		return -value, "-"
	}
	return value, ""
}

// Check if provided currency exists, otherwise return an error
func currencyDecimal(currency Currency) (uint8, error) {
	if v, ok := supportedCurrencies[currency]; ok {
		return v, nil
	}

	return 0, &DomainError{
		Message: fmt.Sprintf("This currency is not supported: %v", currency),
		Kind:    ErrValidation,
	}
}

// Get a currency's minor unit divisor
func divisor(decimal uint8) int64 {
	var divisor int64 = 1

	for range decimal {
		divisor *= 10
	}

	return divisor
}

// Normalize input to Currency or reject unsupported currencies
func ParseCurrency(currency string) (Currency, error) {
	curr := strings.ToUpper(strings.TrimSpace(currency))

	if curr == "" {
		return DefaultCurrency, nil
	}

	parsedCurrency := Currency(curr)

	if _, err := currencyDecimal(parsedCurrency); err != nil {
		return "", err
	}

	return parsedCurrency, nil
}

// Construct new money. Reject unsupported currencies
func NewMoney(amountMinor int64, currency Currency) (Money, error) {
	if _, err := currencyDecimal(currency); err != nil {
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

	decimal, err := currencyDecimal(currency)
	if err != nil {
		return fmt.Sprintf("Money with invalid currency: %v", currency)
	}

	divisorValue := divisor(decimal)
	absAmount, sign := abs(amount)
	major := absAmount / divisorValue

	if decimal == 0 {
		return fmt.Sprintf("%v %v%d", currency, sign, major)
	}

	minor := absAmount % divisorValue
	return fmt.Sprintf("%v %v%d.%0*d", currency, sign, major, decimal, minor)
}
