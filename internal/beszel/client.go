package beszel

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	requestTimeout       = 10 * time.Second
	maxResponseBodyBytes = 8 << 20 // 8 MiB
	maxPages             = 100
	perPage              = 200
	snapshotFreshTTL     = 15 * time.Second
	snapshotStaleTTL     = 60 * time.Second
	failureCooldown      = 5 * time.Second
	authRefreshMargin    = 60 * time.Second
	statsCacheTTL        = 15 * time.Second
	maxStatsLimit        = 500
	defaultStatsLimit    = 60
	maxCacheEntries      = 256
	maxMonitorStatsFetch = 4000
	statsFetchTimeout    = 30 * time.Second
	maxStatsFetches      = 16
	statsSlotWait        = 8 * time.Second
)

// acquireStatsSlot queues briefly for an upstream fetch slot instead of failing
// immediately, so bursts (e.g. a page loading many series) are smoothed out.
func (c *Client) acquireStatsSlot(ctx context.Context) bool {
	select {
	case c.statsSlots <- struct{}{}:
		return true
	default:
	}
	timer := time.NewTimer(statsSlotWait)
	defer timer.Stop()
	select {
	case c.statsSlots <- struct{}{}:
		return true
	case <-timer.C:
		return false
	case <-ctx.Done():
		return false
	}
}

var allowedStatsTypes = map[string]struct{}{
	"1m":   {},
	"10m":  {},
	"20m":  {},
	"120m": {},
	"480m": {},
}

// Client communicates with an upstream Beszel hub via PocketBase REST & SSE APIs.
type Client struct {
	cfg        Config
	baseURL    *url.URL
	cfgErr     error
	httpClient *http.Client
	now        func() time.Time

	authMu      sync.Mutex
	token       string
	tokenExp    time.Time
	authRetryAt time.Time
	authWait    chan struct{}
	authResult  string
	authErr     error

	cacheMu        sync.Mutex
	cachedSnapshot *Snapshot
	cachedAt       time.Time
	failUntil      time.Time
	refreshing     bool
	refreshWait    chan struct{}
	refreshErr     error

	statsMu              sync.Mutex
	statsCache           map[string]cacheEntry[SystemStatsResponse]
	statsInflight        map[string]*inflightCall[SystemStatsResponse]
	monitorStatsMu       sync.Mutex
	monitorStatsCache    map[string]cacheEntry[MonitorStatsResponse]
	monitorStatsInflight map[string]*inflightCall[MonitorStatsResponse]
	statsSlots           chan struct{}

	realtime *Realtime
}

type cacheEntry[V any] struct {
	value     V
	expiresAt time.Time
}

type inflightCall[V any] struct {
	done  chan struct{}
	value V
	err   error
}

// NewClient creates a new Beszel client with the given configuration.
func NewClient(cfg Config) *Client {
	return newClientWithOptions(cfg, nil, nil)
}

func newClientWithOptions(cfg Config, transport http.RoundTripper, now func() time.Time) *Client {
	if now == nil {
		now = time.Now
	}
	baseURL, cfgErr := validateConfig(cfg)
	httpClient := &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	c := &Client{
		cfg:                  cfg,
		baseURL:              baseURL,
		cfgErr:               cfgErr,
		httpClient:           httpClient,
		now:                  now,
		statsCache:           make(map[string]cacheEntry[SystemStatsResponse]),
		statsInflight:        make(map[string]*inflightCall[SystemStatsResponse]),
		monitorStatsCache:    make(map[string]cacheEntry[MonitorStatsResponse]),
		monitorStatsInflight: make(map[string]*inflightCall[MonitorStatsResponse]),
		statsSlots:           make(chan struct{}, maxStatsFetches),
	}
	if cfgErr == nil && !cfg.DisableRealtime {
		c.realtime = newRealtime(baseURL, httpClient, c.authenticate, now)
	}
	return c
}

// Close stops background realtime connections and releases idle HTTP connections.
func (c *Client) Close() {
	if c.realtime != nil {
		c.realtime.Stop()
	}
	c.httpClient.CloseIdleConnections()
}

func validateConfig(cfg Config) (*url.URL, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" || strings.TrimSpace(cfg.Email) == "" || cfg.Password == "" {
		return nil, ErrConfig
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, ErrConfig
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, ErrConfig
	}
	host := strings.ToLower(u.Hostname())
	loopback := host == "127.0.0.1" || host == "::1" || host == "localhost"
	switch strings.ToLower(u.Scheme) {
	case "https":
	case "http":
		if !loopback {
			return nil, ErrConfig
		}
	default:
		return nil, ErrConfig
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/"
	return u, nil
}

