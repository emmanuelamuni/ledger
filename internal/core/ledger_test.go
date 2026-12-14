package core

import (
	"errors"
	"testing"
	"time"
)

// mustLedger builds a Ledger or stops the test immediately
func mustLedger(t *testing.T, currency Currency) *Ledger {
	t.Helper()
	l, err := NewLedger(currency)
	if err != nil {
		t.Fatalf("NewLedger(%q) returned unexpected error: %v", currency, err)
	}
	return l
}

// saleTx builds a balanced 2-line sale in the given currency with the given ID
func saleTx(t *testing.T, id string, amountMinor int64, currency Currency) Transaction {
	t.Helper()
	cash := mustAccount(t, "Assets:Cash", Asset)
	sales := mustAccount(t, "Revenue:Sales", Revenue)
	amount := mustMoney(t, amountMinor, currency)

	tx, err := NewTransaction(id, testDate, "Sold goods for cash", []Posting{
		mustPosting(t, cash, Debit, amount),
		mustPosting(t, sales, Credit, amount),
	})
	if err != nil {
		t.Fatalf("NewTransaction(%q) returned unexpected error: %v", id, err)
	}
	return tx
}

func TestNewLedger(t *testing.T) {
	l, err := NewLedger("NGN")
	if err != nil {
		t.Fatalf("NewLedger returned unexpected error: %v", err)
	}
	if l.Currency() != "NGN" {
		t.Errorf("Currency() = %q, want %q", l.Currency(), "NGN")
	}
	if len(l.Transactions()) != 0 {
		t.Errorf("new ledger has %d transactions, want 0", len(l.Transactions()))
	}
}

func TestNewLedgerRejectsUnsupportedCurrency(t *testing.T) {
	for _, c := range []Currency{"", "XYZ"} {
		l, err := NewLedger(c)
		if !errors.Is(err, ErrValidation) {
			t.Errorf("NewLedger(%q) error = %v, want ErrValidation", c, err)
		}
		// On error the pointer must be nil, so a caller who ignores err fails fast
		// instead of holding a half-built ledger
		if l != nil {
			t.Errorf("NewLedger(%q) returned a non-nil ledger alongside an error", c)
		}
	}
}

func TestPostKeepsOrder(t *testing.T) {
	l := mustLedger(t, "USD")
	ids := []string{"tx-1", "tx-2", "tx-3"}

	for _, id := range ids {
		if err := l.Post(saleTx(t, id, 1000, "USD")); err != nil {
			t.Fatalf("Post(%q) returned unexpected error: %v", id, err)
		}
	}

	got := l.Transactions()
	if len(got) != len(ids) {
		t.Fatalf("len(Transactions()) = %d, want %d", len(got), len(ids))
	}
	for i, id := range ids {
		if got[i].ID() != id {
			t.Errorf("Transactions()[%d].ID() = %q, want %q", i, got[i].ID(), id)
		}
	}
}

func TestPostRejections(t *testing.T) {
	l := mustLedger(t, "USD")
	if err := l.Post(saleTx(t, "tx-1", 1000, "USD")); err != nil {
		t.Fatalf("first Post returned unexpected error: %v", err)
	}

	tests := []struct {
		name    string
		tx      Transaction
		wantErr error
	}{
		{name: "zero value transaction", tx: Transaction{}, wantErr: ErrValidation},
		{name: "different currency", tx: saleTx(t, "tx-2", 1000, "EUR"), wantErr: ErrCurrencyMismatch},
		{name: "duplicate id", tx: saleTx(t, "tx-1", 5000, "USD"), wantErr: ErrConflict},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := l.Post(tc.tx); !errors.Is(err, tc.wantErr) {
				t.Errorf("Post error = %v, want %v", err, tc.wantErr)
			}
		})
	}

	// Rejected posts must leave the ledger unchanged
	if len(l.Transactions()) != 1 {
		t.Errorf("ledger has %d transactions after rejected posts, want 1", len(l.Transactions()))
	}
}

