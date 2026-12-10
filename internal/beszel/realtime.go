package beszel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	realtimeIdleTimeout      = 120 * time.Second
	realtimeConnectLifetime  = 60 * time.Second
	realtimeSampleTTL        = 5 * time.Second
	realtimeMaxEventBytes    = 2_000_000
	realtimeSubscribeTimeout = 10 * time.Second
)

type authFunc func(ctx context.Context, rejectedToken string) (string, error)

// Realtime maintains a single PocketBase SSE connection subscribed to rt_metrics
// for all active Beszel systems.
type Realtime struct {
	baseURL      *url.URL
	httpClient   *http.Client
	authenticate authFunc
	now          func() time.Time

	mu         sync.Mutex
	ids        []string
	samples    map[string]RealtimeSample
	cancel     context.CancelFunc
	running    bool
	idleTimer  *time.Timer
	generation uint64
}

func newRealtime(baseURL *url.URL, httpClient *http.Client, authenticate authFunc, now func() time.Time) *Realtime {
	if now == nil {
		now = time.Now
	}
	return &Realtime{
		baseURL:      baseURL,
		httpClient:   httpClient,
		authenticate: authenticate,
		now:          now,
		samples:      make(map[string]RealtimeSample),
	}
}

// Touch ensures the realtime connection is subscribed to the given system IDs
// and extends the idle timeout.
func (r *Realtime) Touch(ids []string) {
	next := dedupeSorted(ids)

	r.mu.Lock()
	if !slices.Equal(next, r.ids) {
		r.stopLocked()
		r.ids = next
	}

	if r.idleTimer != nil {
		r.idleTimer.Stop()
	}
	var timer *time.Timer
	timer = time.AfterFunc(realtimeIdleTimeout, func() { r.stopIfIdle(timer) })
	r.idleTimer = timer

	if len(r.ids) == 0 || r.running {
		r.mu.Unlock()
		return
	}

	r.generation++
	gen := r.generation
	idsCopy := append([]string(nil), r.ids...)
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.running = true
	r.mu.Unlock()

	go r.run(ctx, gen, idsCopy)
}

// Get returns the latest fresh realtime sample for a system ID, if available.
func (r *Realtime) Get(id string) (RealtimeSample, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	sample, ok := r.samples[id]
	if !ok {
		return RealtimeSample{}, false
	}
	if r.now().Sub(sample.ReceivedAt) > realtimeSampleTTL {
		return RealtimeSample{}, false
	}
	return sample, true
}

// Stop terminates any active realtime connection and clears cached samples.
func (r *Realtime) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopLocked()
}

func (r *Realtime) stopIfIdle(timer *time.Timer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.idleTimer == timer {
		r.stopLocked()
	}
}

func (r *Realtime) stopLocked() {
	r.generation++
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
	r.running = false
	if r.idleTimer != nil {
		r.idleTimer.Stop()
		r.idleTimer = nil
	}
	clear(r.samples)
}

func (r *Realtime) run(ctx context.Context, gen uint64, ids []string) {
	defer func() {
		r.mu.Lock()
		if r.generation == gen {
			r.running = false
			r.cancel = nil
		}
		r.mu.Unlock()
	}()

	backoff := time.Second
	for {
		if ctx.Err() != nil || !r.isCurrent(gen) {
			return
		}
		startedAt := r.now()
		err := r.connect(ctx, gen, ids)
		if err == nil {
			backoff = time.Second
		}
		if ctx.Err() != nil || !r.isCurrent(gen) {
			return
		}
		if r.now().Sub(startedAt) >= 5*time.Second {
			backoff = time.Second
		}
		r.clearSamples(gen)

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		backoff *= 2
		if backoff > 30*time.Second {
			backoff = 30 * time.Second
		}
	}
}

func (r *Realtime) isCurrent(gen uint64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.generation == gen
}

func (r *Realtime) clearSamples(gen uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.generation == gen {
		clear(r.samples)
	}
}

func (r *Realtime) setSample(gen uint64, id string, info, stats map[string]any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.generation != gen {
		return
	}
	r.samples[id] = RealtimeSample{
		ReceivedAt: r.now(),
		Info:       info,
		Stats:      stats,
	}
}