// Snapshot returns the latest Beszel snapshot, using stale-while-revalidate caching
// and overlaying fresh realtime SSE metrics when enabled.
func (c *Client) Snapshot(ctx context.Context) (Snapshot, error) {
	if c.cfgErr != nil {
		return Snapshot{}, ErrConfig
	}

	baseSnap, err := c.getOrRefreshSnapshot(ctx)
	if err != nil {
		log.Printf("beszel snapshot error: %v", err)
		return Snapshot{}, ErrUpstream
	}

	result := cloneSnapshot(baseSnap)
	if c.realtime != nil {
		upIDs := make([]string, 0, len(result.Nodes))
		for _, n := range result.Nodes {
			if n.Status == "up" {
				upIDs = append(upIDs, n.ID)
			}
		}
		c.realtime.Touch(upIDs)

		for i := range result.Nodes {
			n := &result.Nodes[i]
			if n.Status != "up" {
				continue
			}
			live, ok := c.realtime.Get(n.ID)
			if !ok {
				continue
			}
			updated := live.ReceivedAt.UTC().Format("2006-01-02T15:04:05.000Z")
			n.UpdatedAt = &updated
			n.CPUPercent = firstNonNil(parsePercent(live.Info["cpu"]), parsePercent(live.Stats["cpu"]))
			n.MemoryPercent = firstNonNil(parsePercent(live.Info["mp"]), parsePercent(live.Stats["mp"]))
			n.DiskPercent = firstNonNil(parsePercent(live.Info["dp"]), parsePercent(live.Stats["dp"]))
			n.LastSeenAt = firstNonNil(parseUnixTimestamp(live.Info["ls"]), n.LastSeenAt)
			n.Pve = firstNonNil(parsePveStatus(live.Info), n.Pve)
			n.Containers = firstNonNil(parseContainerStatus(live.Info), n.Containers)
			n.UptimeSeconds = parseNonNegInt(live.Info["u"])
			n.LoadAverage = parseLoadAverage(live.Info["la"])
			n.SwapPercent = firstNonNil(parsePercent(live.Info["sp"]), n.SwapPercent)
			n.InodesPercent = firstNonNil(parsePercent(live.Info["ip"]), n.InodesPercent)
			n.Network = normalizeNetwork(live.Stats, &updated)

			caps := normalizeCapacities(live.Stats)
			n.MemoryUsedBytes = firstNonNil(caps.MemoryUsedBytes, n.MemoryUsedBytes)
			n.MemoryTotalBytes = firstNonNil(caps.MemoryTotalBytes, n.MemoryTotalBytes)
			n.MemoryBuffCacheBytes = firstNonNil(caps.MemoryBuffCacheBytes, n.MemoryBuffCacheBytes)
			n.DiskUsedBytes = firstNonNil(caps.DiskUsedBytes, n.DiskUsedBytes)
			n.DiskTotalBytes = firstNonNil(caps.DiskTotalBytes, n.DiskTotalBytes)
			n.InodesUsed = firstNonNil(caps.InodesUsed, n.InodesUsed)
			n.InodesTotal = firstNonNil(caps.InodesTotal, n.InodesTotal)

			metrics := normalizeSystemMetrics(live.Stats, live.Info)
			n.SwapUsedBytes = metrics.SwapUsedBytes
			n.SwapTotalBytes = metrics.SwapTotalBytes
			n.SwapIO = metrics.SwapIO
			n.CPUCorePercents = metrics.CPUCorePercents
			n.CPUBreakdown = metrics.CPUBreakdown
			n.DiskIO = metrics.DiskIO
			n.TcpConnections = metrics.TcpConnections
			n.Filesystems = metrics.Filesystems
			n.TemperaturesCelsius = metrics.TemperaturesCelsius
			n.GPUs = metrics.GPUs
			n.Battery = metrics.Battery
		}
		result.GeneratedAt = c.now().UTC().Format("2006-01-02T15:04:05.000Z")
	}

	return result, nil
}

