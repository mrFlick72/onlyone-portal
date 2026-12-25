package pdf

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/middleware/security"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/web/management"
	"github.com/mrflick72/onlyone-portal/utility/pdf-utils/internal/pdf"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testLimits = Limits{MaxUploadMB: 10, MaxConcurrentJobs: 1, ProcessingTimeout: time.Minute}

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	RegisterEndpoints(r, pdf.NewProcessor("ebook"), testLimits)
	return r
}

// onePagePDF returns a minimal valid one-page PDF showing text.
func onePagePDF(text string) []byte {
	stream := fmt.Sprintf("BT /F1 24 Tf 20 100 Td (%s) Tj ET", text)
	objs := []string{
		"<</Type/Catalog/Pages 2 0 R>>",
		"<</Type/Pages/Kids[3 0 R]/Count 1>>",
		"<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>",
		fmt.Sprintf("<</Length %d>>stream\n%s\nendstream", len(stream), stream),
		"<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>",
	}
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objs))
	for i, o := range objs {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<</Size %d/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return out.Bytes()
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

func TestMergeReturnsOnePDFInUploadOrder(t *testing.T) {
	files := map[string][]byte{"a.pdf": onePagePDF("first"), "b.pdf": onePagePDF("second")}
	w := httptest.NewRecorder()
	setupRouter().ServeHTTP(w, mergeRequest(t, files, "b.pdf", "a.pdf"))

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Header().Get("Content-Disposition"), "merged.pdf")
	assert.True(t, bytes.HasPrefix(w.Body.Bytes(), []byte("%PDF-")))

	// Order check needs pdftotext; the status/content checks above always run.
	if _, err := exec.LookPath("pdftotext"); err == nil {
		cmd := exec.Command("pdftotext", "-", "-")
		cmd.Stdin = bytes.NewReader(w.Body.Bytes())
		text, err := cmd.Output()
		require.NoError(t, err)
		assert.Equal(t, "second first", strings.Join(strings.Fields(string(text)), " "))
	}
}

func TestMergeRejectsEmptyUpload(t *testing.T) {
	w := httptest.NewRecorder()
	setupRouter().ServeHTTP(w, mergeRequest(t, nil))

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMergeRejectsFilesWithoutPDFSignature(t *testing.T) {
	cases := map[string]string{
		"postscript named .pdf": "%!PS-Adobe-3.0\n(hi) print\n",
		"leading bytes":         " %PDF-1.4\n",
		"too short":             "%PD",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			setupRouter().ServeHTTP(w, mergeRequest(t, map[string][]byte{"doc.pdf": []byte(content)}, "doc.pdf"))

			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestMergeRejectsNonPDFExtension(t *testing.T) {
	w := httptest.NewRecorder()
	setupRouter().ServeHTTP(w, mergeRequest(t, map[string][]byte{"doc.txt": onePagePDF("x")}, "doc.txt"))

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMergeRejectsWhenAllJobSlotsAreBusy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	e := &PdfEndpoints{processor: pdf.NewProcessor("ebook"), limits: testLimits, jobs: make(chan struct{}, 1)}
	r.POST("/api/merge", e.merge)
	e.jobs <- struct{}{} // the only slot is taken

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/merge", nil))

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
	RegisterEndpoints(r, pdf.NewProcessor("ebook"), testLimits)
	management.RegisterEndpoints(r)

	files := map[string][]byte{"a.pdf": onePagePDF("first")}
	cases := []struct {
		name string
		req  func() *http.Request
		want int
	}{
		{"merge without token", func() *http.Request { return mergeRequest(t, files, "a.pdf") }, http.StatusUnauthorized},
		{"merge with wrong role", func() *http.Request {
			req := mergeRequest(t, files, "a.pdf")
			req.Header.Set("Authorization", token("ROLE_BUDGET"))
			return req
		}, http.StatusForbidden},
		{"merge with required role", func() *http.Request {
			req := mergeRequest(t, files, "a.pdf")
			req.Header.Set("Authorization", token("ROLE_USER"))
			return req
		}, http.StatusOK},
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
