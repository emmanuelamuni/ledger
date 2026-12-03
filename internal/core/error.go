package core

type ErrorType string

const (
	ErrValidation       ErrorType = "VALIDATION_ERROR"
	ErrNotFound         ErrorType = "NOT_FOUND"
	ErrUnauthorized     ErrorType = "UNAUTHORIZED"
	ErrConflict         ErrorType = "CONFLICT"
	ErrCurrencyMismatch ErrorType = "CURRENCY_MISMATCH"
)

type DomainError struct {
	Message string
	Kind    ErrorType
}

func (e *DomainError) Error() string {
	return e.Message
}