// SystemStats returns historical system_stats records for a single system in chronological order.
func (c *Client) SystemStats(ctx context.Context, systemID, statsType string, limit int) (SystemStatsResponse, error) {
	if c.cfgErr != nil {
		return SystemStatsResponse{}, ErrConfig
	}
	id, ok := parseIdentifier(systemID)
	if !ok {
		return SystemStatsResponse{}, fmt.Errorf("%w: invalid system id", ErrInvalidParam)
	}
	if statsType == "" {
		statsType = "1m"
	}
	if _, ok := allowedStatsTypes[statsType]; !ok {
		return SystemStatsResponse{}, fmt.Errorf("%w: invalid stats type", ErrInvalidParam)
	}
	if limit <= 0 {
		limit = defaultStatsLimit
	}
	if limit > maxStatsLimit {
		limit = maxStatsLimit
	}

	cacheKey := id + "|" + statsType + "|" + strconv.Itoa(limit)
	c.statsMu.Lock()
	if entry, ok := c.statsCache[cacheKey]; ok && c.now().Before(entry.expiresAt) {
		value := entry.value
		c.statsMu.Unlock()
		return value, nil
	}
	c.statsMu.Unlock()

	call, leader := c.beginStatsCall(cacheKey)
	if !leader {
		return awaitStatsCall(ctx, call)
	}
	if !c.acquireStatsSlot(ctx) {
		c.finishStatsCall(cacheKey, call, SystemStatsResponse{}, ErrTooManyStatsRequests)
		return SystemStatsResponse{}, ErrTooManyStatsRequests
	}
	defer func() { <-c.statsSlots }()

	// The shared upstream request must outlive the caller that happened to start
	// it: a canceled leader would otherwise fail every concurrent waiter.
	fetchCtx, cancelFetch := context.WithTimeout(context.Background(), statsFetchTimeout)
	defer cancelFetch()

	params := url.Values{
		"page":    {"1"},
		"perPage": {strconv.Itoa(limit)},
		"sort":    {"-created,-id"},
		"filter":  {fmt.Sprintf(`system="%s" && type="%s"`, id, statsType)},
		"fields":  {"created,stats"},
	}
	page, err := c.getPage(fetchCtx, "system_stats", params)
	if err != nil {
		log.Printf("beszel system_stats(%s) error: %v", id, err)
		c.finishStatsCall(cacheKey, call, SystemStatsResponse{}, ErrUpstream)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return SystemStatsResponse{}, ctxErr
		}
		return SystemStatsResponse{}, ErrUpstream
	}

	points := make([]StatsPoint, 0, len(page.Items))
	for i := len(page.Items) - 1; i >= 0; i-- {
		item := page.Items[i]
		created := parseTimestamp(item["created"])
		if created == nil {
			continue
		}
		stats := asObject(item["stats"])
		caps := normalizeCapacities(stats)
		metrics := normalizeSystemMetrics(stats, nil)
		points = append(points, StatsPoint{
			CreatedAt:            *created,
			CPUPercent:           parsePercent(stats["cpu"]),
			CPUCorePercents:      metrics.CPUCorePercents,
			MemoryPercent:        parsePercent(stats["mp"]),
			MemoryUsedBytes:      caps.MemoryUsedBytes,
			MemoryTotalBytes:     caps.MemoryTotalBytes,
			MemoryBuffCacheBytes: caps.MemoryBuffCacheBytes,
			DiskPercent:          parsePercent(stats["dp"]),
			DiskUsedBytes:        caps.DiskUsedBytes,
			DiskTotalBytes:       caps.DiskTotalBytes,
			InodesUsed:           caps.InodesUsed,
			InodesTotal:          caps.InodesTotal,
			SwapUsedBytes:        metrics.SwapUsedBytes,
			SwapTotalBytes:       metrics.SwapTotalBytes,
			SwapIO:               metrics.SwapIO,
			LoadAverage:          parseLoadAverage(stats["la"]),
			Network:              normalizeNetwork(stats, created),
			DiskIO:               metrics.DiskIO,
			TcpConnections:       metrics.TcpConnections,
			TemperaturesCelsius:  metrics.TemperaturesCelsius,
			GPUs:                 metrics.GPUs,
			Battery:              metrics.Battery,
		})
	}

	resp := SystemStatsResponse{
		SystemID:    id,
		Type:        statsType,
		GeneratedAt: c.now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Points:      points,
	}

	c.statsMu.Lock()
	pruneCache(c.statsCache, c.now(), maxCacheEntries)
	c.statsCache[cacheKey] = cacheEntry[SystemStatsResponse]{
		value:     resp,
		expiresAt: c.now().Add(statsCacheTTL),
	}
	c.statsMu.Unlock()

	c.finishStatsCall(cacheKey, call, resp, nil)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return SystemStatsResponse{}, ctxErr
	}
	return resp, nil
}

