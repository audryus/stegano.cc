package stego

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"strings"
	"testing"
)

func noisy(w, h int) *image.RGBA {
	r := rand.New(rand.NewPCG(1, 2))
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = uint8(r.IntN(256))
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	return img
}

func pngRoundTrip(t *testing.T, img image.Image) image.Image {
	t.Helper()
	var buf bytes.Buffer
	if err := EncodePNG(&buf, img); err != nil {
		t.Fatal(err)
	}
	out, err := Decode(&buf, 0)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func covers(t *testing.T) map[string]image.Image {
	t.Helper()
	nrgba := image.NewNRGBA(image.Rect(0, 0, 64, 48))
	for i := range nrgba.Pix {
		nrgba.Pix[i] = uint8(i * 7)
		if i%4 == 3 {
			nrgba.Pix[i] = uint8([]int{0, 1, 128, 255}[(i/4)%4]) // incl. fully transparent
		}
	}

	pal := image.NewPaletted(image.Rect(0, 0, 64, 48), color.Palette{color.Black, color.White, color.RGBA{200, 10, 40, 255}})
	for i := range pal.Pix {
		pal.Pix[i] = uint8(i % 3)
	}

	gray := image.NewGray(image.Rect(0, 0, 64, 48))
	for i := range gray.Pix {
		gray.Pix[i] = uint8(i)
	}

	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, noisy(64, 48), &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	jpg, err := Decode(&jb, 0)
	if err != nil {
		t.Fatal(err)
	}

	sub := noisy(100, 100).SubImage(image.Rect(10, 20, 74, 68))

	return map[string]image.Image{
		"rgba opaque":       noisy(64, 48),
		"nrgba transparent": nrgba,
		"paletted":          pal,
		"gray":              gray,
		"jpeg ycbcr":        jpg,
		"sub image offset":  sub,
	}
}

func TestEmbedExtractRoundTrip(t *testing.T) {
	payload := []byte("ImpGrFNZik8V/8ikw8ZWjGUNEbLYtgVqbpKycZ4DDbA2CRxAkdMF/1AhwSmTyP3br1epJNoI")
	for name, cover := range covers(t) {
		t.Run(name, func(t *testing.T) {
			out, err := Embed(cover, payload)
			if err != nil {
				t.Fatalf("Embed: %v", err)
			}
			// in memory
			got, err := Extract(out)
			if err != nil || !bytes.Equal(got, payload) {
				t.Fatalf("Extract (memory) = %q, %v", got, err)
			}
			// through PNG bytes, as a user download/upload would do
			got, err = Extract(pngRoundTrip(t, out))
			if err != nil || !bytes.Equal(got, payload) {
				t.Fatalf("Extract (png) = %q, %v", got, err)
			}
		})
	}
}

func TestEmbedOnlyTouchesRGBLowBits(t *testing.T) {
	cover := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for i := range cover.Pix {
		cover.Pix[i] = uint8(i)
		if i%4 == 3 {
			cover.Pix[i] = 255
		}
	}
	out, err := Embed(cover, bytes.Repeat([]byte{0xA5}, Capacity(cover.Bounds())))
	if err != nil {
		t.Fatal(err)
	}
	for i := range out.Pix {
		diff := out.Pix[i] ^ cover.Pix[i]
		if i%4 == 3 && diff != 0 {
			t.Fatalf("alpha changed at %d", i)
		}
		if diff > 1 {
			t.Fatalf("byte %d changed beyond LSB: %08b -> %08b", i, cover.Pix[i], out.Pix[i])
		}
	}
}

func TestCapacityBoundary(t *testing.T) {
	cover := noisy(10, 10) // 300 bits = 37 bytes - 4 header = 33
	if c := Capacity(cover.Bounds()); c != 33 {
		t.Fatalf("Capacity = %d, want 33", c)
	}
	if _, err := Embed(cover, bytes.Repeat([]byte("x"), 33)); err != nil {
		t.Fatalf("exact fit: %v", err)
	}
	if _, err := Embed(cover, bytes.Repeat([]byte("x"), 34)); !errors.Is(err, ErrPayloadTooLarge) {
		t.Fatalf("err = %v, want ErrPayloadTooLarge", err)
	}
	if Capacity(image.Rect(0, 0, 1, 1)) != 0 {
		t.Fatal("tiny image capacity must clamp to 0")
	}
}

func TestEmbedEmpty(t *testing.T) {
	if _, err := Embed(noisy(8, 8), nil); !errors.Is(err, ErrEmptyPayload) {
		t.Fatalf("err = %v", err)
	}
}

func TestExtractWithoutPayload(t *testing.T) {
	zero := image.NewRGBA(image.Rect(0, 0, 20, 20)) // all LSBs 0 -> length 0
	if _, err := Extract(zero); !errors.Is(err, ErrNoPayload) {
		t.Fatalf("zero: err = %v", err)
	}
	white := image.NewRGBA(image.Rect(0, 0, 20, 20))
	for i := range white.Pix {
		white.Pix[i] = 255 // all LSBs 1 -> length 0xFFFFFFFF
	}
	if _, err := Extract(white); !errors.Is(err, ErrNoPayload) {
		t.Fatalf("white: err = %v", err)
	}
	if _, err := Extract(image.NewRGBA(image.Rect(0, 0, 1, 1))); !errors.Is(err, ErrNoPayload) {
		t.Fatalf("1px: err = %v", err)
	}
	if _, err := Extract(image.NewRGBA(image.Rectangle{})); !errors.Is(err, ErrNoPayload) {
		t.Fatalf("empty: err = %v", err)
	}
}

func TestDecodeRejectsGarbage(t *testing.T) {
	if _, err := Decode(strings.NewReader("definitely not an image"), 0); !errors.Is(err, ErrUnsupportedImage) {
		t.Fatalf("err = %v", err)
	}
}

func TestDecodeEnforcesPixelBudget(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, noisy(100, 100)); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	if _, err := Decode(bytes.NewReader(data), 9_999); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("err = %v, want ErrImageTooLarge", err)
	}
	if _, err := Decode(bytes.NewReader(data), 10_000); err != nil {
		t.Fatalf("exact budget: %v", err)
	}
}

