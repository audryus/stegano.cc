package view

import (
	"errors"
	"io"
	"mime/multipart"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

// OptionalFile returns the uploaded file for field, or nil when none was sent
// (a missing field and an empty file input both count as "none"). The caller
// must close the returned file.
func OptionalFile(c *fiber.Ctx, field string) (multipart.File, *multipart.FileHeader, error) {
	fh, err := c.FormFile(field)
	switch {
	case errors.Is(err, fasthttp.ErrMissingFile), errors.Is(err, fasthttp.ErrNoMultipartForm):
		return nil, nil, nil
	case err != nil:
		return nil, nil, err
	case fh.Size == 0 && fh.Filename == "":
		return nil, nil, nil
	}
	f, err := fh.Open()
	if err != nil {
		return nil, nil, err
	}
	return f, fh, nil
}

// WantsJSON reports whether the client is the page's own fetch() code asking
// for a JSON error response instead of an HTML page.
func WantsJSON(c *fiber.Ctx) bool {
	return strings.Contains(c.Get(fiber.HeaderAccept), fiber.MIMEApplicationJSON)
}

// reader is a helper so callers can pass a nil multipart.File as a nil io.Reader.
func Reader(f multipart.File) io.Reader {
	if f == nil {
		return nil
	}
	return f
}
