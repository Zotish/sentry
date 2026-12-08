package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func code(n int, b byte) string {
	return base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{b}, n))
}
func TestVaultAPI(t *testing.T) {
	dir := t.TempDir()
	h := handler(&Store{Dir: dir}, http.NotFoundHandler())
	id := code(18, 1)
	token := code(32, 2)
	env := Envelope{1, id, 1, KDF{"PBKDF2-SHA256", 600000, code(16, 3)}, code(12, 4), code(32, 5)}
	zero := int64(0)
	one := int64(1)
	call := func(method, tok string, body any, origin string) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest(method, "http://localhost:8080/api/v1/vaults/"+id, bytes.NewReader(b))
		r.Header.Set("Authorization", "Bearer "+tok)
		r.Header.Set("Content-Type", "application/json")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	want := func(w *httptest.ResponseRecorder, status int) {
		t.Helper()
		if w.Code != status {
			t.Fatalf("want %d got %d: %s", status, w.Code, w.Body.String())
		}
	}
	want(call("PUT", token, Update{&zero, env}, ""), 200)
	want(call("GET", token, nil, ""), 200)
	want(call("GET", code(32, 9), nil, ""), 404)
	want(call("GET", "invalid", nil, ""), 401)
	want(call("PUT", token, Update{&zero, env}, ""), 409)
	env.Revision = 2
	want(call("PUT", token, Update{&one, env}, "https://untrusted.example"), 403)
	want(call("PUT", token, Update{&one, env}, ""), 200)
	want(call("PUT", token, map[string]any{"expectedRevision": 2, "envelope": env, "password": "not allowed"}, ""), 400)
	raw, e := os.ReadFile(filepath.Join(dir, id+".json"))
	if e != nil || strings.Contains(string(raw), token) {
		t.Fatal("raw token stored or no record")
	}
	want(call("GET", token, nil, ""), 200)
}
func TestEnvelopeValidation(t *testing.T) {
	e := Envelope{1, code(18, 1), 1, KDF{"PBKDF2-SHA256", 600000, code(16, 3)}, code(12, 4), code(32, 5)}
	if !validEnvelope(e) {
		t.Fatal("valid rejected")
	}
	e.KDF.Iterations = 1
	if validEnvelope(e) {
		t.Fatal("weak KDF accepted")
	}
}
