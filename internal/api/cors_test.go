package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gengyue2468/beszel-pub/internal/api"
)

func TestParseAllowedOrigins(t *testing.T) {
	for _, input := range []string{"*", "null", "https://*.example.com", "https://example.com/path", "https://user@example.com", "https://example.com?x=1", "file:///tmp"} {
		if _, err := api.ParseAllowedOrigins(input); err == nil {
			t.Errorf("expected invalid origin %q", input)
		}
	}
	origins, err := api.ParseAllowedOrigins("https://status.example.com, http://localhost:5173")
	if err != nil || len(origins) != 2 {
		t.Fatalf("unexpected origins: %v, %v", origins, err)
	}
}

func TestCORSReadAndPreflight(t *testing.T) {
	origins := []string{"https://status.example.com"}
	handler := api.WithCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Accept-Encoding")
		w.WriteHeader(http.StatusBadGateway)
	}), origins)
	for _, tc := range []struct {
		name, method, origin, requestMethod, requestHeaders string
		status                                              int
		allow                                               bool
	}{
		{"allowed error response", "GET", origins[0], "", "", 502, true},
		{"untrusted get", "GET", "https://other.example.com", "", "", 502, false},
		{"no origin", "GET", "", "", "", 502, false},
		{"allowed preflight", "OPTIONS", origins[0], "GET", "accept, last-event-id", 204, true},
		{"untrusted preflight", "OPTIONS", "https://other.example.com", "GET", "", 403, false},
		{"disallowed method", "OPTIONS", origins[0], "POST", "", 403, false},
		{"disallowed header", "OPTIONS", origins[0], "GET", "authorization", 403, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/snapshot", nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Access-Control-Request-Method", tc.requestMethod)
			req.Header.Set("Access-Control-Request-Headers", tc.requestHeaders)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d", rec.Code, tc.status)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); (got != "") != tc.allow || (got != "" && got != tc.origin) {
				t.Fatalf("unexpected allow origin %q", got)
			}
			if !strings.Contains(strings.Join(rec.Header().Values("Vary"), ","), "Origin") {
				t.Fatal("missing Vary: Origin")
			}
			if rec.Header().Get("Access-Control-Allow-Credentials") != "" {
				t.Fatal("credentials must not be enabled")
			}
		})
	}
}

func TestCORSDisabledByDefault(t *testing.T) {
	handler := api.WithCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), nil)
	req := httptest.NewRequest("GET", "/api/snapshot", nil)
	req.Header.Set("Origin", "https://status.example.com")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unexpected CORS access")
	}
}
