package core

import (
	"errors"
	"testing"
)

// allAccountTypes lists every real account type, so each test can loop over all six
var allAccountTypes = []AccountType{Asset, Liability, Capital, Revenue, Expense, Dividend}

func TestAccountTypeIsValid(t *testing.T) {
	for _, at := range allAccountTypes {
		if !at.IsValid() {
			t.Errorf("%v.IsValid() = false, want true", at)
		}
	}

	// The zero value and anything past Dividend must be rejected
	for _, at := range []AccountType{AccountType(0), AccountType(7), AccountType(255)} {
		if at.IsValid() {
			t.Errorf("AccountType(%d).IsValid() = true, want false", uint8(at))
		}
	}
}

func TestAccountTypeNormalSide(t *testing.T) {
	// The expanded accounting equation: A + E + D = L + C + R
	// Left side grows with a Debit, right side grows with a Credit
	tests := []struct {
		accountType AccountType
		want        Side
	}{
		{accountType: Asset, want: Debit},
		{accountType: Expense, want: Debit},
		{accountType: Dividend, want: Debit},
		{accountType: Liability, want: Credit},
		{accountType: Capital, want: Credit},
		{accountType: Revenue, want: Credit},
	}

	for _, tc := range tests {
		t.Run(tc.accountType.String(), func(t *testing.T) {
			got, err := tc.accountType.NormalSide()
			if err != nil {
				t.Fatalf("NormalSide() returned unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("NormalSide() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAccountTypeNormalSideRejectsInvalid(t *testing.T) {
	for _, at := range []AccountType{AccountType(0), AccountType(7)} {
		side, err := at.NormalSide()
		if !errors.Is(err, ErrValidation) {
			t.Errorf("AccountType(%d).NormalSide() error = %v, want ErrValidation", uint8(at), err)
		}
		if side.IsValid() {
			t.Errorf("AccountType(%d).NormalSide() returned a valid side %v alongside an error", uint8(at), side)
		}
	}
}

func TestAccountTypeEveryValidTypeHasANormalSide(t *testing.T) {
	// Guards against adding a new type to the const block but forgetting NormalSide
	for _, at := range allAccountTypes {
		if _, err := at.NormalSide(); err != nil {
			t.Errorf("%v has no normal side: %v", at, err)
		}
	}
}

func TestAccountTypeString(t *testing.T) {
	tests := []struct {
		accountType AccountType
		want        string
	}{
		{accountType: Asset, want: "Asset"},
		{accountType: Liability, want: "Liability"},
		{accountType: Capital, want: "Capital"},
		{accountType: Revenue, want: "Revenue"},
		{accountType: Expense, want: "Expense"},
		{accountType: Dividend, want: "Dividend"},
		{accountType: AccountType(0), want: "Invalid account type"},
		{accountType: AccountType(7), want: "Invalid account type"},
	}

	for _, tc := range tests {
		if got := tc.accountType.String(); got != tc.want {
			t.Errorf("AccountType(%d).String() = %q, want %q", uint8(tc.accountType), got, tc.want)
		}
	}
}