// MonitorStats returns historical network_monitor_stats records for a system in chronological order.
func (c *Client) MonitorStats(ctx context.Context, systemID, statsType string, limit int) (MonitorStatsResponse, error) {
	if c.cfgErr != nil {
		return MonitorStatsResponse{}, ErrConfig
	}
	id, ok := parseIdentifier(systemID)
	if !ok {
		return MonitorStatsResponse{}, fmt.Errorf("%w: invalid system id", ErrInvalidParam)
	}
	if statsType == "" {
		statsType = "1m"
	}
	if _, ok := allowedStatsTypes[statsType]; !ok {
		return MonitorStatsResponse{}, fmt.Errorf("%w: invalid stats type", ErrInvalidParam)
	}
	if limit <= 0 {
		limit = 240
	}
	if limit > 1000 {
		limit = 1000
	}

	cacheKey := id + "|" + statsType + "|" + strconv.Itoa(limit)
	c.monitorStatsMu.Lock()
	if entry, ok := c.monitorStatsCache[cacheKey]; ok && c.now().Before(entry.expiresAt) {
		value := entry.value
		c.monitorStatsMu.Unlock()
		return value, nil
	}
	c.monitorStatsMu.Unlock()

	call, leader := c.beginMonitorStatsCall(cacheKey)
	if !leader {
		return awaitStatsCall(ctx, call)
	}
	if !c.acquireStatsSlot(ctx) {
		c.finishMonitorStatsCall(cacheKey, call, MonitorStatsResponse{}, ErrTooManyStatsRequests)
		return MonitorStatsResponse{}, ErrTooManyStatsRequests
	}
	defer func() { <-c.statsSlots }()

	fetchCtx, cancelFetch := context.WithTimeout(context.Background(), statsFetchTimeout)
	defer cancelFetch()

	// A single mixed query returns the newest records across every monitor of the
	// system, so fetch enough rows per monitor to keep each series' window intact.
	// PocketBase caps perPage (commonly 500), so paginate instead of asking for a
	// huge single page.
	fetchLimit := limit
	if n := c.monitorCount(id); n > 1 {
		fetchLimit = limit * n
		if fetchLimit > maxMonitorStatsFetch {
			fetchLimit = maxMonitorStatsFetch
		}
	}
	pageSize := perPage
	if fetchLimit < pageSize {
		pageSize = fetchLimit
	}

	items := make([]map[string]any, 0, pageSize)
	for pageNum := 1; pageNum <= maxPages; pageNum++ {
		params := url.Values{
			"page":    {strconv.Itoa(pageNum)},
			"perPage": {strconv.Itoa(pageSize)},
			"sort":    {"-created,-id"},
			"filter":  {fmt.Sprintf(`system="%s" && type="%s"`, id, statsType)},
			"fields":  {"created,monitor,res_min,res_max,res_sum,total_count,success_count"},
		}
		page, err := c.getPage(fetchCtx, "network_monitor_stats", params)
		if err != nil {
			log.Printf("beszel network_monitor_stats(%s) error: %v", id, err)
			c.finishMonitorStatsCall(cacheKey, call, MonitorStatsResponse{}, ErrUpstream)
			if ctxErr := ctx.Err(); ctxErr != nil {
				return MonitorStatsResponse{}, ctxErr
			}
			return MonitorStatsResponse{}, ErrUpstream
		}
		items = append(items, page.Items...)
		if len(items) >= fetchLimit || pageNum >= page.TotalPages {
			break
		}
	}
	if len(items) > fetchLimit {
		items = items[:fetchLimit]
	}

	points := make([]MonitorStatsPoint, 0, len(items))
	for i := len(items) - 1; i >= 0; i-- {
		item := items[i]
		created := parseTimestamp(item["created"])
		if created == nil {
			if num := parseNumber(item["created"]); num != nil && *num > 0 {
				sec := int64(*num)
				if sec > 1_000_000_000_000 {
					sec /= 1000
				}
				formatted := time.Unix(sec, 0).UTC().Format("2006-01-02T15:04:05.000Z")
				created = &formatted
			}
		}

		var monID string
		if s := parseText(item["monitor"]); s != nil {
			monID = *s
		} else if arr := asSlice(item["monitor"]); len(arr) > 0 {
			if s := parseText(arr[0]); s != nil {
				monID = *s
			}
		}
		if created == nil || monID == "" {
			continue
		}

		totalCount := parseNonNegInt(item["total_count"])
		successCount := parseNonNegInt(item["success_count"])
		resSum := parseNumber(item["res_sum"])

		var avgMs *float64
		if resSum != nil && successCount != nil && *successCount > 0 {
			avg := (*resSum / float64(*successCount)) / 1000.0
			if avg > 0 {
				avgMs = &avg
			}
		}

		var lossPct *float64
		if totalCount != nil && *totalCount > 0 && successCount != nil {
			lost := max(int64(0), *totalCount-*successCount)
			pct := (float64(lost) / float64(*totalCount)) * 100.0
			lossPct = &pct
		}

		points = append(points, MonitorStatsPoint{
			CreatedAt:   *created,
			MonitorID:   monID,
			AvgMs:       avgMs,
			MinMs:       parseMilliseconds(item["res_min"]),
			MaxMs:       parseMilliseconds(item["res_max"]),
			LossPercent: lossPct,
		})
	}

	if len(points) == 0 && len(items) > 0 {
		log.Printf("beszel network_monitor_stats(%s, type=%s): rawItems=%d parsedPoints=0 created=%T(%v) monitor=%T(%v)",
			id, statsType, len(items), items[0]["created"], items[0]["created"], items[0]["monitor"], items[0]["monitor"])
	}

	resp := MonitorStatsResponse{
		SystemID:    id,
		Type:        statsType,
		GeneratedAt: c.now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Points:      points,
	}

	c.monitorStatsMu.Lock()
	pruneCache(c.monitorStatsCache, c.now(), maxCacheEntries)
	c.monitorStatsCache[cacheKey] = cacheEntry[MonitorStatsResponse]{
		value:     resp,
		expiresAt: c.now().Add(statsCacheTTL),
	}
	c.monitorStatsMu.Unlock()

	c.finishMonitorStatsCall(cacheKey, call, resp, nil)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return MonitorStatsResponse{}, ctxErr
	}
	return resp, nil
}

// beginStatsCall registers an in-flight SystemStats query, letting concurrent
// callers for the same key share a single upstream request.
func (c *Client) beginStatsCall(key string) (*inflightCall[SystemStatsResponse], bool) {
	c.statsMu.Lock()
	defer c.statsMu.Unlock()
	if call, ok := c.statsInflight[key]; ok {
		return call, false
	}
	call := &inflightCall[SystemStatsResponse]{done: make(chan struct{})}
	c.statsInflight[key] = call
	return call, true
}

func (c *Client) finishStatsCall(key string, call *inflightCall[SystemStatsResponse], value SystemStatsResponse, err error) {
	call.value, call.err = value, err
	c.statsMu.Lock()
	delete(c.statsInflight, key)
	c.statsMu.Unlock()
	close(call.done)
}

func (c *Client) beginMonitorStatsCall(key string) (*inflightCall[MonitorStatsResponse], bool) {
	c.monitorStatsMu.Lock()
	defer c.monitorStatsMu.Unlock()
	if call, ok := c.monitorStatsInflight[key]; ok {
		return call, false
	}
	call := &inflightCall[MonitorStatsResponse]{done: make(chan struct{})}
	c.monitorStatsInflight[key] = call
	return call, true
}

