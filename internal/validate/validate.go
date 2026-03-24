package validate

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Email returns an error if the address is not a valid email.
func Email(email string) error {
	if !emailRe.MatchString(strings.TrimSpace(email)) {
		return errors.New("invalid email address")
	}
	return nil
}

// Password returns an error if the password does not satisfy the min/max length
// constraints.  Pass maxLength ≤ 0 to skip the upper bound check.
func Password(password string, minLength, maxLength int) error {
	if len(password) < minLength {
		return fmt.Errorf("password must be at least %d characters", minLength)
	}
	if maxLength > 0 && len(password) > maxLength {
		return fmt.Errorf("password must be at most %d characters", maxLength)
	}
	return nil
}
