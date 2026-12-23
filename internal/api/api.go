package api

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gengyue2468/beszel-pub/internal/beszel"
)

const (
	jsonWriteTimeout = 30 * time.Second
	sseFrameTimeout  = 15 * time.Second
)

// Service is the subset of beszel.Client required by the HTTP handlers.
type Service interface {
	Snapshot(ctx context.Context) (beszel.Snapshot, error)
	SystemStats(ctx context.Context, systemID, statsType string, limit int) (beszel.SystemStatsResponse, error)
	MonitorStats(ctx context.Context, systemID, statsType string, limit int) (beszel.MonitorStatsResponse, error)
}

// New returns the HTTP handler for the beszel-pub API.
// If hub is nil, a default EventHub backed by svc.Snapshot is created.
func New(svc Service, hub *beszel.EventHub) http.Handler {
	if hub == nil {
		hub = beszel.NewEventHub(svc.Snapshot)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/snapshot", handleSnapshot(svc))
	mux.HandleFunc("GET /api/events", handleEvents(hub))
	mux.HandleFunc("GET /api/systems/{id}/stats", handleSystemStats(svc))
	mux.HandleFunc("GET /api/systems/{id}/monitors/stats", handleMonitorStats(svc))
	return mux
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	setWriteDeadline(w, jsonWriteTimeout)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleSnapshot(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setWriteDeadline(w, jsonWriteTimeout)
		snap, err := svc.Snapshot(r.Context())
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, snap)
	}
}

func handleSystemStats(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setWriteDeadline(w, jsonWriteTimeout)
		systemID := r.PathValue("id")
		q := r.URL.Query()
		statsType := q.Get("type")
		limit := 0
		if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
			parsed, err := strconv.Atoi(rawLimit)
			if err != nil || parsed <= 0 {
				writeErrorJSON(w, http.StatusBadRequest, "BAD_REQUEST", "invalid limit parameter")
				return
			}
			limit = parsed
		}

		res, err := svc.SystemStats(r.Context(), systemID, statsType, limit)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

func handleMonitorStats(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setWriteDeadline(w, jsonWriteTimeout)
		systemID := r.PathValue("id")
		q := r.URL.Query()
		statsType := q.Get("type")
		limit := 0
		if rawLimit := strings.TrimSpace(q.Get("limit")); rawLimit != "" {
			parsed, err := strconv.Atoi(rawLimit)
			if err != nil || parsed <= 0 {
				writeErrorJSON(w, http.StatusBadRequest, "BAD_REQUEST", "invalid limit parameter")
				return
			}
			limit = parsed
		}

		res, err := svc.MonitorStats(r.Context(), systemID, statsType, limit)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

func handleEvents(hub *beszel.EventHub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sub, err := hub.Subscribe(r.Context())
		if err != nil {
			setWriteDeadline(w, jsonWriteTimeout)
			writeServiceError(w, err)
			return
		}
		defer sub.Cancel()

		rc := http.NewResponseController(w)
		_ = rc.SetWriteDeadline(time.Time{})

		useGzip := acceptsGzip(r.Header.Get("Accept-Encoding"))
		h := w.Header()
		h.Set("Content-Type", "text/event-stream; charset=utf-8")
		h.Set("Cache-Control", "no-store, no-transform")
		h.Set("X-Accel-Buffering", "no")
		h.Add("Vary", "Accept-Encoding")
		if useGzip {
			h.Set("Content-Encoding", "gzip")
		}
		w.WriteHeader(http.StatusOK)

		var out io.Writer = w
		var gz *gzip.Writer
		if useGzip {
			var gzErr error
			gz, gzErr = gzip.NewWriterLevel(w, 6)
			if gzErr == nil {
				out = gz
				defer func() { _ = gz.Close() }()
			}
		}

		for {
			select {
			case <-r.Context().Done():
				return
			case frame, ok := <-sub.Events:
				if !ok {
					return
				}
				_ = rc.SetWriteDeadline(time.Now().Add(sseFrameTimeout))
				if _, err := io.WriteString(out, frame); err != nil {
					return
				}
				if gz != nil {
					if err := gz.Flush(); err != nil {
						return
					}
				}
				if err := rc.Flush(); err != nil {
					return
				}
				_ = rc.SetWriteDeadline(time.Time{})
			}
		}
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, beszel.ErrInvalidParam):
		writeErrorJSON(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request parameters")
	case errors.Is(err, beszel.ErrConfig):
		writeErrorJSON(w, http.StatusServiceUnavailable, "CONFIG_ERROR", "Beszel configuration is missing or invalid")
	case errors.Is(err, beszel.ErrTooManySubscribers):
		writeErrorJSON(w, http.StatusServiceUnavailable, "TOO_MANY_SUBSCRIBERS", "too many event subscribers")
	case errors.Is(err, beszel.ErrTooManyStatsRequests):
		w.Header().Set("Retry-After", "1")
		writeErrorJSON(w, http.StatusServiceUnavailable, "RATE_LIMITED", "too many statistics requests")
	default:
		writeErrorJSON(w, http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Beszel data is unavailable")
	}
}

func writeErrorJSON(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error":  message,
		"code":   code,
		"status": status,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func setWriteDeadline(w http.ResponseWriter, d time.Duration) {
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Now().Add(d))
}

func acceptsGzip(header string) bool {
	var (
		hasGzip     bool
		gzipQ       float64
		hasWildcard bool
		wildcardQ   float64
	)
	for item := range strings.SplitSeq(header, ",") {
		parts := strings.Split(strings.TrimSpace(strings.ToLower(item)), ";")
		if len(parts) == 0 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		if name != "gzip" && name != "*" {
			continue
		}
		q := 1.0
		for _, param := range parts[1:] {
			p := strings.TrimSpace(param)
			if strings.HasPrefix(p, "q=") {
				v, err := strconv.ParseFloat(strings.TrimSpace(p[2:]), 64)
				if err != nil || v < 0 || v > 1 {
					q = 0
				} else {
					q = v
				}
				break
			}
		}
		if name == "gzip" {
			hasGzip = true
			gzipQ = q
		} else {
			hasWildcard = true
			wildcardQ = q
		}
	}
	if hasGzip {
		return gzipQ > 0
	}
	if hasWildcard {
		return wildcardQ > 0
	}
	return false
}
