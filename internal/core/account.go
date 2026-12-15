package core

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Account struct {
	name        string
	accountType AccountType
}

// Takes provided account name split at index 0
// Convert to title case to match predefined account types
func formatAcctType(acctType string) string {
	if acctType == "" {
		return acctType
	}

	rn, size := utf8.DecodeRuneInString(acctType)
	upper := string(unicode.ToUpper(rn))
	lower := strings.ToLower(acctType[size:])

	return upper + lower
}

func NewAccount(name string) (Account, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return Account{}, &DomainError{
			Message: "Account name cannot be empty",
			Kind:    ErrValidation,
		}
	}

	var accountType AccountType
	splitName := strings.Split(trimmedName, ":")

	for i, v := range splitName {
		trimmedSlice := strings.TrimSpace(v)

		if i == 0 {
			trimmedSlice = formatAcctType(trimmedSlice)
			aT, ok := validAccountTypes[trimmedSlice]

			if !ok {
				return Account{}, &DomainError{
					Message: fmt.Sprintf("Account name does not begin with a valid account type. Provided: %v", trimmedSlice),
					Kind:    ErrValidation,
				}
			}
			accountType = aT
		}

		if trimmedSlice == "" {
			return Account{}, &DomainError{
				Message: fmt.Sprintf("Error in account name structure. Found '%v' in '%v'", v, trimmedName),
				Kind:    ErrValidation,
			}
		}

		splitName[i] = trimmedSlice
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
