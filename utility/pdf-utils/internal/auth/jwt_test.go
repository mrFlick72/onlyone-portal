package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v3/jwa"
	"github.com/lestrrat-go/jwx/v3/jwk"
	"github.com/lestrrat-go/jwx/v3/jwt"
)

type tokenSpec struct {
	userName    string
	authorities []any
	expiresIn   time.Duration
}

func keys(t *testing.T) (jwk.Key, jwk.Set) {
	t.Helper()
	raw, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := jwk.Import(raw)
	if err != nil {
		t.Fatal(err)
	}
	_ = priv.Set(jwk.KeyIDKey, "test")
	pub, err := priv.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	set := jwk.NewSet()
	_ = set.AddKey(pub)
	return priv, set
}

func sign(t *testing.T, key jwk.Key, spec tokenSpec) string {
	t.Helper()
	b := jwt.NewBuilder().Expiration(time.Now().Add(spec.expiresIn))
	if spec.userName != "" {
		b = b.Claim("user_name", spec.userName)
	}
	if spec.authorities != nil {
		b = b.Claim("authorities", spec.authorities)
	}
	tok, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256(), key))
	if err != nil {
		t.Fatal(err)
	}
	return string(signed)
}

func TestMiddleware(t *testing.T) {
	key, set := keys(t)
	otherKey, _ := keys(t)
	valid := tokenSpec{userName: "user@example.com", authorities: []any{"ROLE_USER"}, expiresIn: time.Hour}

	cases := []struct {
		name   string
		method string
		header string
		want   int
	}{
		{"valid token with required role", http.MethodPost, "Bearer " + sign(t, key, valid), http.StatusOK},
		{"missing header", http.MethodPost, "", http.StatusUnauthorized},
		{"not a bearer header", http.MethodPost, "Basic abc", http.StatusUnauthorized},
		{"garbage token", http.MethodPost, "Bearer not-a-jwt", http.StatusUnauthorized},
		{"signed by an unknown key", http.MethodPost, "Bearer " + sign(t, otherKey, valid), http.StatusUnauthorized},
		{"expired", http.MethodPost, "Bearer " + sign(t, key, tokenSpec{userName: "u", authorities: []any{"ROLE_USER"}, expiresIn: -time.Hour}), http.StatusUnauthorized},
		{"no user_name", http.MethodPost, "Bearer " + sign(t, key, tokenSpec{authorities: []any{"ROLE_USER"}, expiresIn: time.Hour}), http.StatusUnauthorized},
		{"no authorities", http.MethodPost, "Bearer " + sign(t, key, tokenSpec{userName: "u", expiresIn: time.Hour}), http.StatusForbidden},
		{"wrong authorities", http.MethodPost, "Bearer " + sign(t, key, tokenSpec{userName: "u", authorities: []any{"ROLE_BUDGET"}, expiresIn: time.Hour}), http.StatusForbidden},
		{"preflight passes through", http.MethodOptions, "", http.StatusOK},
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := Middleware(set, "ROLE_USER", log)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/merge", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}
