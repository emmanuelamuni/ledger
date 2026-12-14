package core

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type Transaction struct {
	id          string
	date        time.Time
	description string
	postings    []Posting
}

func NewTransaction(id string, date time.Time, description string, postings []Posting) (Transaction, error) {
	trimmedId := strings.TrimSpace(id)
	if trimmedId == "" {
		return Transaction{}, &DomainError{
			Message: "Transaction ID cannot be empty",
			Kind:    ErrValidation,
		}
	}

	if date.IsZero() {
		return Transaction{}, &DomainError{
			Message: fmt.Sprintf("Invalid date provided: %v", date),
			Kind:    ErrValidation,
		}
	}

	trimmedDes := strings.TrimSpace(description)
	if len(trimmedDes) < 5 {
		return Transaction{}, &DomainError{
			Message: fmt.Sprintf("Description is too short. Provided: %v", trimmedDes),
			Kind:    ErrValidation,
		}
	}

	if len(postings) < 2 {
		return Transaction{}, &DomainError{
			Message: "A transaction must have a minimum of 2 postings",
			Kind:    ErrValidation,
		}
	}

	var err error
	defaultCurrency := postings[0].amount.Currency()
	debits, _ := NewMoney(0, defaultCurrency)
	credits, _ := NewMoney(0, defaultCurrency)

	for _, p := range postings {
		switch p.side {
		case Debit:
			debits, err = debits.Add(p.amount)
			if err != nil {
				return Transaction{}, err
			}
		case Credit:
			credits, err = credits.Add(p.amount)
			if err != nil {
				return Transaction{}, err
			}
		default:
			return Transaction{}, &DomainError{
				Message: "Neither debit or credit was provided as posting side",
				Kind:    ErrValidation,
			}
		}
	}

	if debits != credits {
		return Transaction{}, &DomainError{
			Message: "Transaction is unbalanced",
			Kind:    ErrUnbalanced,
		}
	}

	return Transaction{
		id:          trimmedId,
		date:        date,
		description: trimmedDes,
		postings:    slices.Clone(postings),
	}, nil
}

func (t Transaction) Reversal(newId string, date time.Time) (Transaction, error) {
	newPostings := make([]Posting, len(t.postings))
	for i, v := range t.postings {
		newPostings[i] = v.Reversed()
	}

	newDes := "Reversal of transaction " + t.id
	return NewTransaction(newId, date, newDes, newPostings)
}

func (t Transaction) ID() string {
	return t.id
}

func (t Transaction) Date() time.Time {
	return t.date
}

func (t Transaction) Description() string {
	return t.description
}

func (t Transaction) Postings() []Posting {
	return slices.Clone(t.postings)
}

func (t Transaction) Currency() Currency {
	if len(t.postings) == 0 {
		return ""
	}
	return t.postings[0].Amount().currency
}
