package beszel

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultEventInterval is the default SSE snapshot diff/broadcast cadence.
	DefaultEventInterval   = 1 * time.Second
	MinEventInterval       = 200 * time.Millisecond
	MaxEventInterval       = 60 * time.Second
	defaultHeartbeatPeriod = 15 * time.Second
	defaultFullSyncPeriod  = 300 * time.Second
	subscriberBufferSize   = 4
	maxSubscribers         = 500
	subscriberIdleGrace    = 10 * time.Second
)

var nestedDiffFields = map[string]struct{}{
	"network":             {},
	"diskIo":              {},
	"cpuBreakdown":        {},
	"swapIo":              {},
	"tcpConnections":      {},
	"pve":                 {},
	"containers":          {},
	"temperaturesCelsius": {},
	"gpus":                {},
	"battery":             {},
}

// SnapshotLoader loads the latest Beszel snapshot.
type SnapshotLoader func(ctx context.Context) (Snapshot, error)

// EventHub multiplexes a single periodic Beszel snapshot refresh loop across
// any number of public SSE subscribers, emitting compact delta patches.
type EventHub struct {
	load         SnapshotLoader
	interval     time.Duration
	heartbeat    time.Duration
	fullPeriod   time.Duration
	now          func() time.Time
	mu           sync.Mutex
	subscribers  map[*eventSubscriber]struct{}
	latest       *Snapshot
	latestMaps   map[string]map[string]any
	version      int64
	generation   uint64
	fullAt       time.Time
	heartbeatAt  time.Time
	stopLoop     context.CancelFunc
	idleTimer    *time.Timer
	initialFrame string
	closed       bool

	inflightMu   sync.Mutex
	inflightWait chan struct{}
	inflightSnap Snapshot
	inflightErr  error
}

type eventSubscriber struct {
	ch     chan string
	closed bool
}

// Subscription represents a single subscriber's stream of formatted SSE frames.
type Subscription struct {
	Events <-chan string
	Cancel func()
}

// ParseEventInterval parses an optional Go duration string (e.g. "500ms", "1s")
// for the EventHub broadcast interval, defaulting to DefaultEventInterval when empty.
func ParseEventInterval(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return DefaultEventInterval, nil
	}
	d, err := time.ParseDuration(trimmed)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q: %w", trimmed, err)
	}
	if d < MinEventInterval || d > MaxEventInterval {
		return 0, fmt.Errorf("duration %s must be between %s and %s", d, MinEventInterval, MaxEventInterval)
	}
	return d, nil
}

// NewEventHub creates an EventHub with default intervals (1s poll, 15s heartbeat, 5m full resync).
func NewEventHub(load SnapshotLoader) *EventHub {
	return NewEventHubWithInterval(load, DefaultEventInterval)
}

// NewEventHubWithInterval creates an EventHub with a custom broadcast interval and default heartbeat/full-sync periods.
func NewEventHubWithInterval(load SnapshotLoader, interval time.Duration) *EventHub {
	if interval <= 0 {
		interval = DefaultEventInterval
	}
	return NewEventHubWithOptions(load, interval, defaultHeartbeatPeriod, defaultFullSyncPeriod, nil)
}

// NewEventHubWithOptions creates an EventHub with custom timing options (useful for tests).
func NewEventHubWithOptions(load SnapshotLoader, interval, heartbeat, fullPeriod time.Duration, now func() time.Time) *EventHub {
	if interval <= 0 {
		interval = DefaultEventInterval
	}
	if now == nil {
		now = time.Now
	}
	return &EventHub{
		load:        load,
		interval:    interval,
		heartbeat:   heartbeat,
		fullPeriod:  fullPeriod,
		now:         now,
		subscribers: make(map[*eventSubscriber]struct{}),
	}
}

