package core

import (
	"fmt"
	"math"
	"strings"
)


type Money struct {
	currency string
	amountInCents int64
}

var supportedCurrencies = map[string]struct{} {
	"USD": {},
	"NGN": {},
	"GBP": {},
	"EUR": {},
}

// Reject unknown currencies
func validateCurrency(currency string) error {
	if _, ok := supportedCurrencies[currency]; !ok {
		return &DomainError{
			Message: fmt.Sprintf("This currency is not supported: %v", currency),
			Kind: VALIDATION_ERROR,
		}
	}
	return nil
}

func validateAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 {
		return &DomainError{
			Message: fmt.Sprintf("Amount must be a valid non-negative number: %v", amount),
			Kind: VALIDATION_ERROR,
		}
	}
	return nil
}

func NewMoney(amount float64, currency string) (Money, error) {
	if currency ==  "" {
		currency = "USD"
	}

	currency = strings.ToUpper(strings.TrimSpace(currency))

	if err := validateCurrency(currency); err != nil {
		return Money{}, err
	}

	if err := validateAmount(amount); err != nil {
		return Money{}, err
	}

	return Money{
		currency: currency,
		amountInCents: int64(math.Round(amount * 100)),
	}, nil
}
