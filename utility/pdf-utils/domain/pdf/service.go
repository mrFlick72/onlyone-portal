package pdf

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"time"
)

// DefaultProcessingTimeout caps one merge when no timeout is configured.
const DefaultProcessingTimeout = 2 * time.Minute

// MergeService is the merge use case. It applies the domain rules, then
// delegates to the Merger port:
//   - at least one document
//   - every document is a real PDF: a .pdf name and content starting with
//     "%PDF-" at offset 0. Engines such as Ghostscript pick their interpreter
//     from the content, so anything else (e.g. PostScript renamed to .pdf)
//     must never reach them.
//   - an unknown compression level falls back to the configured default
//   - processing is bounded by a timeout
type MergeService struct {
	merger       Merger
	defaultLevel CompressionLevel
	timeout      time.Duration
}

// NewMergeService returns a MergeService. An invalid defaultLevel falls back
// to Ebook; a non-positive timeout to DefaultProcessingTimeout.
func NewMergeService(merger Merger, defaultLevel CompressionLevel, timeout time.Duration) *MergeService {
	if !defaultLevel.IsValid() {
		defaultLevel = Ebook
	}
	if timeout <= 0 {
		timeout = DefaultProcessingTimeout
	}
	return &MergeService{merger: merger, defaultLevel: defaultLevel, timeout: timeout}
}

// Merge merges docs, in order, into one compressed PDF. It returns
// ErrNoDocuments or *NotAPDFError when the input breaks a domain rule.
func (s *MergeService) Merge(ctx context.Context, docs []Document, level string) (*MergedDocument, error) {
	if len(docs) == 0 {
		return nil, ErrNoDocuments
	}
	for _, doc := range docs {
		if !strings.EqualFold(filepath.Ext(doc.Name), ".pdf") || !hasPDFSignature(doc) {
			return nil, &NotAPDFError{Name: doc.Name}
		}
	}

	compression := CompressionLevel(level)
	if !compression.IsValid() {
		compression = s.defaultLevel
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	return s.merger.Merge(ctx, docs, compression)
}

func hasPDFSignature(doc Document) bool {
	f, err := doc.Open()
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 5)
	if _, err := io.ReadFull(f, head); err != nil {
		return false
	}
	return string(head) == "%PDF-"
}