func (r *Realtime) connect(parentCtx context.Context, gen uint64, ids []string) error {
	topics := make(map[string]string, len(ids))
	topicList := make([]string, 0, len(ids))
	for _, id := range ids {
		opts, _ := json.Marshal(map[string]any{
			"query": map[string]string{"system": id},
		})
		topic := "rt_metrics?options=" + url.QueryEscape(string(opts))
		topics[topic] = id
		topicList = append(topicList, topic)
	}

	// Reconnect periodically to renew server-side auth, including on quiet systems.
	ctx, cancel := context.WithTimeout(parentCtx, realtimeConnectLifetime)
	defer cancel()

	endpoint := r.baseURL.ResolveReference(&url.URL{Path: "api/realtime"})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		return errors.New("invalid beszel event stream")
	}

	reader := bufio.NewReaderSize(resp.Body, 16*1024)
	var (
		eventName  string
		eventID    string
		dataLines  []string
		eventBytes int
		subscribed bool
	)

	dispatch := func() error {
		if len(dataLines) == 0 {
			return nil
		}
		raw := strings.Join(dataLines, "\n")
		var payload map[string]any
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			return nil
		}

		if eventName == "PB_CONNECT" && !subscribed {
			clientID, _ := payload["clientId"].(string)
			if clientID == "" {
				clientID = eventID
			}
			if clientID == "" {
				return errors.New("missing realtime client ID")
			}
			if err := r.subscribe(ctx, endpoint.String(), clientID, topicList); err != nil {
				return err
			}
			subscribed = true
			return nil
		}

		if subscribed && r.isCurrent(gen) {
			if sysID, ok := topics[eventName]; ok {
				info := asObject(payload["info"])
				stats := asObject(payload["stats"])
				if len(info) == 0 || len(stats) == 0 {
					return nil
				}
				r.setSample(gen, sysID, info, stats)
			}
		}
		return nil
	}

	for {
		line, err := readRealtimeLine(reader, realtimeMaxEventBytes-eventBytes)
		if len(line) > 0 {
			eventBytes += len(line)
			line = strings.TrimRight(line, "\r\n")
			if line == "" {
				if dErr := dispatch(); dErr != nil {
					return dErr
				}
				eventName = ""
				eventID = ""
				dataLines = dataLines[:0]
				eventBytes = 0
			} else if strings.HasPrefix(line, "event:") {
				eventName = strings.TrimPrefix(line[6:], " ")
			} else if strings.HasPrefix(line, "id:") {
				eventID = strings.TrimPrefix(line[3:], " ")
			} else if strings.HasPrefix(line, "data:") {
				dataLines = append(dataLines, strings.TrimPrefix(line[5:], " "))
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				if len(dataLines) > 0 {
					_ = dispatch()
				}
				return nil
			}
			return err
		}
	}
}

var errRealtimeEventTooLarge = errors.New("beszel event too large")

// ReadSlice bounds each allocation, unlike ReadString which can accumulate an
// arbitrarily long line before the event-size check runs.
func readRealtimeLine(reader *bufio.Reader, remaining int) (string, error) {
	var line []byte
	for {
		part, err := reader.ReadSlice('\n')
		if len(part) > remaining-len(line) {
			return "", errRealtimeEventTooLarge
		}
		line = append(line, part...)
		if !errors.Is(err, bufio.ErrBufferFull) {
			return string(line), err
		}
	}
}

func (r *Realtime) subscribe(ctx context.Context, endpoint, clientID string, topics []string) error {
	bodyBytes, err := json.Marshal(map[string]any{
		"clientId":      clientID,
		"subscriptions": topics,
	})
	if err != nil {
		return err
	}

	doSub := func(token string) (*http.Response, context.CancelFunc, error) {
		subCtx, cancel := context.WithTimeout(ctx, realtimeSubscribeTimeout)
		req, err := http.NewRequestWithContext(subCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
		if err != nil {
			cancel()
			return nil, nil, err
		}
		req.Header.Set("Authorization", token)
		req.Header.Set("Content-Type", "application/json")
		resp, err := r.httpClient.Do(req)
		if err != nil {
			cancel()
			return nil, nil, err
		}
		return resp, cancel, nil
	}

	token, err := r.authenticate(ctx, "")
	if err != nil {
		return err
	}
	resp, cancel, err := doSub(token)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		cancel()
		token, err = r.authenticate(ctx, token)
		if err != nil {
			return err
		}
		resp, cancel, err = doSub(token)
		if err != nil {
			return err
		}
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
	cancel()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New("beszel subscription rejected")
	}
	return nil
}

func dedupeSorted(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}
