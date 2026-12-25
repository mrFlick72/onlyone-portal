package pdf

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/logging"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/domain/pdf"
)

var logger = logging.GetLoggerInstanceForComponentByTypeName("PdfEndpoints")

// multipartMemory is how much of an upload ParseMultipartForm keeps in RAM;
// the rest spills to temp files.
const multipartMemory = 32 << 20

// Limits bound what one instance accepts over HTTP. Slow clients are bounded
// separately, by the framework's server.read-timeout and server.write-timeout;
// processing time by the domain's MergeService.
type Limits struct {
	MaxUploadMB       int64
	MaxConcurrentJobs int64
}

type PdfEndpoints struct {
	service *pdf.MergeService
	limits  Limits
	jobs    chan struct{} // semaphore: one slot per running merge
}

// RegisterEndpoints registers the PDF API. Authentication, CORS and
// /management/health come from the framework's WebServerProvisioner.
func RegisterEndpoints(r *gin.Engine, service *pdf.MergeService, limits Limits) {
	e := &PdfEndpoints{
		service: service,
		limits:  limits,
		jobs:    make(chan struct{}, limits.MaxConcurrentJobs),
	}
	g := r.Group("/api")
	g.POST("/merge", e.merge)
}

// merge accepts a multipart upload with one or more "files" fields (order
// preserved) and streams back the merged PDF. An optional "level" query
// parameter selects the compression preset.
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

	merged, err := e.service.Merge(c.Request.Context(), toDocuments(c.Request.MultipartForm.File["files"]), c.Query("level"))
	var notAPDF *pdf.NotAPDFError
	switch {
	case errors.Is(err, pdf.ErrNoDocuments), errors.As(err, &notAPDF):
		fail(c, http.StatusBadRequest, err.Error(), nil)
		return
	case err != nil:
		fail(c, http.StatusUnprocessableEntity, "could not process PDFs", err)
		return
	}
	defer merged.Cleanup()

	c.Header("Content-Type", "application/pdf")
	c.FileAttachment(merged.Path, "merged.pdf")
}

func toDocuments(files []*multipart.FileHeader) []pdf.Document {
	docs := make([]pdf.Document, 0, len(files))
	for _, fh := range files {
		docs = append(docs, pdf.Document{
			Name: fh.Filename,
			Open: func() (io.ReadCloser, error) { return fh.Open() },
		})
	}
	return docs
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
