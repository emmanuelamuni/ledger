package core

import (
	"errors"
	"testing"
)

// mustAccount builds an Account or stops the test immediately
func mustAccount(t *testing.T, name string, accountType AccountType) Account {
	t.Helper()
	acc, err := NewAccount(name, accountType)
	if err != nil {
		t.Fatalf("NewAccount(%q) returned unexpected error: %v", name, err)
	}
	return acc
}

func TestNewPostingValid(t *testing.T) {
	cash := mustAccount(t, "Assets:Cash", Asset)
	amount := mustMoney(t, 10000, "USD")

	for _, side := range []Side{Debit, Credit} {
		t.Run(side.String(), func(t *testing.T) {
			p, err := NewPosting(cash, side, amount)
			if err != nil {
				t.Fatalf("NewPosting returned unexpected error: %v", err)
			}
			if p.Account() != cash {
				t.Errorf("Account() = %+v, want %+v", p.Account(), cash)
			}
			if p.Side() != side {
				t.Errorf("Side() = %v, want %v", p.Side(), side)
			}
			if p.Amount() != amount {
				t.Errorf("Amount() = %v, want %v", p.Amount(), amount)
			}
		})
	}
}

func TestNewPostingInvalid(t *testing.T) {
	cash := mustAccount(t, "Assets:Cash", Asset)
	positive := mustMoney(t, 10000, "USD")

	tests := []struct {
		name    string
		account Account
		side    Side
		amount  Money
	}{
		{name: "zero value account", account: Account{}, side: Debit, amount: positive},
		{name: "zero value side", account: cash, side: Side(0), amount: positive},
		{name: "out of range side", account: cash, side: Side(3), amount: positive},
		{name: "zero amount", account: cash, side: Debit, amount: mustMoney(t, 0, "USD")},
		{name: "negative amount", account: cash, side: Credit, amount: mustMoney(t, -500, "USD")},
		{name: "zero value money", account: cash, side: Debit, amount: Money{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := NewPosting(tc.account, tc.side, tc.amount)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("error = %v, want ErrValidation", err)
			}
			if p != (Posting{}) {
				t.Errorf("expected zero Posting on error, got %+v", p)
			}
		})
	}
}

func TestPostingReversed(t *testing.T) {
	cash := mustAccount(t, "Assets:Cash", Asset)
	amount := mustMoney(t, 2500, "NGN")

	tests := []struct {
		side Side
		want Side
	}{
		{side: Debit, want: Credit},
		{side: Credit, want: Debit},
	}

	for _, tc := range tests {
		t.Run(tc.side.String(), func(t *testing.T) {
			original, err := NewPosting(cash, tc.side, amount)
			if err != nil {
				t.Fatalf("NewPosting returned unexpected error: %v", err)
			}

			reversed := original.Reversed()

			if reversed.Side() != tc.want {
				t.Errorf("Reversed().Side() = %v, want %v", reversed.Side(), tc.want)
			}
			if reversed.Account() != original.Account() {
				t.Errorf("Reversed() changed the account")
			}
			if reversed.Amount() != original.Amount() {
				t.Errorf("Reversed() changed the amount")
			}
			if original.Side() != tc.side {
				t.Errorf("original side changed to %v", original.Side())
			}
			if reversed.Reversed() != original {
				t.Errorf("Reversed twice = %+v, want %+v", reversed.Reversed(), original)
			}
		})
	}
}
