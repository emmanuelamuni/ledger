package core

import (
	"errors"
	"testing"
)

// Builds a Money or stops the test immediately
// It keeps the test tables short so we only use it with inputs we know are valid
func mustMoney(t *testing.T, amount int64, currency Currency) Money {
	t.Helper() // Report failures at the caller's line, not inside this helper

	m, err := NewMoney(amount, currency)

	if err != nil {
		t.Fatalf("NewMoney(%d, %q) returned unexpected error: %v", amount, currency, err)
	}

	return m
}

func TestParseCurrency(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Currency
		wantErr error
	}{
		{name: "plain code", input: "USD", want: "USD"},
		{name: "lowercase is normalized", input: "usd", want: "USD"},
		{name: "surrounding spaces are trimmed", input: "  eur ", want: "EUR"},
		{name: "empty uses default", input: "", want: DefaultCurrency},
		{name: "only spaces uses default", input: "   ", want: DefaultCurrency},
		{name: "zero-decimal currency", input: "JPY", want: "JPY"},
		{name: "unknown code is rejected", input: "DOLLARS", want: "", wantErr: ErrValidation},
		{name: "unsupported real code is rejected", input: "CAD", want: "", wantErr: ErrValidation},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseCurrency(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name     string
		amount   int64
		currency Currency
		wantErr  error
	}{
		{name: "positive amount", amount: 1234, currency: "USD"},
		{name: "zero amount", amount: 0, currency: "USD"},
		{name: "negative amount", amount: -500, currency: "NGN"},
		{name: "unsupported currency", amount: 100, currency: "XYZ", wantErr: ErrValidation},
		{name: "empty currency", amount: 100, currency: "", wantErr: ErrValidation},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m, err := NewMoney(tc.amount, tc.currency)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			if m.Amount() != tc.amount {
				t.Errorf("Amount() = %d, want %d", m.Amount(), tc.amount)
			}
			if m.Currency() != tc.currency {
				t.Errorf("Currency() = %q, want %q", m.Currency(), tc.currency)
			}
		})
	}
}

func TestAddAndSubtract(t *testing.T) {
	tests := []struct {
		name    string
		a, b    Money
		wantAdd int64
		wantSub int64
	}{
		{name: "two positives", a: mustMoney(t, 1000, "USD"), b: mustMoney(t, 250, "USD"), wantAdd: 1250, wantSub: 750},
		{name: "result goes negative", a: mustMoney(t, 100, "USD"), b: mustMoney(t, 300, "USD"), wantAdd: 400, wantSub: -200},
		{name: "with zero", a: mustMoney(t, 500, "EUR"), b: mustMoney(t, 0, "EUR"), wantAdd: 500, wantSub: 500},
		{name: "with a negative", a: mustMoney(t, 500, "GBP"), b: mustMoney(t, -200, "GBP"), wantAdd: 300, wantSub: 700},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sum, err := tc.a.Add(tc.b)
			if err != nil {
				t.Fatalf("Add returned unexpected error: %v", err)
			}
			if sum.Amount() != tc.wantAdd {
				t.Errorf("Add = %d, want %d", sum.Amount(), tc.wantAdd)
			}
			if sum.Currency() != tc.a.Currency() {
				t.Errorf("Add currency = %q, want %q", sum.Currency(), tc.a.Currency())
			}

			diff, err := tc.a.Subtract(tc.b)
			if err != nil {
				t.Fatalf("Subtract returned unexpected error: %v", err)
			}
			if diff.Amount() != tc.wantSub {
				t.Errorf("Subtract = %d, want %d", diff.Amount(), tc.wantSub)
			}
		})
	}
}

func TestAddAndSubtractRejectMixedCurrencies(t *testing.T) {
	usd := mustMoney(t, 100, "USD")
	eur := mustMoney(t, 100, "EUR")

	if _, err := usd.Add(eur); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Add error = %v, want ErrCurrencyMismatch", err)
	}
	if _, err := usd.Subtract(eur); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Subtract error = %v, want ErrCurrencyMismatch", err)
	}

	// A mismatch should not be mistaken for a different kind of error
	_, err := usd.Add(eur)
	if errors.Is(err, ErrValidation) {
		t.Errorf("mismatch error should not match ErrValidation")
	}
}

// Immutability: Add and Subtract must return new values and leave inputs untouched
func TestOperationsDoNotModifyOriginals(t *testing.T) {
	a := mustMoney(t, 1000, "USD")
	b := mustMoney(t, 250, "USD")

	_, _ = a.Add(b)
	_, _ = a.Subtract(b)

	if a.Amount() != 1000 || b.Amount() != 250 {
		t.Errorf("originals changed: a = %d, b = %d", a.Amount(), b.Amount())
	}
}

func TestSignChecks(t *testing.T) {
	tests := []struct {
		name         string
		amount       int64
		wantZero     bool
		wantPositive bool
		wantNegative bool
	}{
		{name: "zero", amount: 0, wantZero: true},
		{name: "positive", amount: 1, wantPositive: true},
		{name: "negative", amount: -1, wantNegative: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := mustMoney(t, tc.amount, "USD")

			if m.IsZero() != tc.wantZero {
				t.Errorf("IsZero() = %v, want %v", m.IsZero(), tc.wantZero)
			}
			if m.IsPositive() != tc.wantPositive {
				t.Errorf("IsPositive() = %v, want %v", m.IsPositive(), tc.wantPositive)
			}
			if m.IsNegative() != tc.wantNegative {
				t.Errorf("IsNegative() = %v, want %v", m.IsNegative(), tc.wantNegative)
			}
		})
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name     string
		amount   int64
		currency Currency
		want     string
	}{
		{name: "dollars and cents", amount: 1234, currency: "USD", want: "USD 12.34"},
		{name: "cents only, zero padded", amount: 5, currency: "USD", want: "USD 0.05"},
		{name: "negative cents", amount: -5, currency: "USD", want: "USD -0.05"},
		{name: "negative with major part", amount: -1234, currency: "USD", want: "USD -12.34"},
		{name: "zero", amount: 0, currency: "USD", want: "USD 0.00"},
		{name: "exact whole amount", amount: 1000, currency: "NGN", want: "NGN 10.00"},
		{name: "zero decimals has no dot", amount: 500, currency: "JPY", want: "JPY 500"},
		{name: "negative zero-decimal", amount: -500, currency: "JPY", want: "JPY -500"},
		{name: "three decimals", amount: 1500, currency: "KWD", want: "KWD 1.500"},
		{name: "three decimals padded", amount: 5, currency: "KWD", want: "KWD 0.005"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := mustMoney(t, tc.amount, tc.currency)
			if got := m.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStringOnZeroValueMoney(t *testing.T) {
	// `var m Money` skips NewMoney, so its currency is "". String must not panic
	var m Money
	if got := m.String(); got == "" {
		t.Errorf("String() on zero value returned empty string, want an invalid marker")
	}
}

func TestErrorKindsAreDistinct(t *testing.T) {
	// errors.Is finds the Kind through DomainError.Unwrap.
	err := &DomainError{Message: "something", Kind: ErrNotFound}

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected error to match ErrNotFound")
	}
	if errors.Is(err, ErrConflict) {
		t.Errorf("expected error not to match ErrConflict")
	}
	if err.Error() != "something" {
		t.Errorf("Error() = %q, want the human message %q", err.Error(), "something")
	}
}
