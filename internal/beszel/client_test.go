package beszel

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func handlerTransport(h http.Handler) http.RoundTripper {
	return roundTripFunc(func(r *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec.Result(), nil
	})
}

func makeTestJWT(exp time.Time) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d}`, exp.Unix())))
	return header + "." + payload + ".sig"
}

func TestValidateConfig(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"empty", Config{}, true},
		{"non-loopback http", Config{BaseURL: "http://beszel.example.com", Email: "a@b.c", Password: "p"}, true},
		{"query string", Config{BaseURL: "https://beszel.example.com?x=1", Email: "a@b.c", Password: "p"}, true},
		{"userinfo", Config{BaseURL: "https://user:pass@beszel.example.com", Email: "a@b.c", Password: "p"}, true},
		{"loopback http", Config{BaseURL: "http://127.0.0.1:8090", Email: "a@b.c", Password: "p"}, false},
		{"https ok", Config{BaseURL: "https://beszel.example.com/sub", Email: "a@b.c", Password: "p"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := validateConfig(tc.cfg)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateConfig(%+v) err=%v, wantErr=%v", tc.cfg, err, tc.wantErr)
			}
		})
	}
}

func TestStatsFetchLimitSharedAcrossEndpoints(t *testing.T) {
	c := NewClient(Config{BaseURL: "https://beszel.example.com", Email: "viewer@example.com", Password: "secret", DisableRealtime: true})
	defer c.Close()
	for range maxStatsFetches {
		c.statsSlots <- struct{}{}
	}
	if _, err := c.SystemStats(context.Background(), "sys1", "1m", 60); !errors.Is(err, ErrTooManyStatsRequests) {
		t.Fatalf("expected system stats overload, got %v", err)
	}
	if _, err := c.MonitorStats(context.Background(), "sys1", "1m", 60); !errors.Is(err, ErrTooManyStatsRequests) {
		t.Fatalf("expected monitor stats overload, got %v", err)
	}
	if len(c.statsInflight) != 0 || len(c.monitorStatsInflight) != 0 {
		t.Fatal("overloaded requests must not leave in-flight entries")
	}
}

func TestClientSnapshotAndSystemStats(t *testing.T) {
	var authCalls atomic.Int32
	token := makeTestJWT(time.Now().Add(time.Hour))

	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/collections/users/auth-with-password":
			authCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"token": token})
		case "/api/collections/systems/records":
			if r.Header.Get("Authorization") != token {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"totalPages": 1,
				"items": []any{
					map[string]any{
						"id":      "sys1",
						"name":    "Tokyo-01",
						"tags":    []any{"prod", "tokyo"},
						"status":  "up",
						"updated": "2026-12-09 10:00:00.000Z",
						"info": map[string]any{
							"cpu": 18.5,
							"mp":  42.0,
							"dp":  30.0,
							"sp":  25.0,
							"ip":  12.5,
							"ls":  1767000000,
							"pvc": true,
							"pve": []any{2, 1},
							"cn":  []any{3, 1},
							"u":   86400,
							"v":   "0.11.0",
							"la":  []any{0.5, 0.4, 0.3},
							"sv":  []any{120, 2},
							"pu":  []any{9, 3},
						},
					},
				},
			})
		case "/api/collections/network_monitors/records":
			_ = json.NewEncoder(w).Encode(map[string]any{"totalPages": 1, "items": []any{}})
		case "/api/collections/system_details/records":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"totalPages": 1,
				"items": []any{
					map[string]any{
						"id":      "det1",
						"system":  "sys1",
						"os_name": "Debian 12",
						"kernel":  "6.1.0",
						"cpu":     "AMD EPYC",
						"arch":    "amd64",
						"cores":   4,
						"threads": 8,
						"sockets": 2,
						"memory":  16_000_000_000,
						"podman":  true,
					},
				},
			})
		case "/api/collections/system_stats/records":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"totalPages": 1,
				"items": []any{
					map[string]any{
						"created": "2026-12-09 10:00:00.000Z",
						"stats": map[string]any{
							"cpu":  20.0,
							"mp":   45.0,
							"mem":  []any{8_000_000_000, 3_600_000_000},
							"b":    []any{1024, 2048},
							"it":   1000,
							"iu":   100,
							"swio": []any{4096, 1024},
							"tcp":  []any{10, 2, 15},
							"nie": map[string]any{
								"eth0": []any{1, 2, 3, 4},
							},
						},
					},
					map[string]any{
						"created": "2026-12-09 09:59:00.000Z",
						"stats": map[string]any{
							"cpu": 15.0,
							"mp":  40.0,
						},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	client := newClientWithOptions(Config{
		BaseURL:         "https://beszel.example.com",
		Email:           "viewer@example.com",
		Password:        "secret",
		DisableRealtime: true,
	}, handlerTransport(mux), nil)
	defer client.Close()

	snap, err := client.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snap.Nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(snap.Nodes))
	}
	n := snap.Nodes[0]
	if n.ID != "sys1" || n.Name == nil || *n.Name != "Tokyo-01" || n.OS == nil || *n.OS != "Debian 12" {
		t.Fatalf("unexpected node: %+v", n)
	}
	if n.Arch == nil || *n.Arch != "amd64" {
		t.Fatalf("unexpected arch: %v", n.Arch)
	}
	if n.Sockets == nil || *n.Sockets != 2 {
		t.Fatalf("unexpected sockets: %v", n.Sockets)
	}
	if n.MemoryTotalBytes == nil || *n.MemoryTotalBytes != 8_000_000_000 {
		t.Fatalf("expected stats memory total to win over details, got %v", n.MemoryTotalBytes)
	}
	if n.CPUPercent == nil || *n.CPUPercent != 18.5 {
		t.Fatalf("unexpected cpuPercent: %v", n.CPUPercent)
	}
	if len(n.Tags) != 2 || n.Tags[0] != "prod" || n.Tags[1] != "tokyo" {
		t.Fatalf("unexpected tags: %+v", n.Tags)
	}
	if n.LastSeenAt == nil || *n.LastSeenAt == "" {
		t.Fatalf("unexpected lastSeenAt: %v", n.LastSeenAt)
	}
	if n.SwapPercent == nil || *n.SwapPercent != 25 || n.InodesPercent == nil || *n.InodesPercent != 12.5 {
		t.Fatalf("unexpected info percentages: swap=%v inodes=%v", n.SwapPercent, n.InodesPercent)
	}
	if n.Pve == nil || !n.Pve.Configured || n.Pve.TotalGuests == nil || *n.Pve.TotalGuests != 2 ||
		n.Pve.RunningGuests == nil || *n.Pve.RunningGuests != 1 {
		t.Fatalf("unexpected pve: %+v", n.Pve)
	}
	if n.Containers == nil || n.Containers.Running == nil || *n.Containers.Running != 3 ||
		n.Containers.Issues == nil || *n.Containers.Issues != 1 {
		t.Fatalf("unexpected containers: %+v", n.Containers)
	}
	if n.InodesUsed == nil || *n.InodesUsed != 100 || n.InodesTotal == nil || *n.InodesTotal != 1000 {
		t.Fatalf("unexpected inodes: used=%v total=%v", n.InodesUsed, n.InodesTotal)
	}
	if n.SwapIO == nil || n.SwapIO.InBytesPerSecond == nil || *n.SwapIO.InBytesPerSecond != 4096 {
		t.Fatalf("unexpected swap io: %+v", n.SwapIO)
	}
	if n.TcpConnections == nil || n.TcpConnections.Established == nil || *n.TcpConnections.Established != 10 {
		t.Fatalf("unexpected tcp: %+v", n.TcpConnections)
	}
	if iface := n.Network.Interfaces["eth0"]; iface.ErrorsSent == nil || *iface.ErrorsSent != 1 {
		t.Fatalf("unexpected interface errors: %+v", iface)
	}
	if authCalls.Load() != 1 {
		t.Fatalf("expected 1 auth call, got %d", authCalls.Load())
	}

	// Historical stats should be returned in chronological order.
	hist, err := client.SystemStats(context.Background(), "sys1", "1m", 10)
	if err != nil {
		t.Fatalf("SystemStats failed: %v", err)
	}
	if len(hist.Points) != 2 {
		t.Fatalf("expected 2 points, got %d", len(hist.Points))
	}
	if hist.Points[0].CreatedAt != "2026-12-09T09:59:00.000Z" || hist.Points[1].CreatedAt != "2026-12-09T10:00:00.000Z" {
		t.Fatalf("expected chronological order, got %+v", hist.Points)
	}

	// Invalid params should return ErrInvalidParam.
	if _, err := client.SystemStats(context.Background(), "bad id!", "1m", 10); !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam for bad id, got %v", err)
	}
	if _, err := client.SystemStats(context.Background(), "sys1", "999m", 10); !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam for bad type, got %v", err)
	}
}

func TestSnapshotDetailsFallbacks(t *testing.T) {
	token := makeTestJWT(time.Now().Add(time.Hour))
	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/collections/users/auth-with-password":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": token})
		case "/api/collections/systems/records":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"totalPages": 1,
				"items": []any{
					map[string]any{
						"id":      "sys2",
						"name":    "Osaka-01",
						"status":  "paused",
						"updated": "2026-12-09 10:00:00.000Z",
						"info": map[string]any{
							"p": true,
						},
					},
				},
			})
		case "/api/collections/network_monitors/records":
			_ = json.NewEncoder(w).Encode(map[string]any{"totalPages": 1, "items": []any{}})
		case "/api/collections/system_details/records":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"totalPages": 1,
				"items": []any{
					map[string]any{
						"id":     "det2",
						"system": "sys2",
						"arch":   "arm64",
						"memory": 17_179_869_184,
					},
				},
			})
		case "/api/collections/system_stats/records":
			// Paused systems have no recent stats; capacities come from details.
			_ = json.NewEncoder(w).Encode(map[string]any{"totalPages": 1, "items": []any{}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	client := newClientWithOptions(Config{
		BaseURL:         "https://beszel.example.com",
		Email:           "viewer@example.com",
		Password:        "secret",
		DisableRealtime: true,
	}, handlerTransport(mux), nil)
	defer client.Close()

	snap, err := client.Snapshot(context.Background())
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snap.Nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(snap.Nodes))
	}
	n := snap.Nodes[0]
	if n.Arch == nil || *n.Arch != "arm64" {
		t.Fatalf("unexpected arch: %v", n.Arch)
	}
	if n.Sockets != nil {
		t.Fatalf("expected nil sockets, got %v", *n.Sockets)
	}
	if n.MemoryTotalBytes == nil || *n.MemoryTotalBytes != 17_179_869_184 {
		t.Fatalf("expected memory total from details, got %v", n.MemoryTotalBytes)
	}
	if n.MemoryUsedBytes != nil {
		t.Fatalf("expected nil memory used, got %v", *n.MemoryUsedBytes)
	}
}

func TestPruneCache(t *testing.T) {
	now := time.Now()
	cache := map[string]cacheEntry[int]{
		"expired": {value: 1, expiresAt: now.Add(-time.Second)},
		"soon":    {value: 2, expiresAt: now.Add(time.Second)},
		"later":   {value: 3, expiresAt: now.Add(time.Minute)},
	}

	pruneCache(cache, now, 10)
	if _, ok := cache["expired"]; ok {
		t.Fatalf("expected expired entry to be pruned")
	}
	if len(cache) != 2 {
		t.Fatalf("expected 2 live entries, got %d", len(cache))
	}

	pruneCache(cache, now, 1)
	if len(cache) != 1 {
		t.Fatalf("expected 1 entry after eviction, got %d", len(cache))
	}
	if entry, ok := cache["later"]; !ok || entry.value != 3 {
		t.Fatalf("expected the latest-expiring entry to survive, got %+v", cache)
	}
}

func TestSystemStatsSingleflightIsolatesLeaderContext(t *testing.T) {
	token := makeTestJWT(time.Now().Add(time.Hour))
	var upstreamCalls atomic.Int32
	started := make(chan struct{}, 1)
	release := make(chan struct{})

	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/collections/users/auth-with-password":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": token})
		case "/api/collections/system_stats/records":
			upstreamCalls.Add(1)
			select {
			case started <- struct{}{}:
			default:
			}
			<-release
			_ = json.NewEncoder(w).Encode(map[string]any{
				"totalPages": 1,
				"items": []any{
					map[string]any{
						"created": "2026-12-09 10:00:00.000Z",
						"stats":   map[string]any{"cpu": 11.0},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	client := newClientWithOptions(Config{
		BaseURL:         "https://beszel.example.com",
		Email:           "viewer@example.com",
		Password:        "secret",
		DisableRealtime: true,
	}, handlerTransport(mux), nil)
	defer client.Close()

	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	defer cancelLeader()
	leaderErr := make(chan error, 1)
	go func() {
		_, err := client.SystemStats(leaderCtx, "sys1", "1m", 10)
		leaderErr <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("upstream request did not start")
	}
	cancelLeader()

	var followerResp SystemStatsResponse
	followerErr := make(chan error, 1)
	go func() {
		res, err := client.SystemStats(context.Background(), "sys1", "1m", 10)
		followerResp = res
		followerErr <- err
	}()
	// Let the follower join the in-flight call before the upstream responds.
	time.Sleep(50 * time.Millisecond)
	close(release)

	if err := <-leaderErr; !errors.Is(err, context.Canceled) {
		t.Fatalf("leader should report its own cancellation, got %v", err)
	}
	if err := <-followerErr; err != nil {
		t.Fatalf("follower should succeed despite leader cancellation, got %v", err)
	}
	if len(followerResp.Points) != 1 {
		t.Fatalf("expected 1 point for the follower, got %d", len(followerResp.Points))
	}
	if got := upstreamCalls.Load(); got != 1 {
		t.Fatalf("expected a single upstream request, got %d", got)
	}
}

func TestMonitorStatsPaginatesBeyondPerPage(t *testing.T) {
	token := makeTestJWT(time.Now().Add(time.Hour))
	var pages atomic.Int32
	requestedPages := make([]string, 0, 2)
	var mu sync.Mutex

	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/collections/users/auth-with-password":
			_ = json.NewEncoder(w).Encode(map[string]any{"token": token})
		case "/api/collections/network_monitor_stats/records":
			page := r.URL.Query().Get("page")
			mu.Lock()
			requestedPages = append(requestedPages, page)
			mu.Unlock()
			items := make([]any, 0, 20)
			for i := 0; i < 20; i++ {
				items = append(items, map[string]any{
					"created":       "2026-12-09 10:00:00.000Z",
					"monitor":       "mon1",
					"res_min":       1_000,
					"res_max":       1_000,
					"res_sum":       20_000,
					"total_count":   1,
					"success_count": 1,
				})
			}
			pages.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"totalPages": 2, "items": items})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	client := newClientWithOptions(Config{
		BaseURL:         "https://beszel.example.com",
		Email:           "viewer@example.com",
		Password:        "secret",
		DisableRealtime: true,
	}, handlerTransport(mux), nil)
	defer client.Close()

	// Four monitors -> fetchLimit = 40 (limit 10), larger than one page of results.
	client.cacheMu.Lock()
	client.cachedSnapshot = &Snapshot{Nodes: []Node{{ID: "sys1", Monitors: make([]NetworkMonitor, 4)}}}
	client.cacheMu.Unlock()

	res, err := client.MonitorStats(context.Background(), "sys1", "1m", 10)
	if err != nil {
		t.Fatalf("MonitorStats failed: %v", err)
	}
	if pages.Load() != 2 {
		t.Fatalf("expected 2 page requests, got %d", pages.Load())
	}
	if len(res.Points) != 40 {
		t.Fatalf("expected 40 points across pages, got %d", len(res.Points))
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requestedPages) != 2 || requestedPages[0] != "1" || requestedPages[1] != "2" {
		t.Fatalf("unexpected page sequence: %v", requestedPages)
	}
}

func TestMonitorStatsComputesAvgAndLoss(t *testing.T) {
	token := makeTestJWT(time.Now().Add(time.Hour))

	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/collections/users/auth-with-password":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"token": token})
		case "/api/collections/network_monitor_stats/records":
			if r.Header.Get("Authorization") != token {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"totalPages": 1,
				"items": []any{
					map[string]any{
						"created":       "2026-12-09 10:00:00.000Z",
						"monitor":       "mon1",
						"res_min":       1_200,  // 1.2 ms
						"res_max":       12_000, // 12 ms
						"res_sum":       20_000, // 5 ms average over 4 successes
						"total_count":   5,
						"success_count": 4,
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	client := newClientWithOptions(Config{
		BaseURL:         "https://beszel.example.com",
		Email:           "viewer@example.com",
		Password:        "secret",
		DisableRealtime: true,
	}, handlerTransport(mux), nil)
	defer client.Close()

	res, err := client.MonitorStats(context.Background(), "sys1", "1m", 10)
	if err != nil {
		t.Fatalf("MonitorStats failed: %v", err)
	}
	if len(res.Points) != 1 {
		t.Fatalf("expected 1 point, got %d", len(res.Points))
	}
	pt := res.Points[0]
	approx := func(name string, got *float64, want float64) {
		t.Helper()
		if got == nil || math.Abs(*got-want) > 1e-9 {
			t.Fatalf("%s = %v, want %v", name, got, want)
		}
	}
	approx("AvgMs", pt.AvgMs, 5)
	approx("MinMs", pt.MinMs, 1.2)
	approx("MaxMs", pt.MaxMs, 12)
	approx("LossPercent", pt.LossPercent, 20)

	if _, err := client.MonitorStats(context.Background(), "bad id!", "1m", 10); !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected ErrInvalidParam for bad id, got %v", err)
	}
}

func TestRealtimeOverlay(t *testing.T) {
	token := makeTestJWT(time.Now().Add(time.Hour))
	subscribed := make(chan string, 1)

	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/api/realtime" && r.Method == http.MethodGet {
			pr, pw := io.Pipe()
			go func() {
				defer func() { _ = pw.Close() }()
				_, _ = fmt.Fprint(pw, "event: PB_CONNECT\nid: cid1\ndata: {\"clientId\":\"cid1\"}\n\n")
				select {
				case topic := <-subscribed:
					_, _ = fmt.Fprintf(pw, "event: %s\ndata: {\"info\":{\"cpu\":77.5,\"mp\":55.0},\"stats\":{\"b\":[500,600]}}\n\n", topic)
					<-r.Context().Done()
				case <-r.Context().Done():
				}
			}()
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
				Body:       pr,
			}, nil
		}

		if r.URL.Path == "/api/realtime" && r.Method == http.MethodPost {
			var body struct {
				Subscriptions []string `json:"subscriptions"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if len(body.Subscriptions) > 0 {
				subscribed <- body.Subscriptions[0]
			}
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Header:     http.Header{},
				Body:       io.NopCloser(bytes.NewReader(nil)),
			}, nil
		}

		rec := httptest.NewRecorder()
		switch r.URL.Path {
		case "/api/collections/users/auth-with-password":
			_ = json.NewEncoder(rec).Encode(map[string]any{"token": token})
		case "/api/collections/systems/records":
			_ = json.NewEncoder(rec).Encode(map[string]any{
				"totalPages": 1,
				"items": []any{
					map[string]any{"id": "sys1", "name": "Node-1", "status": "up", "info": map[string]any{"cpu": 10.0}},
				},
			})
		case "/api/collections/network_monitors/records", "/api/collections/system_details/records", "/api/collections/system_stats/records":
			_ = json.NewEncoder(rec).Encode(map[string]any{"totalPages": 1, "items": []any{}})
		default:
			rec.WriteHeader(http.StatusNotFound)
		}
		return rec.Result(), nil
	})

	client := newClientWithOptions(Config{
		BaseURL:  "https://beszel.example.com",
		Email:    "viewer@example.com",
		Password: "secret",
	}, transport, nil)
	defer client.Close()

	// First call triggers realtime subscription.
	if _, err := client.Snapshot(context.Background()); err != nil {
		t.Fatalf("initial Snapshot failed: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		snap, err := client.Snapshot(context.Background())
		if err != nil {
			t.Fatalf("Snapshot failed: %v", err)
		}
		if len(snap.Nodes) == 1 && snap.Nodes[0].CPUPercent != nil && *snap.Nodes[0].CPUPercent == 77.5 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("realtime overlay did not apply within deadline")
}