// Subscribe fetches an initial snapshot (if none is cached) and registers an SSE subscriber.
// Returning an error here allows the HTTP handler to respond with 502/503 before writing SSE headers.
func (h *EventHub) Subscribe(ctx context.Context) (*Subscription, error) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil, ErrUpstream
	}
	if len(h.subscribers) >= maxSubscribers {
		h.mu.Unlock()
		return nil, ErrTooManySubscribers
	}
	hasExisting := h.latest != nil
	var initial Snapshot
	if hasExisting {
		initial = *h.latest
	}
	h.mu.Unlock()

	if !hasExisting {
		snap, err := h.loadDeduped(ctx)
		if err != nil {
			return nil, err
		}
		initial = snap
	}

	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil, ErrUpstream
	}
	if len(h.subscribers) >= maxSubscribers {
		h.mu.Unlock()
		return nil, ErrTooManySubscribers
	}
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	if h.latest != nil {
		initial = *h.latest
	} else {
		snapCopy := initial
		h.latest = &snapCopy
		h.latestMaps = nodesToMaps(initial.Nodes)
		h.version = 0
		now := h.now()
		h.fullAt = now
		h.heartbeatAt = now
		h.initialFrame = ""
	}

	if h.initialFrame == "" {
		h.initialFrame = formatSnapshotFrame(h.version, initial, true)
	}
	sub := &eventSubscriber{
		ch: make(chan string, subscriberBufferSize),
	}
	sub.ch <- h.initialFrame
	h.subscribers[sub] = struct{}{}

	if h.stopLoop == nil {
		h.generation++
		gen := h.generation
		loopCtx, cancel := context.WithCancel(context.Background())
		h.stopLoop = cancel
		go h.loop(loopCtx, gen)
	}
	h.mu.Unlock()

	var once sync.Once
	cancel := func() {
		once.Do(func() {
			h.removeSubscriber(sub)
		})
	}
	return &Subscription{
		Events: sub.ch,
		Cancel: cancel,
	}, nil
}

// Close shuts down the hub and closes all active subscribers.
func (h *EventHub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	if h.idleTimer != nil {
		h.idleTimer.Stop()
		h.idleTimer = nil
	}
	h.generation++
	if h.stopLoop != nil {
		h.stopLoop()
		h.stopLoop = nil
	}
	for sub := range h.subscribers {
		h.closeSubscriberLocked(sub)
	}
	h.latest = nil
	h.latestMaps = nil
	h.initialFrame = ""
}

func (h *EventHub) removeSubscriber(sub *eventSubscriber) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closeSubscriberLocked(sub)
	if len(h.subscribers) == 0 && !h.closed && h.idleTimer == nil {
		var timer *time.Timer
		timer = time.AfterFunc(subscriberIdleGrace, func() { h.stopIfIdle(timer) })
		h.idleTimer = timer
	}
}

func (h *EventHub) stopIfIdle(timer *time.Timer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || len(h.subscribers) != 0 || h.idleTimer != timer {
		return
	}
	h.idleTimer = nil
	h.generation++
	if h.stopLoop != nil {
		h.stopLoop()
		h.stopLoop = nil
	}
	h.latest = nil
	h.latestMaps = nil
	h.initialFrame = ""
}

func (h *EventHub) closeSubscriberLocked(sub *eventSubscriber) {
	delete(h.subscribers, sub)
	if !sub.closed {
		sub.closed = true
		close(sub.ch)
	}
}

func (h *EventHub) loadDeduped(ctx context.Context) (Snapshot, error) {
	h.inflightMu.Lock()
	if h.inflightWait != nil {
		waitCh := h.inflightWait
		h.inflightMu.Unlock()
		select {
		case <-waitCh:
		case <-ctx.Done():
			return Snapshot{}, ctx.Err()
		}
		h.inflightMu.Lock()
		snap, err := h.inflightSnap, h.inflightErr
		h.inflightMu.Unlock()
		return snap, err
	}

	waitCh := make(chan struct{})
	h.inflightWait = waitCh
	h.inflightMu.Unlock()

	loadCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	snap, err := h.load(loadCtx)
	cancel()

	h.inflightMu.Lock()
	h.inflightSnap = snap
	h.inflightErr = err
	h.inflightWait = nil
	close(waitCh)
	h.inflightMu.Unlock()

	return snap, err
}

