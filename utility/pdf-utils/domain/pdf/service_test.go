package pdf_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/domain/pdf"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeMerger struct {
	docs        []pdf.Document
	level       pdf.CompressionLevel
	hadDeadline bool
	err         error
}

func (f *fakeMerger) Merge(ctx context.Context, docs []pdf.Document, level pdf.CompressionLevel) (*pdf.MergedDocument, error) {
	f.docs, f.level = docs, level
	_, f.hadDeadline = ctx.Deadline()
	if f.err != nil {
		return nil, f.err
	}
	return &pdf.MergedDocument{Path: "merged.pdf", Cleanup: func() {}}, nil
}

func TestMergeDelegatesValidDocumentsInOrder(t *testing.T) {
	merger := &fakeMerger{}
	service := pdf.NewMergeService(merger, pdf.Ebook, time.Minute)
	docs := []pdf.Document{test.ADocument("b.pdf", test.OnePagePDF("b")), test.ADocument("A.PDF", test.OnePagePDF("a"))}

	merged, err := service.Merge(context.Background(), docs, "screen")

	require.NoError(t, err)
	assert.Equal(t, "merged.pdf", merged.Path)
	require.Len(t, merger.docs, 2)
	assert.Equal(t, "b.pdf", merger.docs[0].Name)
	assert.Equal(t, "A.PDF", merger.docs[1].Name)
	assert.Equal(t, pdf.Screen, merger.level)
	assert.True(t, merger.hadDeadline, "the merge must run under the processing timeout")
}

func TestMergeFallsBackToTheDefaultLevel(t *testing.T) {
	for _, level := range []string{"", "huge", "/screen"} {
		merger := &fakeMerger{}
		_, err := pdf.NewMergeService(merger, pdf.Printer, time.Minute).
			Merge(context.Background(), []pdf.Document{test.ADocument("a.pdf", test.OnePagePDF("a"))}, level)

		require.NoError(t, err)
		assert.Equal(t, pdf.Printer, merger.level, "level %q", level)
	}
}

func TestNewMergeServiceRejectsAnInvalidDefaultLevel(t *testing.T) {
	merger := &fakeMerger{}
	_, err := pdf.NewMergeService(merger, "nonsense", 0).
		Merge(context.Background(), []pdf.Document{test.ADocument("a.pdf", test.OnePagePDF("a"))}, "")

	require.NoError(t, err)
	assert.Equal(t, pdf.Ebook, merger.level)
}

func TestMergeRejectsNoDocuments(t *testing.T) {
	merger := &fakeMerger{}
	_, err := pdf.NewMergeService(merger, pdf.Ebook, time.Minute).Merge(context.Background(), nil, "")

	assert.ErrorIs(t, err, pdf.ErrNoDocuments)
	assert.Nil(t, merger.docs, "the engine must not be called")
}

func TestMergeRejectsDocumentsThatAreNotPDFs(t *testing.T) {
	cases := map[string]pdf.Document{
		"wrong extension":       test.ADocument("doc.txt", test.OnePagePDF("x")),
		"postscript named .pdf": test.ADocument("doc.pdf", []byte("%!PS-Adobe-3.0\n(hi) print\n")),
		"leading bytes":         test.ADocument("doc.pdf", []byte(" %PDF-1.4\n")),
		"too short":             test.ADocument("doc.pdf", []byte("%PD")),
		"cannot be read":        {Name: "doc.pdf", Open: func() (io.ReadCloser, error) { return nil, errors.New("gone") }},
	}
	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			merger := &fakeMerger{}
			_, err := pdf.NewMergeService(merger, pdf.Ebook, time.Minute).
				Merge(context.Background(), []pdf.Document{test.ADocument("ok.pdf", test.OnePagePDF("ok")), doc}, "")

			var notAPDF *pdf.NotAPDFError
			require.ErrorAs(t, err, &notAPDF)
			assert.Equal(t, doc.Name, notAPDF.Name)
			assert.Nil(t, merger.docs, "the engine must not be called")
		})
	}
}

func TestMergePropagatesEngineErrors(t *testing.T) {
	boom := errors.New("engine failed")
	_, err := pdf.NewMergeService(&fakeMerger{err: boom}, pdf.Ebook, time.Minute).
		Merge(context.Background(), []pdf.Document{test.ADocument("a.pdf", test.OnePagePDF("a"))}, "")

	assert.ErrorIs(t, err, boom)
}