func TestTransactionsReturnsACopy(t *testing.T) {
	l := mustLedger(t, "USD")
	if err := l.Post(saleTx(t, "tx-1", 1000, "USD")); err != nil {
		t.Fatalf("Post returned unexpected error: %v", err)
	}

	got := l.Transactions()
	got[0] = saleTx(t, "hacked", 1, "USD")
	_ = append(got, saleTx(t, "extra", 1, "USD"))

	after := l.Transactions()
	if len(after) != 1 || after[0].ID() != "tx-1" {
		t.Errorf("changing the returned slice changed the ledger: %v", after)
	}
}

func TestReverse(t *testing.T) {
	l := mustLedger(t, "USD")
	original := saleTx(t, "tx-1", 1000, "USD")
	if err := l.Post(original); err != nil {
		t.Fatalf("Post returned unexpected error: %v", err)
	}

	reversalDate := testDate.AddDate(0, 0, 1)
	rev, err := l.Reverse("tx-1", "tx-1-rev", reversalDate)
	if err != nil {
		t.Fatalf("Reverse returned unexpected error: %v", err)
	}

	if rev.ID() != "tx-1-rev" {
		t.Errorf("reversal ID = %q, want %q", rev.ID(), "tx-1-rev")
	}

	// The reversal is appended, and the original stays in the book untouched
	all := l.Transactions()
	if len(all) != 2 {
		t.Fatalf("ledger has %d transactions, want 2", len(all))
	}
	if all[0].ID() != "tx-1" || all[1].ID() != "tx-1-rev" {
		t.Errorf("order = [%q, %q], want [tx-1, tx-1-rev]", all[0].ID(), all[1].ID())
	}
	if all[0].Postings()[0] != original.Postings()[0] {
		t.Errorf("original transaction was changed by Reverse")
	}

	// Every line of the reversal is the original line with the side swapped
	for i, p := range all[1].Postings() {
		if p != original.Postings()[i].Reversed() {
			t.Errorf("reversal posting %d = %+v, want %+v", i, p, original.Postings()[i].Reversed())
		}
	}
}

func TestReverseRejections(t *testing.T) {
	l := mustLedger(t, "USD")
	if err := l.Post(saleTx(t, "tx-1", 1000, "USD")); err != nil {
		t.Fatalf("Post returned unexpected error: %v", err)
	}

	tests := []struct {
		name    string
		id      string
		newID   string
		date    time.Time
		wantErr error
	}{
		{name: "unknown id", id: "nope", newID: "rev-1", date: testDate, wantErr: ErrNotFound},
		{name: "new id already used", id: "tx-1", newID: "tx-1", date: testDate, wantErr: ErrConflict},
		{name: "empty new id", id: "tx-1", newID: "", date: testDate, wantErr: ErrValidation},
		{name: "zero date", id: "tx-1", newID: "rev-1", date: time.Time{}, wantErr: ErrValidation},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := l.Reverse(tc.id, tc.newID, tc.date); !errors.Is(err, tc.wantErr) {
				t.Errorf("Reverse error = %v, want %v", err, tc.wantErr)
			}
		})
	}

	// Failed reversals must not add anything to the book
	if len(l.Transactions()) != 1 {
		t.Errorf("ledger has %d transactions after failed reversals, want 1", len(l.Transactions()))
	}
}

func TestTransactionCurrency(t *testing.T) {
	tx := saleTx(t, "tx-1", 1000, "GBP")
	if tx.Currency() != "GBP" {
		t.Errorf("Currency() = %q, want %q", tx.Currency(), "GBP")
	}
}

func TestTransactionCurrencyOnZeroValueDoesNotPanic(t *testing.T) {
	// Transaction{} has no postings, so reading postings[0] would crash the program
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Currency() on zero Transaction panicked: %v", r)
		}
	}()

	var tx Transaction
	if got := tx.Currency(); got != "" {
		t.Errorf("Currency() = %q, want empty", got)
	}
}
