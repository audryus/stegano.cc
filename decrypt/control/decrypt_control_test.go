package control

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"testing"

	"github.com/audryus/steganocc/entity/cipher"
	"github.com/audryus/steganocc/entity/stego"
)

const (
	phrase = "staff update garment toy tornado bamboo wrap sign skin spike oak toddler harvest void slow champion push spread exercise giraffe citizen check reject wagon"
	legacy = "ImpGrFNZik8V/8ikw8ZWjGUNEbLYtgVqbpKycZ4DDbA2CRxAkdMF/1AhwSmTyP3br1epJNoIof/45Lqj1DEaxHNIA2dSWMEEPeCUV/URhJ6pTp6wFVnjUGE+atGDpX0dua+wpYSitFXMaKpQOFU05BVHDVblI8KzCYP3FV7XnSXpy1vdmD1kip2YqhZ6YrJ4EbzThvIids3FImv/iymUTEvh5U/WDQhd8/kMPUhCk5Z6NlL6o5hxudIUseHQhd4pZGA0he5upw=="
)

func open(t *testing.T, path string) *os.File {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// Images produced by the pre-refactor version must keep working.
func TestDecryptLegacyImages(t *testing.T) {
	for _, path := range []string{"testdata/legacy_png_cover.png", "testdata/legacy_jpeg_cover.png"} {
		t.Run(path, func(t *testing.T) {
			res, err := Decrypt(Input{Password: "password123", Image: open(t, path)})
			if err != nil {
				t.Fatal(err)
			}
			if !res.Image.OK() || res.Image.Secret != phrase {
				t.Fatalf("image outcome = %+v", res.Image)
			}
			if res.Text != nil {
				t.Fatal("text was not provided, outcome must be nil")
			}
		})
	}
}

// Regression for the production panic (index out of range when no file was
// uploaded): text only must work and never touch the image path.
func TestDecryptTextOnly(t *testing.T) {
	res, err := Decrypt(Input{Password: "password123", Text: "\n" + legacy + "  "})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Text.OK() || res.Text.Secret != phrase {
		t.Fatalf("text outcome = %+v", res.Text)
	}
	if res.Image != nil {
		t.Fatal("image was not provided, outcome must be nil")
	}
}

func TestDecryptBothSourcesIndependently(t *testing.T) {
	res, err := Decrypt(Input{Password: "password123", Text: "garbage", Image: open(t, "testdata/legacy_png_cover.png")})
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(res.Text.Err, cipher.ErrMalformed) {
		t.Fatalf("text err = %v", res.Text.Err)
	}
	if !res.Image.OK() || res.Image.Secret != phrase {
		t.Fatalf("a bad text must not hide the image result: %+v", res.Image)
	}
}

func TestDecryptWrongPassword(t *testing.T) {
	res, err := Decrypt(Input{Password: "wrong-password", Text: legacy, Image: open(t, "testdata/legacy_png_cover.png")})
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(res.Text.Err, cipher.ErrAuthentication) || !errors.Is(res.Image.Err, cipher.ErrAuthentication) {
		t.Fatalf("got text=%v image=%v", res.Text.Err, res.Image.Err)
	}
}

func TestDecryptValidation(t *testing.T) {
	if _, err := Decrypt(Input{}); !errors.Is(err, ErrPasswordRequired) || !errors.Is(err, ErrNothingToDecrypt) {
		t.Fatalf("err = %v", err)
	}
	if _, err := Decrypt(Input{Password: "x", Text: "   "}); !errors.Is(err, ErrNothingToDecrypt) {
		t.Fatalf("whitespace only: err = %v", err)
	}
}

func TestDecryptImageWithoutPayload(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 50, 50))); err != nil {
		t.Fatal(err)
	}
	res, err := Decrypt(Input{Password: "x", Image: &buf})
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(res.Image.Err, stego.ErrNoPayload) {
		t.Fatalf("err = %v", res.Image.Err)
	}
}

// A payload that is not base64 (LSB noise passing the length check) is
// reported as "no hidden message", not as a malformed ciphertext.
func TestDecryptImageWithNonCiphertextPayload(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 50, 50))
	out, err := stego.Embed(img, []byte("plain text, not encrypted"))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := stego.EncodePNG(&buf, out); err != nil {
		t.Fatal(err)
	}
	res, _ := Decrypt(Input{Password: "x", Image: &buf})
	if !errors.Is(res.Image.Err, stego.ErrNoPayload) {
		t.Fatalf("err = %v", res.Image.Err)
	}
}

func TestDecryptGarbageImage(t *testing.T) {
	res, _ := Decrypt(Input{Password: "x", Image: bytes.NewReader([]byte("nope"))})
	if !errors.Is(res.Image.Err, stego.ErrUnsupportedImage) {
		t.Fatalf("err = %v", res.Image.Err)
	}
}

func TestOutcomeOKNil(t *testing.T) {
	var o *Outcome
	if o.OK() {
		t.Fatal("nil outcome is not OK")
	}
}
