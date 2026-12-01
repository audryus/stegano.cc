package control

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"testing"

	encrypt "github.com/audryus/steganocc/encrypt/control"
	"github.com/audryus/steganocc/entity/cipher"
	"github.com/audryus/steganocc/entity/stego"
)

const phrase = "staff update garment toy tornado bamboo wrap sign skin spike oak toddler harvest void slow champion push spread exercise giraffe citizen check reject wagon"

func coverPNG(t *testing.T, w, h int) *bytes.Reader {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = uint8(i * 31)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func reveal(t *testing.T, out *bytes.Buffer, password string) string {
	t.Helper()
	img, err := stego.Decode(bytes.NewReader(out.Bytes()), 0)
	if err != nil {
		t.Fatalf("output is not a readable image: %v", err)
	}
	payload, err := stego.Extract(img)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	plain, err := cipher.Open(password, string(payload))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return string(plain)
}

func TestEmbedEncryptMode(t *testing.T) {
	out, err := Embed(Input{Mode: ModeEncrypt, Secret: phrase, Password: "password123", Confirm: "password123", Image: coverPNG(t, 64, 64)})
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if !bytes.HasPrefix(out.Bytes(), []byte("\x89PNG")) {
		t.Fatal("output must be a PNG")
	}
	if got := reveal(t, out, "password123"); got != phrase {
		t.Fatalf("got %q", got)
	}
}

func TestEmbedSealedMode(t *testing.T) {
	sealed, err := encrypt.Encrypt(encrypt.Input{Password: "password123", Confirm: "password123", Secret: phrase})
	if err != nil {
		t.Fatal(err)
	}
	wrapped := sealed[:30] + "\n" + sealed[30:] + "\n"
	out, err := Embed(Input{Mode: ModeSealed, Secret: wrapped, Image: coverPNG(t, 64, 64)})
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if got := reveal(t, out, "password123"); got != phrase {
		t.Fatalf("got %q", got)
	}
}

func TestEmbedRealJPEG(t *testing.T) {
	f, err := os.Open("testdata/cover.jpg")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out, err := Embed(Input{Secret: phrase, Password: "password123", Confirm: "password123", Image: f})
	if err != nil {
		t.Fatalf("Embed: %v", err)
	}
	if got := reveal(t, out, "password123"); got != phrase {
		t.Fatalf("got %q", got)
	}
}

func TestEmbedValidation(t *testing.T) {
	cases := []struct {
		name string
		in   Input
		want []error
	}{
		{"no image", Input{Secret: phrase, Password: "password123", Confirm: "password123"}, []error{ErrImageRequired}},
		{"everything missing", Input{}, []error{encrypt.ErrPasswordRequired, encrypt.ErrSecretRequired, ErrImageRequired}},
		{"sealed mode with plain text", Input{Mode: ModeSealed, Secret: phrase, Image: bytes.NewReader(nil)}, []error{ErrNotSealed}},
		{"sealed mode empty", Input{Mode: ModeSealed, Image: bytes.NewReader(nil)}, []error{encrypt.ErrSecretRequired}},
		{"password mismatch", Input{Secret: "x", Password: "password123", Confirm: "nope", Image: bytes.NewReader(nil)}, []error{encrypt.ErrPasswordMismatch}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Embed(tc.in)
			for _, w := range tc.want {
				if !errors.Is(err, w) {
					t.Fatalf("err = %v, want it to contain %v", err, w)
				}
			}
		})
	}
}

func TestEmbedImageErrors(t *testing.T) {
	base := Input{Secret: phrase, Password: "password123", Confirm: "password123"}

	base.Image = bytes.NewReader([]byte("not an image"))
	if _, err := Embed(base); !errors.Is(err, stego.ErrUnsupportedImage) {
		t.Fatalf("garbage: err = %v", err)
	}

	base.Image = coverPNG(t, 10, 10) // far too small for a ~250 byte ciphertext
	if _, err := Embed(base); !errors.Is(err, stego.ErrPayloadTooLarge) {
		t.Fatalf("small: err = %v", err)
	}
}

func TestParseMode(t *testing.T) {
	if ParseMode("sealed") != ModeSealed || ParseMode("encrypt") != ModeEncrypt || ParseMode("") != ModeEncrypt || ParseMode("weird") != ModeEncrypt {
		t.Fatal("ParseMode mismatch")
	}
}

func TestOutputName(t *testing.T) {
	cases := map[string]string{
		"photo.jpg":             "photo-stegano.png",
		"photo.jpeg":            "photo-stegano.png", // old code produced "photo..png"
		"a.png":                 "a-stegano.png",     // old code panicked on names < 4 chars without .png
		"x":                     "x-stegano.png",
		"":                      "image-stegano.png",
		".hidden":               "hidden-stegano.png",
		"../../etc/passwd":      "passwd-stegano.png",
		`C:\Users\me\cat 1.PNG`: "cat-1-stegano.png",
		"\"quoted\";evil.png":   "quotedevil-stegano.png",
		"ünïcødé.png":           "ncd-stegano.png",
		"my.holiday.photo.webp": "my-holiday-photo-stegano.png",
	}
	for in, want := range cases {
		if got := OutputName(in); got != want {
			t.Errorf("OutputName(%q) = %q, want %q", in, got, want)
		}
	}
}
