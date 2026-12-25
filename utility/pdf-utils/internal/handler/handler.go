// Package handler implements the HTTP API for the PDF joiner.
package handler

import (
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/pdf"
)

// Handler holds the dependencies shared by the HTTP handlers.
type Handler struct {
	processor      *pdf.Processor
	maxUploadMB    int64
	allowedOrigins []string
	authenticate   func(http.Handler) http.Handler
	log            *slog.Logger
}

// New constructs a Handler. authenticate guards every /api route; /health
// stays open for probes.
func New(processor *pdf.Processor, maxUploadMB int64, allowedOrigins []string, authenticate func(http.Handler) http.Handler, log *slog.Logger) *Handler {
	return &Handler{processor: processor, maxUploadMB: maxUploadMB, allowedOrigins: allowedOrigins, authenticate: authenticate, log: log}
}

// Routes returns an http.Handler with all routes registered.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.Handle("POST /api/merge", h.authenticate(http.HandlerFunc(h.merge)))
	// CORS wraps authentication so 401/403 replies still reach the shell's JS.
	return withCORS(h.allowedOrigins, mux)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "ok")
}

// merge accepts a multipart upload with one or more "files" fields (order
// preserved), merges them, compresses the result, and streams back the PDF.
// An optional "level" query parameter selects the Ghostscript preset.
func (h *Handler) merge(w http.ResponseWriter, r *http.Request) {
	maxBytes := h.maxUploadMB << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	if err := r.ParseMultipartForm(maxBytes); err != nil {
		h.fail(w, http.StatusBadRequest, "upload too large or malformed", err)
		return
	}

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		h.fail(w, http.StatusBadRequest, "no files uploaded (expected field 'files')", nil)
		return
	}

	workDir, err := os.MkdirTemp("", "pdfjoin-*")
	if err != nil {
		h.fail(w, http.StatusInternalServerError, "could not create work directory", err)
		return
	}
	defer os.RemoveAll(workDir)

	// Persist uploads to disk in request order; Ghostscript and pdfcpu both
	// operate on file paths, and pdfcpu merges in the order given.
	inFiles := make([]string, 0, len(files))
	for i, fh := range files {
		if !strings.EqualFold(filepath.Ext(fh.Filename), ".pdf") {
			h.fail(w, http.StatusBadRequest, fmt.Sprintf("%q is not a PDF", fh.Filename), nil)
			return
		}
		dst := filepath.Join(workDir, fmt.Sprintf("%03d.pdf", i))
		if err := saveUpload(fh, dst); err != nil {
			h.fail(w, http.StatusInternalServerError, "could not save upload", err)
			return
		}
		inFiles = append(inFiles, dst)
	}

	out, err := h.processor.MergeAndCompress(r.Context(), workDir, inFiles, r.URL.Query().Get("level"))
	if err != nil {
		h.fail(w, http.StatusUnprocessableEntity, "could not process PDFs", err)
		return
	}

	h.stream(w, out)
}

// stream sends the file at path back to the client as a PDF download.
func (h *Handler) stream(w http.ResponseWriter, path string) {
	f, err := os.Open(path)
	if err != nil {
		h.fail(w, http.StatusInternalServerError, "could not open result", err)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		h.fail(w, http.StatusInternalServerError, "could not stat result", err)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="merged.pdf"`)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", info.Size()))
	if _, err := io.Copy(w, f); err != nil {
		// Headers are already sent, so we can only log a streaming failure.
		h.log.Error("streaming result failed", "err", err)
	}
}

func saveUpload(fh *multipart.FileHeader, dst string) error {
	src, err := fh.Open()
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

// fail logs the cause and writes a plain-text error response.
func (h *Handler) fail(w http.ResponseWriter, code int, msg string, err error) {
	if err != nil {
		h.log.Error(msg, "err", err, "status", code)
	} else {
		h.log.Warn(msg, "status", code)
	}
	http.Error(w, msg, code)
}
