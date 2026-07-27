package domain

import (
	"fmt"
	"strings"
)

// Currency is an ISO 4217 alphabetic currency code.
type Currency string

func ParseCurrency(value string) (Currency, error) {
	code := strings.ToUpper(strings.TrimSpace(value))
	if len(code) != 3 {
		return "", fmt.Errorf("currency must be a three-letter ISO 4217 code")
	}
	for _, char := range code {
		if char < 'A' || char > 'Z' {
			return "", fmt.Errorf("currency must contain only A-Z")
		}
	}
	return Currency(code), nil
}
