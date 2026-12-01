package problem

import (
	"errors"
	"fmt"
	"testing"

	"github.com/audryus/steganocc/entity/cipher"
	"github.com/audryus/steganocc/entity/stego"
)

func TestMessagesNil(t *testing.T) {
	msgs, ok := Messages(nil)
	if msgs != nil || !ok {
		t.Fatalf("got %v %v", msgs, ok)
	}
}

func TestMessagesJoinedProblems(t *testing.T) {
	err := errors.Join(Error("a"), Error("b"))
	msgs, ok := Messages(err)
	if !ok || len(msgs) != 2 || msgs[0] != "a" || msgs[1] != "b" {
		t.Fatalf("got %v %v", msgs, ok)
	}
}

func TestMessagesKnownSentinels(t *testing.T) {
	for _, e := range []error{cipher.ErrAuthentication, cipher.ErrMalformed, stego.ErrNoPayload, stego.ErrPayloadTooLarge, stego.ErrImageTooLarge, stego.ErrUnsupportedImage, stego.ErrEmptyPayload} {
		wrapped := fmt.Errorf("context: %w", e)
		msgs, ok := Messages(wrapped)
		if !ok || len(msgs) != 1 || msgs[0] == "" || msgs[0] == e.Error() {
			t.Fatalf("%v: got %v %v", e, msgs, ok)
		}
	}
}

func TestMessagesUnknownIsGeneric(t *testing.T) {
	msgs, ok := Messages(errors.New("open /secret/path: permission denied"))
	if ok || len(msgs) != 1 || msgs[0] != "Something went wrong on our side. Please try again." {
		t.Fatalf("got %v %v", msgs, ok)
	}
}

func TestMessagesMixedKeepsKnown(t *testing.T) {
	msgs, ok := Messages(errors.Join(Error("visible"), errors.New("internal")))
	if ok || len(msgs) != 1 || msgs[0] != "visible" {
		t.Fatalf("got %v %v", msgs, ok)
	}
}

func TestMessage(t *testing.T) {
	if Message(nil) != "" || Message(Error("x")) != "x" {
		t.Fatal("Message mismatch")
	}
}
