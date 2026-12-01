// Package control holds the encrypt use case.
package control

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/audryus/steganocc/entity/cipher"
	"github.com/audryus/steganocc/entity/problem"
)

const (
	// MinPasswordLength is enforced for every new encryption.
	MinPasswordLength = 8
	// MaxSecretLength bounds the secret, in characters.
	MaxSecretLength = 4096
)

// Validation problems shown to users.
var (
	ErrPasswordRequired = problem.Error("Enter a password.")
	ErrPasswordTooShort = problem.Error("Use a password with at least 8 characters.")
	ErrPasswordMismatch = problem.Error("The two passwords don't match.")
	ErrSecretRequired   = problem.Error("Enter the secret you want to protect.")
	ErrSecretTooLong    = problem.Error("Your secret is too long (4096 characters max).")
)

// Input is what the user submits to encrypt a secret.
type Input struct {
	Password string
	Confirm  string
	Secret   string
}

// Validate checks the input and returns every problem found, joined.
func (in Input) Validate() error {
	var errs []error
	switch {
	case in.Password == "":
		errs = append(errs, ErrPasswordRequired)
	case utf8.RuneCountInString(in.Password) < MinPasswordLength:
		errs = append(errs, ErrPasswordTooShort)
	case in.Confirm != in.Password:
		errs = append(errs, ErrPasswordMismatch)
	}
	errs = append(errs, ValidateSecret(in.Secret))
	return errors.Join(errs...)
}

// ValidateSecret checks the secret alone.
func ValidateSecret(secret string) error {
	secret = strings.TrimSpace(secret)
	switch {
	case secret == "":
		return ErrSecretRequired
	case utf8.RuneCountInString(secret) > MaxSecretLength:
		return ErrSecretTooLong
	}
	return nil
}

// Encrypt validates the input and returns the encrypted secret as base64 text.
// Leading and trailing whitespace of the secret is ignored.
func Encrypt(in Input) (string, error) {
	if err := in.Validate(); err != nil {
		return "", err
	}
	return cipher.Seal(in.Password, []byte(strings.TrimSpace(in.Secret)))
}
