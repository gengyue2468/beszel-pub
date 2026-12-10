package api_test

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gengyue2468/beszel-pub/internal/api"
	"github.com/gengyue2468/beszel-pub/internal/beszel"
)

type stubService struct {
	snap    beszel.Snapshot
	snapErr error
	stats   beszel.SystemStatsResponse
	statErr error
}

func (s *stubService) Snapshot(_ context.Context) (beszel.Snapshot, error) {
	return s.snap, s.snapErr
}

func (s *stubService) SystemStats(_ context.Context, _, _ string, _ int) (beszel.SystemStatsResponse, error) {
	return s.stats, s.statErr
}

func (s *stubService) MonitorStats(_ context.Context, _, _ string, _ int) (beszel.MonitorStatsResponse, error) {
	return beszel.MonitorStatsResponse{}, nil
}

type pipeResponseWriter struct {
	header http.Header
	status int
	pw     *io.PipeWriter
}

func (w *pipeResponseWriter) Header() http.Header         { return w.header }
func (w *pipeResponseWriter) WriteHeader(code int)        { w.status = code }
func (w *pipeResponseWriter) Write(p []byte) (int, error) { return w.pw.Write(p) }
func (w *pipeResponseWriter) Flush()                      {}

func TestHealthAndSnapshotRoutes(t *testing.T) {
	svc := &stubService{
		snap: beszel.Snapshot{
			GeneratedAt: "2026-12-09T10:00:00.000Z",
			Nodes:       []beszel.Node{},
		},
	}
	h := api.New(svc, nil)

	t.Run("health", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("snapshot ok", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/beszel", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		var snap beszel.Snapshot
		if err := json.NewDecoder(rec.Body).Decode(&snap); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if snap.GeneratedAt != "2026-12-09T10:00:00.000Z" {
			t.Fatalf("unexpected generatedAt: %q", snap.GeneratedAt)
		}
	})

	t.Run("config error maps to 503", func(t *testing.T) {
		errSvc := &stubService{snapErr: beszel.ErrConfig}
		rec := httptest.NewRecorder()
		api.New(errSvc, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/beszel", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503, got %d", rec.Code)
		}
	})

	t.Run("invalid limit maps to 400", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/beszel/systems/sys1/stats?limit=abc", nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})
	t.Run("stats overload maps to 503 with retry", func(t *testing.T) {
		rec := httptest.NewRecorder()
		api.New(&stubService{statErr: beszel.ErrTooManyStatsRequests}, nil).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/beszel/systems/sys1/stats", nil))
		if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") != "1" {
			t.Fatalf("unexpected response: %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
		}
	})
}

func TestEventsRouteGzip(t *testing.T) {
	svc := &stubService{
		snap: beszel.Snapshot{
			GeneratedAt: "2026-12-09T10:00:00.000Z",
			Nodes:       []beszel.Node{},
		},
	}
	hub := beszel.NewEventHubWithOptions(svc.Snapshot, time.Hour, time.Hour, time.Hour, nil)
	defer hub.Close()

	h := api.WithCORS(api.New(svc, hub), []string{"https://status.example.com"})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pr, pw := io.Pipe()
	rw := &pipeResponseWriter{
		header: make(http.Header),
		pw:     pw,
	}

	req := httptest.NewRequest(http.MethodGet, "/api/beszel/events", nil).WithContext(ctx)
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("Origin", "https://status.example.com")

	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { _ = pw.Close() }()
		h.ServeHTTP(rw, req)
	}()

	gz, err := gzip.NewReader(pr)
	if err != nil {
		t.Fatalf("gzip reader failed: %v", err)
	}

	buf := make([]byte, 512)
	n, err := gz.Read(buf)
	if err != nil && err != io.EOF {
		t.Fatalf("read gzipped sse failed: %v", err)
	}
	cancel()
	_ = pr.Close()
	<-done

	if rw.status != http.StatusOK {
		t.Fatalf("expected 200, got %d", rw.status)
	}
	if rw.header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip Content-Encoding, got %q", rw.header.Get("Content-Encoding"))
	}
	if rw.header.Get("Access-Control-Allow-Origin") != "https://status.example.com" ||
		!strings.Contains(strings.Join(rw.header.Values("Vary"), ","), "Origin") ||
		!strings.Contains(strings.Join(rw.header.Values("Vary"), ","), "Accept-Encoding") {
		t.Fatalf("unexpected SSE CORS headers: %v", rw.header)
	}
	chunk := string(buf[:n])
	if !strings.Contains(chunk, "event: snapshot") {
		t.Fatalf("expected snapshot event, got %q", chunk)
	}
}
