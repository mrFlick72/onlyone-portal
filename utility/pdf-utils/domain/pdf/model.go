package pdf

import (
	"errors"
	"fmt"
	"io"
)

// CompressionLevel is a Ghostscript -dPDFSETTINGS preset, smallest output first.
type CompressionLevel string

const (
	Screen   CompressionLevel = "screen"   // 72 dpi: smallest
	Ebook    CompressionLevel = "ebook"    // 150 dpi: balanced
	Printer  CompressionLevel = "printer"  // 300 dpi
	Prepress CompressionLevel = "prepress" // 300 dpi, colour-preserving
)

func (l CompressionLevel) IsValid() bool {
	switch l {
	case Screen, Ebook, Printer, Prepress:
		return true
	}
	return false
}

// Document is one uploaded file to merge. Open may be called more than once.
type Document struct {
	Name string
	Open func() (io.ReadCloser, error)
}

// MergedDocument is the merge result, a file on local disk. The caller must
// call Cleanup once it has been sent.
type MergedDocument struct {
	Path    string
	Cleanup func()
}

// ErrNoDocuments means the request carried nothing to merge.
var ErrNoDocuments = errors.New("no files uploaded (expected field 'files')")

// NotAPDFError means a document is not a PDF: wrong extension, or its content
// does not start with the PDF signature.
type NotAPDFError struct {
	Name string
}

func (e *NotAPDFError) Error() string {
	return fmt.Sprintf("%q is not a PDF", e.Name)
}
