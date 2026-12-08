package core

type Side uint8

// 0 = Invalid, 1 = Debit, 2 = Credit
const (
	Debit Side = iota + 1
	Credit
)

func (s Side) IsValid() bool {
	return s == Debit || s == Credit
}

func (s Side) Opposite() (Side, error) {
	switch s {
	case Debit:
		return Credit, nil
	case Credit:
		return Debit, nil
	default:
		return 0, &DomainError{
			Message: "Invalid! Neither Debit or Credit provided..",
			Kind:    ErrValidation,
		}
	}
}

func (s Side) String() string {
	switch s {
	case Debit:
		return "Debit"
	case Credit:
		return "Credit"
	default:
		return "Invalid account side"
	}
}
