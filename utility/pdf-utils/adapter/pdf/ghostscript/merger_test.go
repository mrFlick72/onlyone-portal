package ghostscript

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/domain/pdf"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var twoDocs = []pdf.Document{
	test.ADocument("b.pdf", test.OnePagePDF("second")),
	test.ADocument("a.pdf", test.OnePagePDF("first")),
}

// isolatedTmp points os.MkdirTemp at a fresh directory, so tests can assert
// the workspace is gone afterwards.
func isolatedTmp(t *testing.T) string {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	return dir
}

func TestMergeWithGhostscriptKeepsOrderAndCleansUp(t *testing.T) {
	if _, err := exec.LookPath("gs"); err != nil {
		t.Skip("ghostscript not installed")
	}
	tmp := isolatedTmp(t)

	merged, err := NewMerger().Merge(context.Background(), twoDocs, pdf.Screen)
	require.NoError(t, err)

	out, err := os.ReadFile(merged.Path)
	require.NoError(t, err)
	assert.Equal(t, "compressed.pdf", filepath.Base(merged.Path))
	assert.Equal(t, "second first", test.TextOf(t, out))

	merged.Cleanup()
	entries, _ := os.ReadDir(tmp)
	assert.Empty(t, entries, "Cleanup must remove the workspace")
}

func TestMergeFallsBackToPdfcpuWithoutGhostscript(t *testing.T) {
	isolatedTmp(t)
	m := &Merger{binary: "gs-not-installed"}

	merged, err := m.Merge(context.Background(), twoDocs, pdf.Ebook)
	require.NoError(t, err)
	defer merged.Cleanup()

	out, err := os.ReadFile(merged.Path)
	require.NoError(t, err)
	assert.Equal(t, "merged.pdf", filepath.Base(merged.Path))
	assert.Equal(t, "second first", test.TextOf(t, out))
}

func TestMergeStopsAHangingEngineAtTheDeadline(t *testing.T) {
	tmp := isolatedTmp(t)
	bin := filepath.Join(t.TempDir(), "gs")
	require.NoError(t, os.WriteFile(bin, []byte("#!/bin/sh\nexec sleep 60\n"), 0o755))

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := (&Merger{binary: bin}).Merge(ctx, twoDocs, pdf.Ebook)

	require.Error(t, err)
	assert.Less(t, time.Since(start), 5*time.Second, "SIGTERM must stop it well before WaitDelay")
	entries, _ := os.ReadDir(tmp)
	assert.Empty(t, entries, "a failed merge must remove its workspace")
}

func TestCappedBufferKeepsOnlyTheStart(t *testing.T) {
	b := &cappedBuffer{max: 4}
	n, err := b.Write([]byte("abcdef"))
	require.NoError(t, err)
	assert.Equal(t, 6, n, "it must report everything written, or the writer errors out")
	_, _ = b.Write([]byte("gh"))
	assert.Equal(t, "abcd", b.buf.String())
}