func (h *EventHub) loop(ctx context.Context, gen uint64) {
	timer := time.NewTimer(h.interval)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			h.refresh(ctx, gen)
			if ctx.Err() != nil {
				return
			}
			timer.Reset(h.interval)
		}
	}
}

func (h *EventHub) refresh(ctx context.Context, gen uint64) {
	snap, err := h.loadDeduped(ctx)

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || gen != h.generation {
		return
	}

	if err != nil {
		h.broadcastLocked("event: unavailable\ndata: {\"status\":502,\"code\":\"UPSTREAM_UNAVAILABLE\",\"message\":\"Beszel data is unavailable\"}\n\n")
		for sub := range h.subscribers {
			h.closeSubscriberLocked(sub)
		}
		h.generation++
		if h.stopLoop != nil {
			h.stopLoop()
			h.stopLoop = nil
		}
		h.latest = nil
		h.latestMaps = nil
		h.initialFrame = ""
		return
	}

	previous := *h.latest
	prevMaps := h.latestMaps
	nextMaps := nodesToMaps(snap.Nodes)
	snapCopy := snap
	h.latest = &snapCopy
	h.latestMaps = nextMaps
	h.initialFrame = ""

	now := h.now()
	if now.Sub(h.fullAt) >= h.fullPeriod {
		h.version++
		h.fullAt = now
		h.heartbeatAt = now
		h.broadcastLocked(formatSnapshotFrame(h.version, snap, false))
		return
	}

	upsert, removed, orderChanged := diffSnapshots(previous.Nodes, prevMaps, snap.Nodes, nextMaps)
	if len(upsert) > 0 || len(removed) > 0 || orderChanged {
		baseVersion := h.version
		h.version++
		h.heartbeatAt = now
		var order []string
		if orderChanged {
			order = make([]string, len(snap.Nodes))
			for i, n := range snap.Nodes {
				order[i] = n.ID
			}
		}
		h.broadcastLocked(formatPatchFrame(baseVersion, h.version, snap.GeneratedAt, upsert, removed, order))
		return
	}

	if now.Sub(h.heartbeatAt) >= h.heartbeat {
		h.heartbeatAt = now
		h.broadcastLocked(": heartbeat\n\n")
	}
}

func (h *EventHub) broadcastLocked(frame string) {
	for sub := range h.subscribers {
		if sub.closed {
			delete(h.subscribers, sub)
			continue
		}
		select {
		case sub.ch <- frame:
		default:
			// Slow or stalled client: evict instead of accumulating unbounded frames.
			h.closeSubscriberLocked(sub)
		}
	}
}

type nodePatch struct {
	ID     string         `json:"id"`
	Fields map[string]any `json:"fields"`
	Unset  []string       `json:"unset"`
	Nested [][]any        `json:"nested,omitempty"`
}

