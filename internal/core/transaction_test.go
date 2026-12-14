package core

import (
	"errors"
	"testing"
	"time"
)

// mustPosting builds a Posting or stops the test immediately
func mustPosting(t *testing.T, account Account, side Side, amount Money) Posting {
	t.Helper()
	p, err := NewPosting(account, side, amount)
	if err != nil {
		t.Fatalf("NewPosting returned unexpected error: %v", err)
	}
	return p
}

// testDate is a fixed date so tests never depend on the current time
var testDate = time.Date(2026, time.December, 14, 0, 0, 0, 0, time.UTC)

// simpleSale returns two balanced postings: Cash debit 100.00, Sales credit 100.00
func simpleSale(t *testing.T) []Posting {
	t.Helper()
	cash := mustAccount(t, "Assets:Cash", Asset)
	sales := mustAccount(t, "Revenue:Sales", Revenue)
	amount := mustMoney(t, 10000, "USD")
	return []Posting{
		mustPosting(t, cash, Debit, amount),
		mustPosting(t, sales, Credit, amount),
	}
}

func TestNewTransactionTwoPostings(t *testing.T) {
	postings := simpleSale(t)

	tx, err := NewTransaction("tx-1", testDate, "Sold goods for cash", postings)
	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}
	if tx.ID() != "tx-1" {
		t.Errorf("ID() = %q, want %q", tx.ID(), "tx-1")
	}
	if !tx.Date().Equal(testDate) {
		t.Errorf("Date() = %v, want %v", tx.Date(), testDate)
	}
	if tx.Description() != "Sold goods for cash" {
		t.Errorf("Description() = %q", tx.Description())
	}
	if len(tx.Postings()) != 2 {
		t.Errorf("len(Postings()) = %d, want 2", len(tx.Postings()))
	}
}

func TestNewTransactionThreePostings(t *testing.T) {
	// Salary of 1000.00 split three ways: net pay, tax and pension
	// Debit side: 1000.00. Credit side: 700.00 + 200.00 + 100.00 = 1000.00
	salaryExpense := mustAccount(t, "Expenses:Salary", Expense)
	bank := mustAccount(t, "Assets:Bank", Asset)
	taxPayable := mustAccount(t, "Liabilities:Tax", Liability)
	pensionPayable := mustAccount(t, "Liabilities:Pension", Liability)

	postings := []Posting{
		mustPosting(t, salaryExpense, Debit, mustMoney(t, 100000, "NGN")),
		mustPosting(t, bank, Credit, mustMoney(t, 70000, "NGN")),
		mustPosting(t, taxPayable, Credit, mustMoney(t, 20000, "NGN")),
		mustPosting(t, pensionPayable, Credit, mustMoney(t, 10000, "NGN")),
	}

	tx, err := NewTransaction("salary-dec", testDate, "December salary", postings)
	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}
	if len(tx.Postings()) != 4 {
		t.Errorf("len(Postings()) = %d, want 4", len(tx.Postings()))
	}
}

func TestNewTransactionTrimsInputs(t *testing.T) {
	tx, err := NewTransaction("  tx-1  ", testDate, "  Sold goods for cash  ", simpleSale(t))
	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}
	if tx.ID() != "tx-1" {
		t.Errorf("ID() = %q, want trimmed %q", tx.ID(), "tx-1")
	}
	if tx.Description() != "Sold goods for cash" {
		t.Errorf("Description() = %q, want trimmed", tx.Description())
	}
}

func TestNewTransactionValidationErrors(t *testing.T) {
	valid := simpleSale(t)
	cash := mustAccount(t, "Assets:Cash", Asset)

	tests := []struct {
		name        string
		id          string
		date        time.Time
		description string
		postings    []Posting
	}{
		{name: "empty id", id: "", date: testDate, description: "Sale", postings: valid},
		{name: "blank id", id: "   ", date: testDate, description: "Sale of goods", postings: valid},
		{name: "zero date", id: "tx-1", date: time.Time{}, description: "Sale of goods", postings: valid},
		{name: "empty description", id: "tx-1", date: testDate, description: "", postings: valid},
		{name: "blank description", id: "tx-1", date: testDate, description: "   ", postings: valid},
		{name: "no postings", id: "tx-1", date: testDate, description: "Sale of goods", postings: nil},
		{name: "one posting", id: "tx-1", date: testDate, description: "Sale of goods", postings: valid[:1]},
		// Posting{} skips NewPosting: it must be rejected, not silently skipped
		{
			name: "zero value posting", id: "tx-1", date: testDate, description: "Sale of goods",
			postings: []Posting{valid[0], valid[1], {}},
		},
		{
			name: "zero value posting first", id: "tx-1", date: testDate, description: "Sale of goods",
			postings: []Posting{{}, mustPosting(t, cash, Debit, mustMoney(t, 100, "USD"))},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := NewTransaction(tc.id, tc.date, tc.description, tc.postings)
			if err == nil {
				t.Fatalf("expected an error, got transaction %+v", tx)
			}
			if !errors.Is(err, ErrValidation) && !errors.Is(err, ErrCurrencyMismatch) {
				t.Errorf("error = %v, want ErrValidation", err)
			}
			if tx.ID() != "" || tx.Postings() != nil {
				t.Errorf("expected zero Transaction on error, got %+v", tx)
			}
		})
	}
}

