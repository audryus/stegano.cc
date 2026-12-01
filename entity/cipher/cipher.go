// Package cipher implements the password-based encryption used by stegano.cc.
//
// Wire format (must stay stable, existing ciphertexts depend on it):
//
//	base64std( nonce[12] || AES-256-GCM(ciphertext+tag) || salt[16] )
//
// The key is derived with PBKDF2-HMAC-SHA256 (100 000 iterations, 32 bytes).
package cipher

import (
	"crypto/aes"
	stdcipher "crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

const (
	// SaltSize is the size, in bytes, of the random PBKDF2 salt appended to the ciphertext.
	SaltSize = 16
	// NonceSize is the AES-GCM standard nonce size.
	NonceSize = 12
	// TagSize is the AES-GCM authentication tag size.
	TagSize = 16
	// KeySize selects AES-256.
	KeySize = 32
	// Iterations is the PBKDF2 work factor. Changing it breaks existing ciphertexts.
	Iterations = 100_000

	// overhead is the number of raw bytes added on top of the plaintext.
	overhead = NonceSize + TagSize + SaltSize
)

var (
	// ErrMalformed is returned when the input is not a stegano.cc ciphertext.
	ErrMalformed = errors.New("cipher: malformed ciphertext")
	// ErrAuthentication is returned when the password is wrong or the data was tampered with.
	ErrAuthentication = errors.New("cipher: wrong password or corrupted data")
)

// DeriveKey derives a 32-byte AES key from password and salt.
func DeriveKey(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, Iterations, KeySize)
}

// Seal encrypts plaintext with password and returns the base64 encoded result.
func Seal(password string, plaintext []byte) (string, error) {
	salt := make([]byte, SaltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("cipher: generate salt: %w", err)
	}

	gcm, err := newGCM(password, salt)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, NonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("cipher: generate nonce: %w", err)
	}

	out := make([]byte, 0, len(plaintext)+overhead)
	out = append(out, nonce...)
	out = gcm.Seal(out, nonce, plaintext, nil)
	out = append(out, salt...)

	return base64.StdEncoding.EncodeToString(out), nil
}

// Open decrypts a value produced by Seal.
func Open(password, encoded string) ([]byte, error) {
	raw, err := decode(encoded)
	if err != nil {
		return nil, err
	}

	salt := raw[len(raw)-SaltSize:]
	nonce := raw[:NonceSize]
	sealed := raw[NonceSize : len(raw)-SaltSize]

	gcm, err := newGCM(password, salt)
	if err != nil {
		return nil, err
	}

	plaintext, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		return nil, ErrAuthentication
	}
	return plaintext, nil
}

// LooksSealed reports whether s has the shape of a Seal output. It does not
// verify authenticity (that needs the password).
func LooksSealed(s string) bool {
	_, err := decode(s)
	return err == nil
}

var lineBreaks = strings.NewReplacer("\r", "", "\n", "", "\t", "")

func decode(encoded string) ([]byte, error) {
	// Tolerate surrounding whitespace and hard-wrapped lines from copy/paste,
	// but not inner spaces: base64 never has them while seed phrases do.
	encoded = lineBreaks.Replace(strings.TrimSpace(encoded))
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) < overhead {
		return nil, ErrMalformed
	}
	return raw, nil
}

func newGCM(password string, salt []byte) (stdcipher.AEAD, error) {
	key, err := DeriveKey(password, salt)
	if err != nil {
		return nil, fmt.Errorf("cipher: derive key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("cipher: new block: %w", err)
	}
	gcm, err := stdcipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("cipher: new gcm: %w", err)
	}
	return gcm, nil
}