func (c *Client) finishMonitorStatsCall(key string, call *inflightCall[MonitorStatsResponse], value MonitorStatsResponse, err error) {
	call.value, call.err = value, err
	c.monitorStatsMu.Lock()
	delete(c.monitorStatsInflight, key)
	c.monitorStatsMu.Unlock()
	close(call.done)
}

func awaitStatsCall[V any](ctx context.Context, call *inflightCall[V]) (V, error) {
	select {
	case <-call.done:
		return call.value, call.err
	case <-ctx.Done():
		var zero V
		return zero, ctx.Err()
	}
}

// pruneCache drops expired entries first, then evicts the entries closest to
// expiring until the map fits the limit (instead of clearing everything).
func pruneCache[V any](cache map[string]cacheEntry[V], now time.Time, limit int) {
	for key, entry := range cache {
		if !now.Before(entry.expiresAt) {
			delete(cache, key)
		}
	}
	for len(cache) > limit {
		var (
			oldestKey string
			oldestAt  time.Time
			found     bool
		)
		for key, entry := range cache {
			if !found || entry.expiresAt.Before(oldestAt) {
				oldestKey, oldestAt, found = key, entry.expiresAt, true
			}
		}
		if !found {
			return
		}
		delete(cache, oldestKey)
	}
}

// monitorCount reports how many network monitors a system has according to the
// cached snapshot (0 when the snapshot or node is not available yet).
func (c *Client) monitorCount(systemID string) int {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	if c.cachedSnapshot == nil {
		return 0
	}
	for _, node := range c.cachedSnapshot.Nodes {
		if node.ID == systemID {
			return len(node.Monitors)
		}
	}
	return 0
}

func (c *Client) getOrRefreshSnapshot(ctx context.Context) (Snapshot, error) {
	c.cacheMu.Lock()
	now := c.now()
	if c.cachedSnapshot != nil {
		age := now.Sub(c.cachedAt)
		if age < snapshotFreshTTL {
			snap := *c.cachedSnapshot
			c.cacheMu.Unlock()
			return snap, nil
		}
		if age < snapshotFreshTTL+snapshotStaleTTL {
			snap := *c.cachedSnapshot
			if !c.refreshing && now.After(c.failUntil) {
				c.startBackgroundRefreshLocked()
			}
			c.cacheMu.Unlock()
			return snap, nil
		}
	}

	if now.Before(c.failUntil) {
		c.cacheMu.Unlock()
		return Snapshot{}, ErrUpstream
	}

	if !c.refreshing {
		c.startBackgroundRefreshLocked()
	}
	waitCh := c.refreshWait
	c.cacheMu.Unlock()

	select {
	case <-waitCh:
	case <-ctx.Done():
		return Snapshot{}, ctx.Err()
	}

	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	if c.refreshErr != nil {
		return Snapshot{}, c.refreshErr
	}
	if c.cachedSnapshot == nil {
		return Snapshot{}, ErrUpstream
	}
	return *c.cachedSnapshot, nil
}

func (c *Client) startBackgroundRefreshLocked() {
	c.refreshing = true
	waitCh := make(chan struct{})
	c.refreshWait = waitCh
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		snap, err := c.fetchSnapshot(bgCtx)

		c.cacheMu.Lock()
		if err != nil {
			c.refreshErr = err
			c.failUntil = c.now().Add(failureCooldown)
		} else {
			c.cachedSnapshot = &snap
			c.cachedAt = c.now()
			c.refreshErr = nil
			c.failUntil = time.Time{}
		}
		c.refreshing = false
		close(waitCh)
		c.cacheMu.Unlock()
	}()
}

func (c *Client) authenticate(ctx context.Context, rejectedToken string) (string, error) {
	c.authMu.Lock()
	if c.authWait != nil {
		waitCh := c.authWait
		c.authMu.Unlock()
		select {
		case <-waitCh:
		case <-ctx.Done():
			return "", ctx.Err()
		}
		c.authMu.Lock()
		tok, err := c.authResult, c.authErr
		c.authMu.Unlock()
		return tok, err
	}

	now := c.now()
	if c.token != "" && c.token != rejectedToken && c.tokenExp.After(now.Add(authRefreshMargin)) {
		tok := c.token
		c.authMu.Unlock()
		return tok, nil
	}
	if now.Before(c.authRetryAt) {
		c.authMu.Unlock()
		return "", errors.New("beszel authentication temporarily unavailable")
	}

	canRefresh := c.token != "" && c.token != rejectedToken && c.tokenExp.After(now)
	prevToken := c.token
	waitCh := make(chan struct{})
	c.authWait = waitCh
	c.authMu.Unlock()

	tok, exp, err := c.performAuth(ctx, canRefresh, prevToken)

	c.authMu.Lock()
	if err != nil {
		c.token = ""
		c.tokenExp = time.Time{}
		c.authRetryAt = c.now().Add(failureCooldown)
		c.authResult = ""
		c.authErr = err
	} else {
		c.token = tok
		c.tokenExp = exp
		c.authRetryAt = time.Time{}
		c.authResult = tok
		c.authErr = nil
	}
	c.authWait = nil
	close(waitCh)
	c.authMu.Unlock()

	return tok, err
}

