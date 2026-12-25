package pdf

import "context"

// Merger is the port to the PDF engine: it merges docs, in the given order,
// into one PDF compressed at level. It must stop work when ctx is done.
type Merger interface {
	Merge(ctx context.Context, docs []Document, level CompressionLevel) (*MergedDocument, error)
}
