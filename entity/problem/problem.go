// Package problem turns domain errors into messages that are safe to show to users.
package problem

import (
	"errors"

	"github.com/audryus/steganocc/entity/cipher"
	"github.com/audryus/steganocc/entity/stego"
)

// Error is a validation failure whose text is written for end users.
type Error string

func (e Error) Error() string { return string(e) }

// known maps domain sentinel errors to user-facing text.
var known = []struct {
	err error
	msg string
}{
	{cipher.ErrAuthentication, "Wrong password, or the data was modified. Double-check the password and try again."},
	{cipher.ErrMalformed, "That text is not a Stegano.cc encrypted message. Paste the full text produced by Encrypt."},
	{stego.ErrUnsupportedImage, "We couldn't read that image. Use a PNG or JPEG file."},
	{stego.ErrImageTooLarge, "That image has too many pixels. Try one under 25 megapixels."},
	{stego.ErrPayloadTooLarge, "Your message doesn't fit in that image. Use a larger image or a shorter message."},
	{stego.ErrEmptyPayload, "There is nothing to hide. Enter a secret first."},
	{stego.ErrNoPayload, "No hidden message was found in that image. Make sure it's the original PNG produced by Hide (social networks and chat apps re-compress images and destroy the hidden data)."},
}

// Messages returns user-facing messages for err and whether every part of err
// was recognised. Unrecognised errors are reported with a generic message so
// internal details never leak; callers should log them.
func Messages(err error) (msgs []string, ok bool) {
	if err == nil {
		return nil, true
	}
	ok = true
	for _, e := range flatten(err) {
		if msg, found := message(e); found {
			msgs = append(msgs, msg)
			continue
		}
		ok = false
	}
	if !ok && len(msgs) == 0 {
		msgs = append(msgs, "Something went wrong on our side. Please try again.")
	}
	return msgs, ok
}

// Message is like Messages but returns a single line.
func Message(err error) string {
	msgs, _ := Messages(err)
	if len(msgs) == 0 {
		return ""
	}
	return msgs[0]
}

func message(err error) (string, bool) {
	var p Error
	if errors.As(err, &p) {
		return string(p), true
	}
	for _, k := range known {
		if errors.Is(err, k.err) {
			return k.msg, true
		}
	}
	return "", false
}

// flatten expands errors.Join trees into their leaves.
func flatten(err error) []error {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		var out []error
		for _, e := range j.Unwrap() {
			out = append(out, flatten(e)...)
		}
		return out
	}
	return []error{err}
}