// legacyEmbed is the original stegano.cc implementation, kept verbatim in
// spirit, to prove images produced before the refactor are still readable.
func legacyEmbed(src image.Image, message string) image.Image {
	payload := make([]byte, 4+len(message))
	binary.BigEndian.PutUint32(payload[:4], uint32(len(message)))
	copy(payload[4:], message)

	b := src.Bounds()
	out := image.NewRGBA(b)
	bitIdx, total := 0, len(payload)*8
	next := func() (uint8, bool) {
		if bitIdx >= total {
			return 0, false
		}
		v := (payload[bitIdx/8] >> (7 - bitIdx%8)) & 1
		bitIdx++
		return v, true
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := src.At(x, y).RGBA()
			r8, g8, b8, a8 := uint8(r>>8), uint8(g>>8), uint8(bl>>8), uint8(a>>8)
			if v, ok := next(); ok {
				r8 = r8&0xFE | v
			}
			if v, ok := next(); ok {
				g8 = g8&0xFE | v
			}
			if v, ok := next(); ok {
				b8 = b8&0xFE | v
			}
			out.Set(x, y, color.RGBA{r8, g8, b8, a8})
		}
	}
	return out
}

func TestExtractLegacyLayout(t *testing.T) {
	const msg = "legacy payload written by the pre-refactor embedder"
	got, err := Extract(pngRoundTrip(t, legacyEmbed(noisy(40, 40), msg)))
	if err != nil || string(got) != msg {
		t.Fatalf("Extract legacy = %q, %v", got, err)
	}
}

func BenchmarkEmbed(b *testing.B) {
	cover := noisy(1920, 1080)
	payload := bytes.Repeat([]byte("x"), 300)
	for b.Loop() {
		if _, err := Embed(cover, payload); err != nil {
			b.Fatal(err)
		}
	}
}