func diffSnapshots(
	prevNodes []Node,
	prevMaps map[string]map[string]any,
	nextNodes []Node,
	nextMaps map[string]map[string]any,
) ([]nodePatch, []string, bool) {
	currentIDs := make(map[string]struct{}, len(nextNodes))
	for _, n := range nextNodes {
		currentIDs[n.ID] = struct{}{}
	}

	removed := make([]string, 0)
	for _, n := range prevNodes {
		if _, ok := currentIDs[n.ID]; !ok {
			removed = append(removed, n.ID)
		}
	}

	upsert := make([]nodePatch, 0)
	for _, n := range nextNodes {
		after := nextMaps[n.ID]
		before, existed := prevMaps[n.ID]

		fields := make(map[string]any)
		var nested [][]any

		keys := make([]string, 0, len(after))
		for k := range after {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, key := range keys {
			if key == "id" {
				continue
			}
			val := after[key]
			oldVal := before[key]
			if existed && jsonEqual(val, oldVal) {
				continue
			}
			if existed {
				if _, isNested := nestedDiffFields[key]; isNested {
					beforeObj, okB := oldVal.(map[string]any)
					afterObj, okA := val.(map[string]any)
					if okB && okA {
						var ops [][]any
						nestedDiff(beforeObj, afterObj, []string{key}, &ops)
						if len(ops) > 0 && jsonByteLen(map[string]any{"nested": ops}) < jsonByteLen(map[string]any{key: val}) {
							nested = append(nested, ops...)
							continue
						}
					}
				}
			}
			fields[key] = val
		}

		unset := make([]string, 0)
		if existed {
			for k := range before {
				if k != "id" {
					if _, ok := after[k]; !ok {
						unset = append(unset, k)
					}
				}
			}
			sort.Strings(unset)
		}

		if !existed || len(fields) > 0 || len(unset) > 0 || len(nested) > 0 {
			upsert = append(upsert, nodePatch{
				ID:     n.ID,
				Fields: fields,
				Unset:  unset,
				Nested: nested,
			})
		}
	}

	prevOrder := make([]string, len(prevNodes))
	for i, n := range prevNodes {
		prevOrder[i] = n.ID
	}
	nextOrder := make([]string, len(nextNodes))
	for i, n := range nextNodes {
		nextOrder[i] = n.ID
	}
	orderChanged := !slices.Equal(prevOrder, nextOrder)

	return upsert, removed, orderChanged
}

func nestedDiff(before, after map[string]any, path []string, ops *[][]any) {
	beforeKeys := slices.Sorted(maps.Keys(before))
	for _, k := range beforeKeys {
		if _, ok := after[k]; !ok {
			p := append(slices.Clone(path), k)
			*ops = append(*ops, []any{p})
		}
	}

	afterKeys := slices.Sorted(maps.Keys(after))
	for _, k := range afterKeys {
		val := after[k]
		nextPath := append(slices.Clone(path), k)
		oldVal, existed := before[k]
		if !existed {
			*ops = append(*ops, []any{nextPath, val})
			continue
		}
		if !jsonEqual(oldVal, val) {
			oldObj, okO := oldVal.(map[string]any)
			newObj, okN := val.(map[string]any)
			if okO && okN {
				nestedDiff(oldObj, newObj, nextPath, ops)
			} else {
				*ops = append(*ops, []any{nextPath, val})
			}
		}
	}
}

func nodesToMaps(nodes []Node) map[string]map[string]any {
	out := make(map[string]map[string]any, len(nodes))
	for _, n := range nodes {
		raw, err := json.Marshal(n)
		if err != nil {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err == nil {
			out[n.ID] = m
		}
	}
	return out
}

func jsonEqual(a, b any) bool {
	// Values here are decoded JSON (maps/slices/primitives), so a structural
	// comparison avoids the two json.Marshal allocations per field.
	return reflect.DeepEqual(a, b)
}

func jsonByteLen(v any) int {
	b, err := json.Marshal(v)
	if err != nil {
		return 0
	}
	return len(b)
}

func formatSnapshotFrame(version int64, snap Snapshot, withRetry bool) string {
	payload := struct {
		Version     int64  `json:"version"`
		GeneratedAt string `json:"generatedAt"`
		Nodes       []Node `json:"nodes"`
	}{
		Version:     version,
		GeneratedAt: snap.GeneratedAt,
		Nodes:       snap.Nodes,
	}
	data, _ := json.Marshal(payload)
	if withRetry {
		return "retry: 3000\nevent: snapshot\ndata: " + string(data) + "\n\n"
	}
	return "event: snapshot\ndata: " + string(data) + "\n\n"
}

func formatPatchFrame(baseVersion, version int64, generatedAt string, upsert []nodePatch, removed, order []string) string {
	payload := struct {
		BaseVersion int64       `json:"baseVersion"`
		Version     int64       `json:"version"`
		GeneratedAt string      `json:"generatedAt"`
		Upsert      []nodePatch `json:"upsert"`
		Removed     []string    `json:"removed"`
		Order       []string    `json:"order,omitempty"`
	}{
		BaseVersion: baseVersion,
		Version:     version,
		GeneratedAt: generatedAt,
		Upsert:      upsert,
		Removed:     removed,
		Order:       order,
	}
	data, _ := json.Marshal(payload)
	return "event: patch\ndata: " + string(data) + "\n\n"
}