func (c *Client) performAuth(ctx context.Context, tryRefresh bool, prevToken string) (string, time.Time, error) {
	authRequest := func(refresh bool) (*http.Response, context.CancelFunc, error) {
		reqCtx, cancel := context.WithTimeout(ctx, requestTimeout)

		path := "api/collections/users/auth-with-password"
		var body io.Reader
		if refresh {
			path = "api/collections/users/auth-refresh"
		} else {
			payload, _ := json.Marshal(map[string]string{
				"identity": c.cfg.Email,
				"password": c.cfg.Password,
			})
			body = bytes.NewReader(payload)
		}

		endpoint := c.baseURL.ResolveReference(&url.URL{Path: path})
		req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint.String(), body)
		if err != nil {
			cancel()
			return nil, nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		if refresh {
			req.Header.Set("Authorization", prevToken)
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			cancel()
			return nil, nil, err
		}
		return resp, cancel, nil
	}

	resp, cancel, err := authRequest(tryRefresh)
	if err != nil {
		return "", time.Time{}, err
	}
	if tryRefresh && (resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized) {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		cancel()
		resp, cancel, err = authRequest(false)
		if err != nil {
			return "", time.Time{}, err
		}
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		cancel()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", time.Time{}, fmt.Errorf("beszel auth failed: status %d", resp.StatusCode)
	}

	var data map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBodyBytes)).Decode(&data); err != nil {
		return "", time.Time{}, errors.New("invalid beszel auth response")
	}
	tokenPtr := parseText(data["token"])
	if tokenPtr == nil || strings.ContainsAny(*tokenPtr, "\r\n") {
		return "", time.Time{}, errors.New("invalid beszel auth response")
	}
	exp, err := parseJWTExpiry(*tokenPtr)
	if err != nil || !exp.After(c.now()) {
		return "", time.Time{}, errors.New("invalid beszel token expiry")
	}
	return *tokenPtr, exp, nil
}

func parseJWTExpiry(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return time.Time{}, errors.New("malformed jwt")
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, err
	}
	var claims map[string]any
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return time.Time{}, err
	}
	expNum := parseNumber(claims["exp"])
	if expNum == nil {
		return time.Time{}, errors.New("missing exp claim")
	}
	return time.Unix(int64(*expNum), 0), nil
}

type collectionPage struct {
	Items      []map[string]any
	TotalPages int
}

