// Package ghostscript implements the domain's Merger port with Ghostscript,
// which merges and compresses in one run: it re-encodes embedded images, and
// as a subprocess it can be killed when the deadline expires, which an
// in-process merge cannot. pdfcpu merges, uncompressed, only when Ghostscript
// is not installed.
package ghostscript

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/domain/pdf"
)

func init() {
	// Stop pdfcpu from reading/writing its config file on disk: there is no
	// writable home directory in the container.
	model.ConfigPath = "disable"
}

// maxOutput is how much of Ghostscript's stdout/stderr is kept for errors.
const maxOutput = 64 << 10

// Merger runs Ghostscript (binary, "gs" unless overridden) in a temporary
// workspace per merge.
type Merger struct {
	binary string
}

func NewMerger() *Merger {
	return &Merger{binary: "gs"}
}

// Merge implements pdf.Merger. Inputs, scratch files and the result all live
// in one temporary workspace, removed by the result's Cleanup or on error.
func (m *Merger) Merge(ctx context.Context, docs []pdf.Document, level pdf.CompressionLevel) (*pdf.MergedDocument, error) {
	workDir, err := os.MkdirTemp("", "pdfjoin-*")
	if err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}
	cleanup := func() { os.RemoveAll(workDir) }

	result, err := m.merge(ctx, workDir, docs, level)
	if err != nil {
		cleanup()
		return nil, err
	}
	return &pdf.MergedDocument{Path: result, Cleanup: cleanup}, nil
}

func (m *Merger) merge(ctx context.Context, workDir string, docs []pdf.Document, level pdf.CompressionLevel) (string, error) {
	// Ghostscript works on file paths and merges in the order given.
	inputs := make([]string, 0, len(docs))
	for i, doc := range docs {
		dst := filepath.Join(workDir, fmt.Sprintf("%03d.pdf", i))
		if err := save(doc, dst); err != nil {
			return "", fmt.Errorf("save %q: %w", doc.Name, err)
		}
		inputs = append(inputs, dst)
	}

	compressed := filepath.Join(workDir, "compressed.pdf")
	err := m.runGhostscript(ctx, workDir, inputs, compressed, level)
	if !errors.Is(err, exec.ErrNotFound) {
		return compressed, err
	}

	// Ghostscript missing: serve an uncompressed merge.
	merged := filepath.Join(workDir, "merged.pdf")
	if err := api.MergeCreateFile(inputs, merged, false, nil); err != nil {
		return "", fmt.Errorf("merge: %w", err)
	}
	return merged, nil
}

func (m *Merger) runGhostscript(ctx context.Context, workDir string, inputs []string, out string, level pdf.CompressionLevel) error {
	args := []string{
		"-sDEVICE=pdfwrite",
		"-dCompatibilityLevel=1.5",
		"-dPDFSETTINGS=/" + string(level),
		"-dSAFER", // default since gs 9.50; explicit because inputs are untrusted
		"-dNOPAUSE",
		"-dBATCH",
		"-dQUIET",
		"-dDetectDuplicateImages=true",
		"-dCompressFonts=true",
		"-sOutputFile=" + out,
	}
	args = append(args, inputs...)
	cmd := exec.CommandContext(ctx, m.binary, args...)
	// Scratch files go in workDir, so cleanup removes them even when
	// Ghostscript is killed mid-run.
	cmd.Env = append(os.Environ(), "TMPDIR="+workDir)
	// On deadline: SIGTERM first, SIGKILL if still running after WaitDelay.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second
	// Keep only the start of the output: a hostile file must not make it fill
	// memory with diagnostics.
	output := &cappedBuffer{max: maxOutput}
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ghostscript: %w: %s", err, output.buf.Bytes())
	}
	return nil
}

func save(doc pdf.Document, dst string) error {
	src, err := doc.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, src)
	return err
}

// cappedBuffer keeps the first max bytes written to it and discards the rest.
type cappedBuffer struct {
	buf bytes.Buffer
	max int
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	if room := c.max - c.buf.Len(); room > 0 {
		c.buf.Write(p[:min(len(p), room)])
	}
	return len(p), nil
}
