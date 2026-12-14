package core

import (
	"fmt"
	"slices"
	"time"
)

type Ledger struct {
	currency     Currency
	transactions []Transaction
	index        map[string]int
}

func NewLedger(currency Currency) (*Ledger, error) {
	if _, err := currencyDecimal(currency); err != nil {
		return nil, err
	}

	return &Ledger{
		currency: currency,
		index:    make(map[string]int),
	}, nil
}

func (l *Ledger) Currency() Currency {
	return l.currency
}

func (l *Ledger) Post(tx Transaction) error {
	txId := tx.ID()

	if txId == "" {
		return &DomainError{
			Message: "Transaction ID is empty",
			Kind:    ErrValidation,
		}
	}
	if tx.Currency() != l.Currency() {
		return &DomainError{
			Message: "Error! Currencies do not match",
			Kind:    ErrCurrencyMismatch,
		}
	}
	if _, ok := l.index[txId]; ok {
		return &DomainError{
			Message: fmt.Sprintf("Transaction ID already exists: %v", txId),
			Kind:    ErrConflict,
		}
	}

	l.transactions = append(l.transactions, tx)
	l.index[txId] = len(l.transactions) - 1

	return nil
}

func (l *Ledger) Transactions() []Transaction {
	return slices.Clone(l.transactions)
}

func (l *Ledger) Reverse(id, newId string, date time.Time) (Transaction, error) {
	index, ok := l.index[id]
	if !ok {
		return Transaction{}, &DomainError{
			Message: fmt.Sprintf("Transaction ID not found: %v", id),
			Kind:    ErrNotFound,
		}
	}

	tx := l.transactions[index]
	reversedTx, err := tx.Reversal(newId, date)

	if err != nil {
		return Transaction{}, err
	}

	if err := l.Post(reversedTx); err != nil {
		return Transaction{}, err
	}

	return reversedTx, nil
}
