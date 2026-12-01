// Package control holds the decrypt (reveal) use case.
package control

import (
	"errors"
	"io"
	"strings"

	"github.com/audryus/steganocc/entity/cipher"
	"github.com/audryus/steganocc/entity/problem"
	"github.com/audryus/steganocc/entity/stego"
)

// MaxPixels bounds the uploaded image size (decompression-bomb protection).
const MaxPixels = 25_000_000

// Validation problems shown to users.
var (
	ErrPasswordRequired = problem.Error("Enter the password used to encrypt the secret.")
	ErrNothingToDecrypt = problem.Error("Add an image with a hidden message, or paste an encrypted text.")
)

// Input is what the user submits to reveal a secret. Either Text or Image (or
// both) must be provided.
type Input struct {
	Password string
	Text     string
	Image    io.Reader // nil when no file was uploaded
}

// Outcome is the result of decrypting one source.
type Outcome struct {
	Secret string
	Err    error
}

// OK reports whether the source was decrypted.
func (o *Outcome) OK() bool { return o != nil && o.Err == nil }

// Result holds one outcome per provided source; a nil field means the source
// was not provided.
type Result struct {
	Text  *Outcome
	Image *Outcome
}

// Decrypt validates the input and decrypts every provided source
// independently, so a failure in one does not hide the other's result.
func Decrypt(in Input) (Result, error) {
	text := strings.TrimSpace(in.Text)

	var errs []error
	if in.Password == "" {
		errs = append(errs, ErrPasswordRequired)
	}
	if text == "" && in.Image == nil {
		errs = append(errs, ErrNothingToDecrypt)
	}
	if err := errors.Join(errs...); err != nil {
		return Result{}, err
	}

	var res Result
	if text != "" {
		res.Text = outcome(cipher.Open(in.Password, text))
	}
	if in.Image != nil {
		res.Image = outcome(decryptImage(in.Password, in.Image))
	}
	return res, nil
}

func decryptImage(password string, r io.Reader) ([]byte, error) {
	img, err := stego.Decode(r, MaxPixels)
	if err != nil {
		return nil, err
	}
	payload, err := stego.Extract(img)
	if err != nil {
		return nil, err
	}
	plain, err := cipher.Open(password, string(payload))
	if errors.Is(err, cipher.ErrMalformed) {
		// LSB noise that happened to look like a length header.
		return nil, stego.ErrNoPayload
	}
	return plain, err
}

func outcome(plain []byte, err error) *Outcome {
	if err != nil {
		return &Outcome{Err: err}
	}
	return &Outcome{Secret: string(plain)}
}
