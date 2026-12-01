package control

import (
	"errors"
	"strings"
	"testing"

	"github.com/audryus/steganocc/entity/cipher"
)

const phrase = "staff update garment toy tornado bamboo wrap sign skin spike oak toddler harvest void slow champion push spread exercise giraffe citizen check reject wagon"

func TestEncryptRoundTrip(t *testing.T) {
	out, err := Encrypt(Input{Password: "password123", Confirm: "password123", Secret: "  " + phrase + "\n"})
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	plain, err := cipher.Open("password123", out)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if string(plain) != phrase {
		t.Fatalf("secret should be trimmed, got %q", plain)
	}
}

func TestEncryptValidation(t *testing.T) {
	cases := []struct {
		name string
		in   Input
		want []error
	}{
		{"everything missing", Input{}, []error{ErrPasswordRequired, ErrSecretRequired}},
		// regression: the old handler checked the password twice and never the secret
		{"secret missing", Input{Password: "password123", Confirm: "password123"}, []error{ErrSecretRequired}},
		{"whitespace secret", Input{Password: "password123", Confirm: "password123", Secret: " \n\t"}, []error{ErrSecretRequired}},
		{"short password", Input{Password: "1234567", Confirm: "1234567", Secret: "x"}, []error{ErrPasswordTooShort}},
		{"mismatch", Input{Password: "password123", Confirm: "password124", Secret: "x"}, []error{ErrPasswordMismatch}},
		{"too long", Input{Password: "password123", Confirm: "password123", Secret: strings.Repeat("é", MaxSecretLength+1)}, []error{ErrSecretTooLong}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Encrypt(tc.in)
			for _, w := range tc.want {
				if !errors.Is(err, w) {
					t.Fatalf("err = %v, want it to contain %v", err, w)
				}
			}
		})
	}
}

func TestEncryptBoundaries(t *testing.T) {
	// multi-byte characters count as one each
	if _, err := Encrypt(Input{Password: "ééééàààà", Confirm: "ééééàààà", Secret: strings.Repeat("é", MaxSecretLength)}); err != nil {
		t.Fatalf("limits should be inclusive and rune based: %v", err)
	}
}
