// Package control holds the embed (hide in image) use case.
package control

import (
	"bytes"
	"errors"
	"io"
	"strings"

	encrypt "github.com/audryus/steganocc/encrypt/control"
	"github.com/audryus/steganocc/entity/cipher"
	"github.com/audryus/steganocc/entity/problem"
	"github.com/audryus/steganocc/entity/stego"
)

// MaxPixels bounds the cover image size (decompression-bomb protection).
const MaxPixels = 25_000_000

// Mode tells how the secret should be treated.
type Mode string

const (
	// ModeEncrypt encrypts the secret with the password before hiding it (default).
	ModeEncrypt Mode = "encrypt"
	// ModeSealed hides text that was already produced by Encrypt.
	ModeSealed Mode = "sealed"
)

// ParseMode returns the mode for a form value, defaulting to ModeEncrypt.
func ParseMode(s string) Mode {
	if Mode(s) == ModeSealed {
		return ModeSealed
	}
	return ModeEncrypt
}

// Validation problems shown to users.
var (
	ErrImageRequired = problem.Error("Choose a cover image (PNG or JPEG).")
	ErrNotSealed     = problem.Error("That text wasn't produced by Encrypt. Choose “Encrypt it for me” and set a password.")
)

// Input is what the user submits to hide a secret in an image.
type Input struct {
	Mode     Mode
	Secret   string
	Password string
	Confirm  string
	Image    io.Reader // nil when no file was uploaded
}

func (in Input) validate() error {
	var errs []error
	if in.Mode == ModeSealed {
		if err := encrypt.ValidateSecret(in.Secret); err != nil {
			errs = append(errs, err)
		} else if !cipher.LooksSealed(in.Secret) {
			errs = append(errs, ErrNotSealed)
		}
	} else {
		errs = append(errs, encrypt.Input{Password: in.Password, Confirm: in.Confirm, Secret: in.Secret}.Validate())
	}
	if in.Image == nil {
		errs = append(errs, ErrImageRequired)
	}
	return errors.Join(errs...)
}

// Embed validates the input, encrypts the secret when needed, and returns a PNG
// with the encrypted text hidden in it.
func Embed(in Input) (*bytes.Buffer, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}

	sealed := strings.TrimSpace(in.Secret)
	if in.Mode != ModeSealed {
		var err error
		sealed, err = encrypt.Encrypt(encrypt.Input{Password: in.Password, Confirm: in.Confirm, Secret: in.Secret})
		if err != nil {
			return nil, err
		}
	} else {
		// normalise hard-wrapped pastes so the payload is canonical base64
		sealed = strings.Join(strings.Fields(sealed), "")
	}

	cover, err := stego.Decode(in.Image, MaxPixels)
	if err != nil {
		return nil, err
	}
	out, err := stego.Embed(cover, []byte(sealed))
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := stego.EncodePNG(&buf, out); err != nil {
		return nil, err
	}
	return &buf, nil
}

// OutputName returns the download name for an uploaded file name: the base
// name with a .png extension, restricted to a safe character set.
func OutputName(uploaded string) string {
	name := uploaded
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		name = name[:i]
	}
	name = strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			return r
		case r == ' ' || r == '.':
			return '-'
		}
		return -1
	}, name)
	name = strings.Trim(name, "-")
	if len(name) > 80 {
		name = name[:80]
	}
	if name == "" {
		name = "image"
	}
	return name + "-stegano.png"
}