func TestNewTransactionUnbalanced(t *testing.T) {
	cash := mustAccount(t, "Assets:Cash", Asset)
	sales := mustAccount(t, "Revenue:Sales", Revenue)

	tests := []struct {
		name     string
		postings []Posting
	}{
		{
			name: "credit smaller than debit",
			postings: []Posting{
				mustPosting(t, cash, Debit, mustMoney(t, 10000, "USD")),
				mustPosting(t, sales, Credit, mustMoney(t, 9999, "USD")),
			},
		},
		{
			name: "only debits",
			postings: []Posting{
				mustPosting(t, cash, Debit, mustMoney(t, 100, "USD")),
				mustPosting(t, sales, Debit, mustMoney(t, 100, "USD")),
			},
		},
		{
			name: "only credits",
			postings: []Posting{
				mustPosting(t, cash, Credit, mustMoney(t, 100, "USD")),
				mustPosting(t, sales, Credit, mustMoney(t, 100, "USD")),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewTransaction("tx-1", testDate, "Sale of goods", tc.postings)
			if !errors.Is(err, ErrUnbalanced) {
				t.Errorf("error = %v, want ErrUnbalanced", err)
			}
		})
	}
}

func TestNewTransactionMixedCurrencies(t *testing.T) {
	cash := mustAccount(t, "Assets:Cash", Asset)
	sales := mustAccount(t, "Revenue:Sales", Revenue)

	postings := []Posting{
		mustPosting(t, cash, Debit, mustMoney(t, 100, "USD")),
		mustPosting(t, sales, Credit, mustMoney(t, 100, "EUR")),
	}

	_, err := NewTransaction("tx-1", testDate, "Sale of goods", postings)
	if !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("error = %v, want ErrCurrencyMismatch", err)
	}
}

func TestTransactionIsImmutable(t *testing.T) {
	postings := simpleSale(t)
	original := postings[0]

	tx, err := NewTransaction("tx-1", testDate, "Sold goods for cash", postings)
	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}

	// Changing the caller's slice after creation must not reach the transaction
	postings[0] = postings[1]
	if tx.Postings()[0] != original {
		t.Errorf("changing the input slice changed the transaction")
	}

	// Changing the slice returned by Postings() must not reach the transaction either
	got := tx.Postings()
	got[0] = got[1]
	if tx.Postings()[0] != original {
		t.Errorf("changing the returned slice changed the transaction")
	}
}

func TestTransactionReversal(t *testing.T) {
	tx, err := NewTransaction("tx-1", testDate, "Sold goods for cash", simpleSale(t))
	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}
	reversalDate := testDate.AddDate(0, 0, 1)

	rev, err := tx.Reversal("tx-2", reversalDate)
	if err != nil {
		t.Fatalf("Reversal returned unexpected error: %v", err)
	}

	if rev.ID() != "tx-2" {
		t.Errorf("ID() = %q, want %q", rev.ID(), "tx-2")
	}
	if !rev.Date().Equal(reversalDate) {
		t.Errorf("Date() = %v, want %v", rev.Date(), reversalDate)
	}
	if rev.Description() == tx.Description() || rev.Description() == "" {
		t.Errorf("Description() = %q, want a reversal description mentioning tx-1", rev.Description())
	}

	original := tx.Postings()
	reversed := rev.Postings()

	if len(reversed) != len(original) {
		t.Fatalf("reversal has %d postings, want %d", len(reversed), len(original))
	}

	for i := range original {
		if reversed[i] != original[i].Reversed() {
			t.Errorf("posting %d = %+v, want %+v", i, reversed[i], original[i].Reversed())
		}
	}

	// The original transaction is untouched
	if tx.Postings()[0].Side() != Debit {
		t.Errorf("original transaction was changed by Reversal")
	}
}

func TestTransactionReversalRejectsBadInput(t *testing.T) {
	tx, err := NewTransaction("tx-1", testDate, "Sold goods for cash", simpleSale(t))
	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}

	if _, err := tx.Reversal("", testDate); !errors.Is(err, ErrValidation) {
		t.Errorf("empty id: error = %v, want ErrValidation", err)
	}
	if _, err := tx.Reversal("tx-2", time.Time{}); !errors.Is(err, ErrValidation) {
		t.Errorf("zero date: error = %v, want ErrValidation", err)
	}
}