func (c *Client) getPage(ctx context.Context, collection string, params url.Values) (collectionPage, error) {
	endpoint := c.baseURL.ResolveReference(&url.URL{
		Path:     "api/collections/" + collection + "/records",
		RawQuery: params.Encode(),
	})

	doReq := func(token string) (*http.Response, context.CancelFunc, error) {
		reqCtx, cancel := context.WithTimeout(ctx, requestTimeout)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint.String(), nil)
		if err != nil {
			cancel()
			return nil, nil, err
		}
		req.Header.Set("Authorization", token)
		req.Header.Set("Accept", "application/json")
		resp, err := c.httpClient.Do(req)
		if err != nil {
			cancel()
			return nil, nil, err
		}
		return resp, cancel, nil
	}

	token, err := c.authenticate(ctx, "")
	if err != nil {
		return collectionPage{}, err
	}
	resp, cancel, err := doReq(token)
	if err != nil {
		return collectionPage{}, err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		cancel()
		token, err = c.authenticate(ctx, token)
		if err != nil {
			return collectionPage{}, err
		}
		resp, cancel, err = doReq(token)
		if err != nil {
			return collectionPage{}, err
		}
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		cancel()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return collectionPage{}, fmt.Errorf("beszel collection %s failed: status %d", collection, resp.StatusCode)
	}

	var raw struct {
		Items      []any `json:"items"`
		TotalPages *int  `json:"totalPages"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBodyBytes)).Decode(&raw); err != nil {
		return collectionPage{}, fmt.Errorf("invalid beszel %s response (status %d, ct %q): %w", collection, resp.StatusCode, resp.Header.Get("Content-Type"), err)
	}
	if raw.Items == nil || raw.TotalPages == nil || *raw.TotalPages < 0 {
		return collectionPage{}, fmt.Errorf("invalid beszel %s response (status %d, itemsNil=%v, totalPages=%v)", collection, resp.StatusCode, raw.Items == nil, raw.TotalPages)
	}

	items := make([]map[string]any, len(raw.Items))
	for i, entry := range raw.Items {
		items[i] = asObject(entry)
	}
	return collectionPage{Items: items, TotalPages: *raw.TotalPages}, nil
}

func (c *Client) listCollection(ctx context.Context, collection, fields string) ([]map[string]any, error) {
	var records []map[string]any
	for page := 1; page <= maxPages; page++ {
		params := url.Values{
			"page":    {strconv.Itoa(page)},
			"perPage": {strconv.Itoa(perPage)},
			"fields":  {fields},
			"sort":    {"id"},
		}
		res, err := c.getPage(ctx, collection, params)
		if err != nil {
			return nil, err
		}
		if res.TotalPages > maxPages {
			return nil, errors.New("beszel collection too large")
		}
		records = append(records, res.Items...)
		if page >= res.TotalPages {
			return records, nil
		}
	}
	return nil, errors.New("beszel pagination limit exceeded")
}

func (c *Client) fetchSnapshot(ctx context.Context) (Snapshot, error) {
	var (
		rawSystems []map[string]any
		monitors   []map[string]any
		details    []map[string]any
		errSys     error
		errMon     error
		errDet     error
		wg         sync.WaitGroup
	)

	wg.Add(3)
	go func() {
		defer wg.Done()
		rawSystems, errSys = c.listCollection(ctx, "systems", "id,name,tags,status,info,updated")
	}()
	go func() {
		defer wg.Done()
		monitors, errMon = c.listCollection(ctx, "network_monitors", "id,system,name,target,protocol,port,ipVersion,statusCodes,interval,enabled,res,resAvg1h,resMin1h,resMax1h,loss1h,updated")
	}()
	go func() {
		defer wg.Done()
		details, errDet = c.listCollection(ctx, "system_details", "id,system,kernel,cpu,cores,threads,arch,sockets,memory,podman,os_name")
	}()
	wg.Wait()

	if errSys != nil {
		return Snapshot{}, errSys
	}
	if errMon != nil {
		return Snapshot{}, errMon
	}
	if errDet != nil {
		return Snapshot{}, errDet
	}

	type validSystem struct {
		id     string
		record map[string]any
	}
	systems := make([]validSystem, 0, len(rawSystems))
	for _, s := range rawSystems {
		if id, ok := parseIdentifier(s["id"]); ok {
			systems = append(systems, validSystem{id: id, record: s})
		}
	}

	detailsBySys := make(map[string]map[string]any, len(details))
	for _, d := range details {
		if sysID, ok := parseIdentifier(d["system"]); ok {
			detailsBySys[sysID] = d
		} else if id, ok := parseIdentifier(d["id"]); ok {
			detailsBySys[id] = d
		}
	}

	monitorsBySys := make(map[string][]NetworkMonitor)
	for _, m := range monitors {
		sysID, ok := parseIdentifier(m["system"])
		if !ok {
			continue
		}
		if cleaned, ok := normalizeMonitor(m); ok {
			monitorsBySys[sysID] = append(monitorsBySys[sysID], cleaned)
		}
	}

	nodes := make([]Node, len(systems))
	if len(systems) > 0 {
		var prevByID map[string]Node
		c.cacheMu.Lock()
		if c.cachedSnapshot != nil {
			prevByID = make(map[string]Node, len(c.cachedSnapshot.Nodes))
			for _, prevNode := range c.cachedSnapshot.Nodes {
				prevByID[prevNode.ID] = prevNode
			}
		}
		c.cacheMu.Unlock()

		workers := min(4, len(systems))
		var (
			nextIdx   int
			idxMu     sync.Mutex
			firstErr  error
			errMu     sync.Mutex
			workerCtx context.Context
			cancel    context.CancelFunc
		)
		workerCtx, cancel = context.WithCancel(ctx)
		defer cancel()

		var statsWG sync.WaitGroup
		statsWG.Add(workers)
		for range workers {
			go func() {
				defer statsWG.Done()
				for {
					idxMu.Lock()
					if nextIdx >= len(systems) {
						idxMu.Unlock()
						return
					}
					i := nextIdx
					nextIdx++
					idxMu.Unlock()

					sys := systems[i]
					info := asObject(sys.record["info"])
					detail := detailsBySys[sys.id]

					status := "unknown"
					if rawStatus := parseText(sys.record["status"]); rawStatus != nil {
						switch strings.ToLower(*rawStatus) {
						case "up", "down", "paused", "pending":
							status = strings.ToLower(*rawStatus)
						}
					}
					updatedAt := parseTimestamp(sys.record["updated"])

					nodeMonitors := monitorsBySys[sys.id]
					if nodeMonitors == nil {
						nodeMonitors = []NetworkMonitor{}
					}

					if status != "up" && prevByID != nil {
						if prev, ok := prevByID[sys.id]; ok &&
							updatedAt != nil && prev.UpdatedAt != nil && *updatedAt == *prev.UpdatedAt {
							reused := cloneNode(prev)
							reused.Name = parseText(sys.record["name"])
							reused.Tags = parseTagList(sys.record["tags"])
							reused.Status = status
							reused.UpdatedAt = updatedAt
							reused.LastSeenAt = firstNonNil(parseUnixTimestamp(info["ls"]), reused.LastSeenAt)
							reused.SwapPercent = firstNonNil(parsePercent(info["sp"]), reused.SwapPercent)
							reused.InodesPercent = firstNonNil(parsePercent(info["ip"]), reused.InodesPercent)
							reused.Pve = firstNonNil(parsePveStatus(info), reused.Pve)
							reused.Containers = firstNonNil(parseContainerStatus(info), reused.Containers)
							reused.OS = firstNonNil(parseText(detail["os_name"]), parseText(info["o"]))
							reused.Kernel = firstNonNil(parseText(detail["kernel"]), parseText(info["k"]))
							reused.Arch = parseText(detail["arch"])
							reused.CPUModel = firstNonNil(parseText(detail["cpu"]), parseText(info["m"]))
							reused.Cores = firstNonNil(parseInteger(detail["cores"], 1, maxSafeInteger), parseInteger(info["c"], 1, maxSafeInteger))
							reused.Threads = firstNonNil(parseInteger(detail["threads"], 1, maxSafeInteger), parseInteger(info["t"], 1, maxSafeInteger))
							reused.Sockets = parseInteger(detail["sockets"], 1, maxSafeInteger)
							reused.Monitors = nodeMonitors
							nodes[i] = reused
							continue
						}
					}

					params := url.Values{
						"page":    {"1"},
						"perPage": {"1"},
						"sort":    {"-created,-id"},
						"filter":  {fmt.Sprintf(`system="%s" && type="1m"`, sys.id)},
						"fields":  {"created,stats.b,stats.ns,stats.nr,stats.ni,stats.nie,stats.mem,stats.m,stats.mu,stats.mb,stats.d,stats.du,stats.it,stats.iu,stats.swap,stats.s,stats.su,stats.swio,stats.cpus,stats.cpub,stats.dio,stats.diot,stats.dios,stats.efs,stats.t,stats.g,stats.tcp,stats.bat"},
					}
					res, err := c.getPage(workerCtx, "system_stats", params)
					if err != nil {
						errMu.Lock()
						if firstErr == nil {
							firstErr = err
							cancel()
						}
						errMu.Unlock()
						return
					}

					var sample map[string]any
					if len(res.Items) > 0 {
						sample = res.Items[0]
					}

					var sampleStats any
					var sampleCreated *string
					if sample != nil {
						sampleStats = sample["stats"]
						sampleCreated = parseTimestamp(sample["created"])
					}

					caps := normalizeCapacities(sampleStats)
					metrics := normalizeSystemMetrics(sampleStats, info)
					nodeNetwork := normalizeNetwork(sampleStats, sampleCreated)
					if nodeNetwork.TxBytesPerSecond == nil && nodeNetwork.RxBytesPerSecond == nil {
						nodeNetwork.TxBytesPerSecond = parseNumber(info["bs"])
						nodeNetwork.RxBytesPerSecond = parseNumber(info["br"])
						if nodeNetwork.TxBytesPerSecond != nil || nodeNetwork.RxBytesPerSecond != nil {
							nodeNetwork.SampledAt = updatedAt
						}
					}

					nodes[i] = Node{
						ID:                   sys.id,
						Name:                 parseText(sys.record["name"]),
						Tags:                 parseTagList(sys.record["tags"]),
						Status:               status,
						UpdatedAt:            updatedAt,
						LastSeenAt:           parseUnixTimestamp(info["ls"]),
						OS:                   firstNonNil(parseText(detail["os_name"]), parseText(info["o"])),
						Kernel:               firstNonNil(parseText(detail["kernel"]), parseText(info["k"])),
						Arch:                 parseText(detail["arch"]),
						CPUModel:             firstNonNil(parseText(detail["cpu"]), parseText(info["m"])),
						Cores:                firstNonNil(parseInteger(detail["cores"], 1, maxSafeInteger), parseInteger(info["c"], 1, maxSafeInteger)),
						Threads:              firstNonNil(parseInteger(detail["threads"], 1, maxSafeInteger), parseInteger(info["t"], 1, maxSafeInteger)),
						Sockets:              parseInteger(detail["sockets"], 1, maxSafeInteger),
						CPUPercent:           parsePercent(info["cpu"]),
						CPUCorePercents:      metrics.CPUCorePercents,
						CPUBreakdown:         metrics.CPUBreakdown,
						MemoryPercent:        parsePercent(info["mp"]),
						DiskPercent:          parsePercent(info["dp"]),
						SwapPercent:          parsePercent(info["sp"]),
						InodesPercent:        parsePercent(info["ip"]),
						MemoryUsedBytes:      caps.MemoryUsedBytes,
						MemoryTotalBytes:     firstNonNil(caps.MemoryTotalBytes, parseInteger(detail["memory"], 0, maxSafeInteger)),
						MemoryBuffCacheBytes: caps.MemoryBuffCacheBytes,
						DiskUsedBytes:        caps.DiskUsedBytes,
						DiskTotalBytes:       caps.DiskTotalBytes,
						InodesUsed:           caps.InodesUsed,
						InodesTotal:          caps.InodesTotal,
						SwapUsedBytes:        metrics.SwapUsedBytes,
						SwapTotalBytes:       metrics.SwapTotalBytes,
						SwapIO:               metrics.SwapIO,
						DiskIO:               metrics.DiskIO,
						TcpConnections:       metrics.TcpConnections,
						Filesystems:          metrics.Filesystems,
						TemperaturesCelsius:  metrics.TemperaturesCelsius,
						GPUs:                 metrics.GPUs,
						Battery:              metrics.Battery,
						UptimeSeconds:        parseNonNegInt(info["u"]),
						LoadAverage:          parseLoadAverage(info["la"]),
						AgentVersion:         parseText(info["v"]),
						Network:              nodeNetwork,
						Monitors:             nodeMonitors,
						Pve:                  parsePveStatus(info),
						Containers:           parseContainerStatus(info),
					}
				}
			}()
		}
		statsWG.Wait()
		if firstErr != nil {
			return Snapshot{}, firstErr
		}
	}

	return Snapshot{
		GeneratedAt: c.now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Nodes:       nodes,
	}, nil
}
