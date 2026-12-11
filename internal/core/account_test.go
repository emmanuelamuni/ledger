package core

import (
	"errors"
	"testing"
)

func TestNewAccountValid(t *testing.T) {
	tests := []struct {
		name        string
		inputName   string
		accountType AccountType
		wantName    string
	}{
		{name: "single segment", inputName: "Cash", accountType: Asset, wantName: "Cash"},
		{name: "hierarchical", inputName: "Assets:Bank:Checking", accountType: Asset, wantName: "Assets:Bank:Checking"},
		{name: "outer spaces trimmed", inputName: "  Revenue:Sales  ", accountType: Revenue, wantName: "Revenue:Sales"},
		// Spaces around ':' must not create a different account from "Assets:Bank"
		{name: "spaces around separator removed", inputName: "Assets : Bank", accountType: Asset, wantName: "Assets:Bank"},
		{name: "space after separator removed", inputName: "Liabilities: Loan", accountType: Liability, wantName: "Liabilities:Loan"},
		{name: "spaces inside a segment kept", inputName: "Expenses:Office Supplies", accountType: Expense, wantName: "Expenses:Office Supplies"},
		{name: "capital", inputName: "Capital:Owner", accountType: Capital, wantName: "Capital:Owner"},
		{name: "dividend", inputName: "Dividends:2026", accountType: Dividend, wantName: "Dividends:2026"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			acc, err := NewAccount(tc.inputName, tc.accountType)
			if err != nil {
				t.Fatalf("NewAccount(%q) returned unexpected error: %v", tc.inputName, err)
			}
			if acc.Name() != tc.wantName {
				t.Errorf("Name() = %q, want %q", acc.Name(), tc.wantName)
			}
			if acc.Type() != tc.accountType {
				t.Errorf("Type() = %v, want %v", acc.Type(), tc.accountType)
			}
		})
	}
}

func TestNewAccountInvalid(t *testing.T) {
	tests := []struct {
		name        string
		inputName   string
		accountType AccountType
	}{
		{name: "empty name", inputName: "", accountType: Asset},
		{name: "only spaces", inputName: "   ", accountType: Asset},
		{name: "double separator", inputName: "Assets::Bank", accountType: Asset},
		{name: "leading separator", inputName: ":Assets", accountType: Asset},
		{name: "trailing separator", inputName: "Assets:", accountType: Asset},
		{name: "blank segment", inputName: "Assets: :Bank", accountType: Asset},
		{name: "only separator", inputName: ":", accountType: Asset},
		{name: "zero account type", inputName: "Cash", accountType: AccountType(0)},
		{name: "out of range account type", inputName: "Cash", accountType: AccountType(7)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			acc, err := NewAccount(tc.inputName, tc.accountType)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("NewAccount(%q, %d) error = %v, want ErrValidation", tc.inputName, uint8(tc.accountType), err)
			}
			if acc != (Account{}) {
				t.Errorf("expected zero Account on error, got %+v", acc)
			}
		})
	}
}
