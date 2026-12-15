package core

type AccountType uint8

const (
	Asset AccountType = iota + 1
	Liability
	Capital
	Revenue
	Expense
	Dividend
)

var validAccountTypes = map[string]AccountType{
	"Assets":      Asset,
	"Expenses":    Expense,
	"Dividends":   Dividend,
	"Liabilities": Liability,
	"Capital":     Capital,
	"Revenue":     Revenue,
}

// My formular A + E + D  =  L + C + R
// Left side debit to increase and right side credit to increase
// A change in side would give opposite results or decrease
func (a AccountType) NormalSide() (Side, error) {
	switch a {
	case Asset, Expense, Dividend:
		return Debit, nil
	case Liability, Capital, Revenue:
		return Credit, nil
	default:
		return 0, &DomainError{
			Message: "Invalid account type provided",
			Kind:    ErrValidation,
		}
	}
}

func (a AccountType) String() string {
	switch a {
	case Asset:
		return "Asset"
	case Expense:
		return "Expense"
	case Dividend:
		return "Dividend"
	case Liability:
		return "Liability"
	case Capital:
		return "Capital"
	case Revenue:
		return "Revenue"
	default:
		return "Invalid account type"
	}
}
