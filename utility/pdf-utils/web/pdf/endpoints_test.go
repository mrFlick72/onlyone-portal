package pdf

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/web/management"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/domain/pdf"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testLimits = Limits{MaxUploadMB: 10, MaxConcurrentJobs: 1}

// fakeMerger stands in for the Ghostscript adapter: it records what the web
// layer handed the domain and returns a fixed result file.
type fakeMerger struct {
	t        *testing.T
	names    []string
	level    pdf.CompressionLevel
	err      error
	cleanups int
}

func (f *fakeMerger) Merge(_ context.Context, docs []pdf.Document, level pdf.CompressionLevel) (*pdf.MergedDocument, error) {
	for _, d := range docs {
		f.names = append(f.names, d.Name)
	}
	f.level = level
	if f.err != nil {
		return nil, f.err
	}
	path := filepath.Join(f.t.TempDir(), "result.pdf")
	require.NoError(f.t, os.WriteFile(path, test.OnePagePDF("merged"), 0o644))
	return &pdf.MergedDocument{Path: path, Cleanup: func() { f.cleanups++ }}, nil
}

func setupRouter(merger pdf.Merger) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterEndpoints(r, pdf.NewMergeService(merger, pdf.Ebook, time.Minute), testLimits)
	return r
}

func mergeRequest(t *testing.T, files map[string][]byte, order ...string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, name := range order {
		part, err := mw.CreateFormFile("files", name)
		require.NoError(t, err)
		_, err = part.Write(files[name])
		require.NoError(t, err)
	}
	require.NoError(t, mw.Close())
	req := httptest.NewRequest(http.MethodPost, "/api/merge?level=screen", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

var twoPDFs = map[string][]byte{"a.pdf": test.OnePagePDF("first"), "b.pdf": test.OnePagePDF("second")}

func TestMergeStreamsTheResultAndCleansUp(t *testing.T) {
	merger := &fakeMerger{t: t}
	w := httptest.NewRecorder()
	setupRouter(merger).ServeHTTP(w, mergeRequest(t, twoPDFs, "b.pdf", "a.pdf"))

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Header().Get("Content-Disposition"), "merged.pdf")
	assert.Equal(t, test.OnePagePDF("merged"), w.Body.Bytes())
	assert.Equal(t, []string{"b.pdf", "a.pdf"}, merger.names, "upload order must reach the domain")
	assert.Equal(t, pdf.Screen, merger.level)
	assert.Equal(t, 1, merger.cleanups)
}

func TestMergeMapsDomainRejectionsTo400(t *testing.T) {
	cases := map[string]*http.Request{
		"no files":              mergeRequest(t, nil),
		"wrong extension":       mergeRequest(t, map[string][]byte{"doc.txt": test.OnePagePDF("x")}, "doc.txt"),
		"postscript named .pdf": mergeRequest(t, map[string][]byte{"doc.pdf": []byte("%!PS-Adobe-3.0\n")}, "doc.pdf"),
	}
	for name, req := range cases {
		t.Run(name, func(t *testing.T) {
			merger := &fakeMerger{t: t}
			w := httptest.NewRecorder()
			setupRouter(merger).ServeHTTP(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Nil(t, merger.names, "the engine must not be called")
		})
	}
}

func TestMergeMapsEngineFailuresTo422(t *testing.T) {
	w := httptest.NewRecorder()
	setupRouter(&fakeMerger{t: t, err: errors.New("boom")}).ServeHTTP(w, mergeRequest(t, twoPDFs, "a.pdf"))

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "could not process PDFs", w.Body.String(), "engine details must not leak to clients")
}

func TestMergeRejectsOversizedUploads(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterEndpoints(r, pdf.NewMergeService(&fakeMerger{t: t}, pdf.Ebook, time.Minute), Limits{MaxUploadMB: 1, MaxConcurrentJobs: 1})
	big := append(test.OnePagePDF("x"), bytes.Repeat([]byte{' '}, 2<<20)...)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, mergeRequest(t, map[string][]byte{"big.pdf": big}, "big.pdf"))

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMergeRejectsWhenAllJobSlotsAreBusy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	e := &PdfEndpoints{service: pdf.NewMergeService(&fakeMerger{t: t}, pdf.Ebook, time.Minute), limits: testLimits, jobs: make(chan struct{}, 1)}
	r.POST("/api/merge", e.merge)
	e.jobs <- struct{}{} // the only slot is taken

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/merge", io.NopCloser(bytes.NewReader(nil))))

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

// TestEndpointsBehindFrameworkAuth wires the endpoints the way the
// framework's WebServerProvisioner does: its OAuth2 middleware in front, with
// /management/* left open.
func TestEndpointsBehindFrameworkAuth(t *testing.T) {
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	priv, err := jwk.Import(raw)
	require.NoError(t, err)
	require.NoError(t, priv.Set(jwk.KeyIDKey, "test"))
	pub, err := priv.PublicKey()
	require.NoError(t, err)
	keySet := jwk.NewSet()
	require.NoError(t, keySet.AddKey(pub))

	token := func(roles ...any) string {
		tok, err := jwt.NewBuilder().Claim("user_name", "user@example.com").Claim("authorities", roles).
			Expiration(time.Now().Add(time.Hour)).Build()
		require.NoError(t, err)
		signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256(), priv))
		require.NoError(t, err)
		return "Bearer " + string(signed)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(security.NewOAuth2Middleware(keySet, "ROLE_USER", []string{"/management/*"}))
	RegisterEndpoints(r, pdf.NewMergeService(&fakeMerger{t: t}, pdf.Ebook, time.Minute), testLimits)
	management.RegisterEndpoints(r)

	withToken := func(auth string) func() *http.Request {
		return func() *http.Request {
			req := mergeRequest(t, twoPDFs, "a.pdf")
			if auth != "" {
				req.Header.Set("Authorization", auth)
			}
			return req
		}
	}
	cases := []struct {
		name string
		req  func() *http.Request
		want int
	}{
		{"merge without token", withToken(""), http.StatusUnauthorized},
		{"merge with wrong role", withToken(token("ROLE_BUDGET")), http.StatusForbidden},
		{"merge with required role", withToken(token("ROLE_USER")), http.StatusOK},
		{"health is open", func() *http.Request { return httptest.NewRequest(http.MethodGet, "/management/health", nil) }, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, tc.req())
			assert.Equal(t, tc.want, w.Code)
		})
	}
}
