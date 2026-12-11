package core

import (
	"fmt"
	"strings"
)

type Account struct {
	name        string
	accountType AccountType
}

func NewAccount(name string, accountType AccountType) (Account, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return Account{}, &DomainError{
			Message: "Account name cannot be empty",
			Kind:    ErrValidation,
		}
	}

	splitName := strings.Split(trimmedName, ":")
	for i, v := range splitName {
		trimmedSlice := strings.TrimSpace(v)

		if trimmedSlice == "" {
			return Account{}, &DomainError{
				Message: fmt.Sprintf("Error in account name structure. Found '%v' in '%v'", v, trimmedName),
				Kind:    ErrValidation,
			}
		}

		splitName[i] = trimmedSlice
	}

	if !accountType.IsValid() {
		return Account{}, &DomainError{
			Message: fmt.Sprintf("Invalid account type provided: %v", accountType),
			Kind:    ErrValidation,
		}
	}

	return Account{
		name:        strings.Join(splitName, ":"),
		accountType: accountType,
	}, nil
}

func (a Account) Name() string {
	return a.name
}

func (a Account) Type() AccountType {
	return a.accountType
}
