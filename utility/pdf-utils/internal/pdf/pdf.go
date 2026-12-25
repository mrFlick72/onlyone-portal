// Package pdf merges and compresses PDF files. Merging is done in-process with
// pdfcpu; compression shells out to Ghostscript, which re-encodes embedded
// images and typically shrinks output far more than pdfcpu's optimizer alone.
package pdf

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"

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

// MergeAndCompress merges inFiles (in the given order) into a single PDF, then
// compresses it with Ghostscript at the requested level. It returns the path to
// the result inside workDir; the caller owns workDir and must remove it.
//
// If Ghostscript is not installed, it falls back to the merged-but-uncompressed
// file rather than failing the request.
func (p *Processor) MergeAndCompress(ctx context.Context, workDir string, inFiles []string, level string) (string, error) {
	if len(inFiles) == 0 {
		return "", errors.New("no input files")
	}
	if !validGSSettings[level] {
		level = p.defaultSettings
	}

	merged := filepath.Join(workDir, "merged.pdf")
	if err := api.MergeCreateFile(inFiles, merged, false, nil); err != nil {
		return "", fmt.Errorf("merge: %w", err)
	}

	// A single merged file still benefits from image re-encoding, so always run
	// the compression pass.
	compressed := filepath.Join(workDir, "compressed.pdf")
	if err := p.compress(ctx, merged, compressed, level); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return merged, nil // Ghostscript missing: serve the uncompressed merge.
		}
		return "", err
	}
	return compressed, nil
}

// compress runs Ghostscript to recompress in into out at the given preset.
func (p *Processor) compress(ctx context.Context, in, out, level string) error {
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
		in,
	}
	cmd := exec.CommandContext(ctx, "gs", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ghostscript: %w: %s", err, output)
	}
	return nil
}
