// Package pdf merges and compresses PDF files. Ghostscript does both in one
// pass: it re-encodes embedded images, shrinking output far more than pdfcpu's
// optimizer alone, and as a subprocess it can be killed when a request's
// deadline expires, which an in-process merge cannot. pdfcpu merges only when
// Ghostscript is not installed.
package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func init() {
	// Stop pdfcpu from reading/writing its config file on disk. This matters in
	// minimal containers where there is no writable home directory.
	model.ConfigPath = "disable"
}

// validGSSettings are the Ghostscript -dPDFSETTINGS presets, ordered from
// smallest to largest output.
var validGSSettings = map[string]bool{
	"screen":   true, // 72 dpi  — smallest
	"ebook":    true, // 150 dpi — balanced (default)
	"printer":  true, // 300 dpi
	"prepress": true, // 300 dpi, color-preserving
}

// Processor merges and compresses PDFs.
type Processor struct {
	// defaultSettings is the Ghostscript preset used when a request asks for an
	// empty or unrecognized level.
	defaultSettings string
}

// NewProcessor returns a Processor. defaultSettings falls back to "ebook" when
// empty or unrecognized.
func NewProcessor(defaultSettings string) *Processor {
	if !validGSSettings[defaultSettings] {
		defaultSettings = "ebook"
	}
	return &Processor{defaultSettings: defaultSettings}
}

// MergeAndCompress merges inFiles (in the given order) into a single PDF
// compressed at the requested level, with one Ghostscript run bounded by ctx.
// It returns the path to the result inside workDir; the caller owns workDir and
// must remove it.
//
// If Ghostscript is not installed, it falls back to a pdfcpu merge without
// compression rather than failing the request.
func (p *Processor) MergeAndCompress(ctx context.Context, workDir string, inFiles []string, level string) (string, error) {
	if len(inFiles) == 0 {
		return "", errors.New("no input files")
	}
	if !validGSSettings[level] {
		level = p.defaultSettings
	}

	// Even a single file benefits from image re-encoding, so always run it.
	compressed := filepath.Join(workDir, "compressed.pdf")
	err := p.mergeAndCompress(ctx, workDir, inFiles, compressed, level)
	if !errors.Is(err, exec.ErrNotFound) {
		return compressed, err
	}

	// Ghostscript missing: serve an uncompressed merge.
	merged := filepath.Join(workDir, "merged.pdf")
	if err := api.MergeCreateFile(inFiles, merged, false, nil); err != nil {
		return "", fmt.Errorf("merge: %w", err)
	}
	return merged, nil
}

// mergeAndCompress runs Ghostscript over inFiles, in order, writing one
// compressed PDF to out at the given preset.
func (p *Processor) mergeAndCompress(ctx context.Context, workDir string, inFiles []string, out, level string) error {
	args := []string{
		"-sDEVICE=pdfwrite",
		"-dCompatibilityLevel=1.5",
		"-dPDFSETTINGS=/" + level,
		"-dSAFER", // default since gs 9.50; explicit because inputs are untrusted
		"-dNOPAUSE",
		"-dBATCH",
		"-dQUIET",
		"-dDetectDuplicateImages=true",
		"-dCompressFonts=true",
		"-sOutputFile=" + out,
	}
	args = append(args, inFiles...)
	cmd := exec.CommandContext(ctx, "gs", args...)
	// Scratch files go in workDir, so the caller's cleanup removes them even
	// when Ghostscript is killed mid-run.
	cmd.Env = append(os.Environ(), "TMPDIR="+workDir)
	// On deadline: SIGTERM first, SIGKILL if still running after WaitDelay.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 5 * time.Second
	// Keep only the start of gs's output: a hostile file must not make it fill
	// memory with diagnostics.
	output := &cappedBuffer{max: 64 << 10}
	cmd.Stdout, cmd.Stderr = output, output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ghostscript: %w: %s", err, output.buf.Bytes())
	}
	return nil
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
