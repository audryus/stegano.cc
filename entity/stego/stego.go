// Package stego hides and recovers bytes in the least significant bits of an image.
//
// Layout (must stay stable, existing images depend on it): a 4-byte big-endian
// length header followed by the payload. Bits are written most-significant
// first into the LSB of the R, G and B channels of each pixel, pixels walked in
// row-major order. Alpha is never touched. Output is always PNG (lossless).
package stego

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // register JPEG decoder for cover images
	"image/png"
	"io"
)

const (
	headerSize       = 4
	channelsPerPixel = 3
)

var (
	// ErrUnsupportedImage is returned for data that is not a PNG or JPEG image.
	ErrUnsupportedImage = errors.New("stego: unsupported or corrupted image (use PNG or JPEG)")
	// ErrImageTooLarge is returned when the image dimensions exceed the configured pixel budget.
	ErrImageTooLarge = errors.New("stego: image dimensions are too large")
	// ErrPayloadTooLarge is returned when the payload does not fit in the cover image.
	ErrPayloadTooLarge = errors.New("stego: message does not fit in this image")
	// ErrEmptyPayload is returned when trying to embed nothing.
	ErrEmptyPayload = errors.New("stego: empty payload")
	// ErrNoPayload is returned when no valid hidden payload is found.
	ErrNoPayload = errors.New("stego: no hidden message found in this image")
)

// Capacity returns how many payload bytes an image with bounds b can hold.
func Capacity(b image.Rectangle) int {
	c := b.Dx()*b.Dy()*channelsPerPixel/8 - headerSize
	return max(c, 0)
}

// Decode reads an image, refusing anything whose pixel count exceeds maxPixels
// before allocating it (protects against decompression bombs). maxPixels <= 0
// disables the check.
func Decode(r io.Reader, maxPixels int) (image.Image, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("stego: read image: %w", err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupportedImage
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, ErrUnsupportedImage
	}
	if maxPixels > 0 && cfg.Width > maxPixels/cfg.Height {
		return nil, ErrImageTooLarge
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrUnsupportedImage
	}
	return img, nil
}

// Embed returns a copy of src with payload hidden in it.
func Embed(src image.Image, payload []byte) (*image.NRGBA, error) {
	if len(payload) == 0 {
		return nil, ErrEmptyPayload
	}
	b := src.Bounds()
	if len(payload) > Capacity(b) {
		return nil, ErrPayloadTooLarge
	}

	// NRGBA keeps straight (non-premultiplied) alpha, so LSBs written into
	// semi-transparent pixels survive PNG encoding unchanged.
	dst := image.NewNRGBA(b)
	draw.Draw(dst, b, src, b.Min, draw.Src)

	data := make([]byte, headerSize+len(payload))
	binary.BigEndian.PutUint32(data, uint32(len(payload)))
	copy(data[headerSize:], payload)

	// dst.Pix is tightly packed (Stride == 4*width), so channel k of the
	// stream lives at Pix[(k/3)*4 + k%3].
	for i := range len(data) * 8 {
		bit := (data[i/8] >> (7 - uint(i%8))) & 1
		idx := (i/channelsPerPixel)*4 + i%channelsPerPixel
		dst.Pix[idx] = dst.Pix[idx]&0xFE | bit
	}
	return dst, nil
}

// Extract returns the payload hidden in img by Embed.
func Extract(img image.Image) ([]byte, error) {
	b := img.Bounds()
	if b.Empty() {
		return nil, ErrNoPayload
	}
	next := channelReader(img)

	readByte := func() byte {
		var v byte
		for range 8 {
			v = v<<1 | next()&1
		}
		return v
	}

	var header [headerSize]byte
	for i := range header {
		header[i] = readByte()
	}
	n := binary.BigEndian.Uint32(header[:])
	if n == 0 || uint64(n) > uint64(Capacity(b)) {
		return nil, ErrNoPayload
	}

	out := make([]byte, n)
	for i := range out {
		out[i] = readByte()
	}
	return out, nil
}

// EncodePNG writes img as PNG.
func EncodePNG(w io.Writer, img image.Image) error {
	if err := png.Encode(w, img); err != nil {
		return fmt.Errorf("stego: encode png: %w", err)
	}
	return nil
}

// channelReader returns a function yielding the R, G, B channel values of img
// in row-major order, as 8-bit straight-alpha values. Callers must not read
// past 3*pixels channels (guaranteed by the Capacity check).
func channelReader(img image.Image) func() uint8 {
	b := img.Bounds()
	w := b.Dx()
	k := 0

	var pixel func(x, y int) (r, g, b uint8)
	switch m := img.(type) {
	case *image.NRGBA:
		pixel = func(x, y int) (uint8, uint8, uint8) {
			o := m.PixOffset(x, y)
			return m.Pix[o], m.Pix[o+1], m.Pix[o+2]
		}
	default:
		pixel = func(x, y int) (uint8, uint8, uint8) {
			c := color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA)
			return c.R, c.G, c.B
		}
	}

	var cache [3]uint8
	return func() uint8 {
		p, ch := k/channelsPerPixel, k%channelsPerPixel
		if ch == 0 {
			r, g, bl := pixel(b.Min.X+p%w, b.Min.Y+p/w)
			cache = [3]uint8{r, g, bl}
		}
		k++
		return cache[ch]
	}
}
