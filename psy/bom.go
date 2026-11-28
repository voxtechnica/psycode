package psy

import (
	"io"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func BOMRemover(r io.Reader) io.Reader {
	bomRemover := unicode.BOMOverride(encoding.Nop.NewDecoder())
	return transform.NewReader(r, bomRemover)
}
