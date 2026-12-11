package core

type ErrorType string

type DomainError struct {
	Message string
	Kind    ErrorType
}

const (
	ErrValidation       ErrorType = "VALIDATION_ERROR"
	ErrNotFound         ErrorType = "NOT_FOUND"
	ErrUnauthorized     ErrorType = "UNAUTHORIZED"
	ErrConflict         ErrorType = "CONFLICT"
	ErrCurrencyMismatch ErrorType = "CURRENCY_MISMATCH"
	ErrUnbalanced       ErrorType = "UNBALANCED"
)

func (e ErrorType) Error() string {
	return string(e)
}

func (e *DomainError) Error() string {
	return e.Message
}

func (e *DomainError) Unwrap() error {
	return e.Kind
}
