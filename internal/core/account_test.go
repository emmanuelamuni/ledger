package core

import (
	"errors"
	"testing"
)

func TestNewAccountValid(t *testing.T) {
	tests := []struct {
		name      string
		inputName string
		wantName  string
		wantType  AccountType
	}{
		// One case per root: the type must come from the first segment of the name
		{name: "assets root", inputName: "Assets:Bank:Checking", wantName: "Assets:Bank:Checking", wantType: Asset},
		{name: "liabilities root", inputName: "Liabilities:Loan", wantName: "Liabilities:Loan", wantType: Liability},
		{name: "capital root", inputName: "Capital:Owner", wantName: "Capital:Owner", wantType: Capital},
		{name: "revenue root", inputName: "Revenue:Sales", wantName: "Revenue:Sales", wantType: Revenue},
		{name: "expenses root", inputName: "Expenses:Rent", wantName: "Expenses:Rent", wantType: Expense},
		{name: "dividends root", inputName: "Dividends:2026", wantName: "Dividends:2026", wantType: Dividend},
		// A bare root is a valid heading-level account
		{name: "root only", inputName: "Assets", wantName: "Assets", wantType: Asset},
		{name: "outer spaces trimmed", inputName: "  Revenue:Sales  ", wantName: "Revenue:Sales", wantType: Revenue},
		// Spaces around ':' must not create a different account from "Assets:Bank"
		{name: "spaces around separator removed", inputName: "Assets : Bank", wantName: "Assets:Bank", wantType: Asset},
		{name: "spaces inside a segment kept", inputName: "Expenses:Office Supplies", wantName: "Expenses:Office Supplies", wantType: Expense},
		// The root is rewritten to its canonical spelling so "assets:Cash" and "Assets:Cash" are one account
		{name: "lowercase root canonicalised", inputName: "assets:Cash", wantName: "Assets:Cash", wantType: Asset},
		{name: "uppercase root canonicalised", inputName: "EXPENSES:Rent", wantName: "Expenses:Rent", wantType: Expense},
		// Only the root is canonicalised, sub-account segments keep the user's casing
		{name: "sub-account casing kept", inputName: "Assets:bank:HSBC", wantName: "Assets:bank:HSBC", wantType: Asset},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			acc, err := NewAccount(tc.inputName)
			if err != nil {
				t.Fatalf("NewAccount(%q) returned unexpected error: %v", tc.inputName, err)
			}
			if acc.Name() != tc.wantName {
				t.Errorf("Name() = %q, want %q", acc.Name(), tc.wantName)
			}
			if acc.Type() != tc.wantType {
				t.Errorf("Type() = %v, want %v", acc.Type(), tc.wantType)
			}
		})
	}
}

func TestNewAccountInvalid(t *testing.T) {
	tests := []struct {
		name      string
		inputName string
	}{
		{name: "empty name", inputName: ""},
		{name: "only spaces", inputName: "   "},
		{name: "double separator", inputName: "Assets::Bank"},
		{name: "leading separator", inputName: ":Assets"},
		{name: "trailing separator", inputName: "Assets:"},
		{name: "blank segment", inputName: "Assets: :Bank"},
		{name: "only separator", inputName: ":"},
		// The root must be one of the six textbook headings
		{name: "no root", inputName: "Cash"},
		{name: "unknown root", inputName: "Foo:Cash"},
		{name: "singular root", inputName: "Asset:Cash"},
		{name: "root in second segment", inputName: "Bank:Assets"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			acc, err := NewAccount(tc.inputName)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("NewAccount(%q) error = %v, want ErrValidation", tc.inputName, err)
			}
			if acc != (Account{}) {
				t.Errorf("expected zero Account on error, got %+v", acc)
			}
		})
	}
}

// Two spellings of the same root must produce equal accounts,
// otherwise balances would be split across names that look alike.
func TestNewAccountSameRootDifferentCaseIsSameAccount(t *testing.T) {
	a := mustAccount(t, "Assets:Cash")
	b := mustAccount(t, "assets:Cash")

	if a != b {
		t.Errorf("expected equal accounts, got %+v and %+v", a, b)
	}
}
