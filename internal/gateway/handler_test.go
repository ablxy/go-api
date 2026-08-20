package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServeHTTP_ForwardsAllowedPath(t *testing.T) {
	t.Parallel()

	var gotPath, gotAuth, gotBody string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upstream.Close()

	h := NewProxyHandler(upstream.URL, "secret", upstream.Client())
	req := httptest.NewRequest(http.MethodPost, "/v1/audio/transcriptions", strings.NewReader("audio-bytes"))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gotPath != "/v1/audio/transcriptions" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotAuth != "Bearer "+"secret" {
		t.Fatalf("auth = %q", gotAuth)
	}
	if gotBody != "audio-bytes" {
		t.Fatalf("body = %q", gotBody)
	}
	if rec.Body.String() != `{"ok":true}` {
		t.Fatalf("response body = %q", rec.Body.String())
	}
}

func TestServeHTTP_RejectsUnsupportedPath(t *testing.T) {
	t.Parallel()

	h := NewProxyHandler("http://example.com", "secret", nil)
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader("{}"))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestServeHTTP_RejectsNonPostMethod(t *testing.T) {
	t.Parallel()

	h := NewProxyHandler("http://example.com", "secret", nil)
	req := httptest.NewRequest(http.MethodGet, "/v1/audio/speech", nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
