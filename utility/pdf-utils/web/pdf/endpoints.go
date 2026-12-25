package pdf

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/logging"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/pdf"
)

var logger = logging.GetLoggerInstanceForComponentByTypeName("PdfEndpoints")

// DefaultProcessingTimeout caps one merge + compression when
// pdf.processing-timeout is unset.
const DefaultProcessingTimeout = 2 * time.Minute

// multipartMemory is how much of an upload ParseMultipartForm keeps in RAM;
// the rest spills to temp files.
const multipartMemory = 32 << 20

// Limits bound the work one instance accepts from untrusted uploads. Slow
// clients are bounded separately, by the framework's server.read-timeout and
// server.write-timeout.
type Limits struct {
	MaxUploadMB       int64
	MaxConcurrentJobs int64
	ProcessingTimeout time.Duration
}

type PdfEndpoints struct {
	processor *pdf.Processor
	limits    Limits
	jobs      chan struct{} // semaphore: one slot per running merge
}

// RegisterEndpoints registers the PDF API. Authentication, CORS and
// /management/health come from the framework's WebServerProvisioner.
func RegisterEndpoints(r *gin.Engine, processor *pdf.Processor, limits Limits) {
	e := &PdfEndpoints{
		processor: processor,
		limits:    limits,
		jobs:      make(chan struct{}, limits.MaxConcurrentJobs),
	}
	g := r.Group("/api")
	g.POST("/merge", e.merge)
}

// merge accepts a multipart upload with one or more "files" fields (order
// preserved), merges and compresses them, and streams back the PDF. An
// optional "level" query parameter selects the Ghostscript preset.
func (e *PdfEndpoints) merge(c *gin.Context) {
	// Take a job slot before reading the upload, so rejected requests cost
	// neither disk nor CPU.
	select {
	case e.jobs <- struct{}{}:
		defer func() { <-e.jobs }()
	default:
		fail(c, http.StatusServiceUnavailable, "busy, try again shortly", nil)
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, e.limits.MaxUploadMB<<20)
	if err := c.Request.ParseMultipartForm(multipartMemory); err != nil {
		fail(c, http.StatusBadRequest, "upload too large or malformed", err)
		return
	}
	defer c.Request.MultipartForm.RemoveAll()

	files := c.Request.MultipartForm.File["files"]
	if len(files) == 0 {
		fail(c, http.StatusBadRequest, "no files uploaded (expected field 'files')", nil)
		return
	}

	workDir, err := os.MkdirTemp("", "pdfjoin-*")
	if err != nil {
		fail(c, http.StatusInternalServerError, "could not create work directory", err)
		return
	}
	defer os.RemoveAll(workDir)

	// Persist uploads to disk in request order: Ghostscript works on file
	// paths and merges in the order given.
	inFiles := make([]string, 0, len(files))
	for i, fh := range files {
		if !strings.EqualFold(filepath.Ext(fh.Filename), ".pdf") || !hasPDFSignature(fh) {
			fail(c, http.StatusBadRequest, fmt.Sprintf("%q is not a PDF", fh.Filename), nil)
			return
		}
		dst := filepath.Join(workDir, fmt.Sprintf("%03d.pdf", i))
		if err := saveUpload(fh, dst); err != nil {
			fail(c, http.StatusInternalServerError, "could not save upload", err)
			return
		}
		inFiles = append(inFiles, dst)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), e.limits.ProcessingTimeout)
	defer cancel()
	out, err := e.processor.MergeAndCompress(ctx, workDir, inFiles, c.Query("level"))
	if err != nil {
		fail(c, http.StatusUnprocessableEntity, "could not process PDFs", err)
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.FileAttachment(out, "merged.pdf")
}

// hasPDFSignature reports whether the upload starts with "%PDF-" at offset 0.
// Ghostscript picks its interpreter from the content, not the name: anything
// else (e.g. PostScript renamed to .pdf) would run in its PostScript
// interpreter, so it must never reach gs.
func hasPDFSignature(fh *multipart.FileHeader) bool {
	f, err := fh.Open()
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
func fail(c *gin.Context, code int, msg string, err error) {
	if err != nil {
		logger.LogErrorfFor("%s (status %d): %v", msg, code, err)
	} else {
		logger.LogInfofFor("%s (status %d)", msg, code)
	}
	c.String(code, msg)
}
