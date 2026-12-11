package core

import "fmt"

type Posting struct {
	account Account
	amount  Money
	side    Side
}

func NewPosting(account Account, side Side, amount Money) (Posting, error) {
	if account.Name() == "" {
		return Posting{}, &DomainError{
			Message: "Account name cannot be empty",
			Kind:    ErrValidation,
		}
	}

	if !side.IsValid() {
		return Posting{}, &DomainError{
			Message: fmt.Sprintf("Invalid side provided: %v", side),
			Kind:    ErrValidation,
		}
	}

	if !amount.IsPositive() {
		return Posting{}, &DomainError{
			Message: fmt.Sprintf("Amount be positive value greater than 0. Got: %v", amount.amount),
			Kind:    ErrValidation,
		}
	}

	return Posting{
		account: account,
		amount:  amount,
		side:    side,
	}, nil
}

// Return a reversal of a valid post with sides only flipped
func (p Posting) Reversed() Posting {
	newSide, _ := p.side.Opposite()
	return Posting{
		account: p.account,
		amount:  p.amount,
		side:    newSide,
	}
}

func (p Posting) Account() Account {
	return p.account
}

func (p Posting) Amount() Money {
	return p.amount
}

func (p Posting) Side() Side {
	return p.side
}
