package cipher

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

const (
	phrase = "staff update garment toy tornado bamboo wrap sign skin spike oak toddler harvest void slow champion push spread exercise giraffe citizen check reject wagon"
	// legacy was produced by the original implementation; it must keep decrypting.
	legacy = "ImpGrFNZik8V/8ikw8ZWjGUNEbLYtgVqbpKycZ4DDbA2CRxAkdMF/1AhwSmTyP3br1epJNoIof/45Lqj1DEaxHNIA2dSWMEEPeCUV/URhJ6pTp6wFVnjUGE+atGDpX0dua+wpYSitFXMaKpQOFU05BVHDVblI8KzCYP3FV7XnSXpy1vdmD1kip2YqhZ6YrJ4EbzThvIids3FImv/iymUTEvh5U/WDQhd8/kMPUhCk5Z6NlL6o5hxudIUseHQhd4pZGA0he5upw=="
)

func TestSealOpenRoundTrip(t *testing.T) {
	for _, msg := range []string{phrase, "x", "ünïcødé 🔐", strings.Repeat("a", 4096)} {
		sealed, err := Seal("password123", []byte(msg))
		if err != nil {
			t.Fatalf("Seal: %v", err)
		}
		got, err := Open("password123", sealed)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		if string(got) != msg {
			t.Fatalf("round trip mismatch: got %q want %q", got, msg)
		}
	}
}

func TestSealLayout(t *testing.T) {
	sealed, err := Seal("pw", []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		t.Fatalf("not std base64: %v", err)
	}
	if want := NonceSize + len("hello") + TagSize + SaltSize; len(raw) != want {
		t.Fatalf("raw length = %d, want %d", len(raw), want)
	}
}

func TestSealIsRandomized(t *testing.T) {
	a, _ := Seal("pw", []byte("same"))
	b, _ := Seal("pw", []byte("same"))
	if a == b {
		t.Fatal("two encryptions of the same input must differ (random salt/nonce)")
	}
}

func TestOpenLegacyCiphertext(t *testing.T) {
	got, err := Open("password123", legacy)
	if err != nil {
		t.Fatalf("Open legacy: %v", err)
	}
	if string(got) != phrase {
		t.Fatalf("got %q", got)
	}
}

func TestOpenToleratesWhitespace(t *testing.T) {
	wrapped := "  " + legacy[:40] + "\n" + legacy[40:90] + "\r\n\t" + legacy[90:] + "\n"
	if _, err := Open("password123", wrapped); err != nil {
		t.Fatalf("Open wrapped: %v", err)
	}
}

func TestOpenWrongPassword(t *testing.T) {
	if _, err := Open("wrong", legacy); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("err = %v, want ErrAuthentication", err)
	}
}

func TestOpenTampered(t *testing.T) {
	raw, _ := base64.StdEncoding.DecodeString(legacy)
	raw[NonceSize+3] ^= 0x01
	if _, err := Open("password123", base64.StdEncoding.EncodeToString(raw)); !errors.Is(err, ErrAuthentication) {
		t.Fatalf("err = %v, want ErrAuthentication", err)
	}
}

func TestOpenMalformed(t *testing.T) {
	cases := map[string]string{
		"empty":       "",
		"not base64":  "this is a plain seed phrase",
		"too short":   base64.StdEncoding.EncodeToString(make([]byte, NonceSize+TagSize+SaltSize-1)),
		"url base64":  "_-_-",
		"single byte": "AA==",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Open("pw", in); !errors.Is(err, ErrMalformed) {
				t.Fatalf("err = %v, want ErrMalformed", err)
			}
		})
	}
}

func TestLooksSealed(t *testing.T) {
	if !LooksSealed(legacy) {
		t.Fatal("legacy ciphertext should look sealed")
	}
	if LooksSealed(phrase) {
		t.Fatal("plain phrase should not look sealed")
	}
}

func TestDeriveKeyDeterministic(t *testing.T) {
	salt := []byte("0123456789abcdef")
	a, err := DeriveKey("pw", salt)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := DeriveKey("pw", salt)
	c, _ := DeriveKey("pw2", salt)
	if len(a) != KeySize || string(a) != string(b) || string(a) == string(c) {
		t.Fatal("DeriveKey must be deterministic, 32 bytes and password dependent")
	}
}
