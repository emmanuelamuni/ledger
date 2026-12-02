package core

type ErrorType string

const (
	VALIDATION_ERROR ErrorType = "VALIDATION_ERROR"
	NOT_FOUND_ERROR ErrorType = "NOT_FOUND"
	UNAUTHORIZED_ERROR ErrorType = "UNAUTHORIZED"
	CONFLICT_ERROR ErrorType = "CONFLICT"
)

type DomainError struct {
	Message string
	Kind ErrorType
}

func (e *DomainError) Error() string {
	return e.Message
}
