package beszel

import (
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	maxSafeInteger = (1 << 53) - 1
	gibBytes       = 1024.0 * 1024.0 * 1024.0
	mibBytes       = 1024.0 * 1024.0
)

var (
	identifierPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	timestampPattern  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?(?:Z|[+-]\d{2}:\d{2})?$`)
	tzSuffixPattern   = regexp.MustCompile(`(?:Z|[+-]\d{2}:\d{2})$`)
)

func asObject(v any) map[string]any {
	if m, ok := v.(map[string]any); ok && m != nil {
		return m
	}
	return map[string]any{}
}

func asSlice(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	return nil
}

func sliceAt(s []any, idx int) any {
	if idx < 0 || idx >= len(s) {
		return nil
	}
	return s[idx]
}

func parseText(v any) *string {
	s, ok := v.(string)
	if !ok {
		return nil
	}
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func parseNumber(v any) *float64 {
	var f float64
	switch n := v.(type) {
	case float64:
		f = n
	case int:
		f = float64(n)
	case int64:
		f = float64(n)
	default:
		return nil
	}
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 {
		return nil
	}
	return &f
}

func parseInteger(v any, minVal, maxVal int64) *int64 {
	var i int64
	switch n := v.(type) {
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return nil
		}
		if n < float64(minVal) || n > float64(maxVal) {
			return nil
		}
		i = int64(n)
	case int:
		i = int64(n)
	case int64:
		i = n
	default:
		return nil
	}
	if i < minVal || i > maxVal {
		return nil
	}
	return &i
}

func parseNonNegInt(v any) *int64 {
	return parseInteger(v, 0, maxSafeInteger)
}

func parsePercent(v any) *float64 {
	n := parseNumber(v)
	if n == nil || *n > 100 {
		return nil
	}
	return n
}

func parseIdentifier(v any) (string, bool) {
	s := parseText(v)
	if s == nil || !identifierPattern.MatchString(*s) {
		return "", false
	}
	return *s, true
}

func parseTimestamp(v any) *string {
	raw := parseText(v)
	if raw == nil || !timestampPattern.MatchString(*raw) {
		return nil
	}
	iso := strings.Replace(*raw, " ", "T", 1)
	if !tzSuffixPattern.MatchString(iso) {
		iso += "Z"
	}
	t, err := time.Parse(time.RFC3339Nano, iso)
	if err != nil {
		return nil
	}
	formatted := t.UTC().Format("2006-01-02T15:04:05.000Z")
	return &formatted
}

func parseLoadAverage(v any) *[3]float64 {
	s := asSlice(v)
	if len(s) != 3 {
		return nil
	}
	var out [3]float64
	for i := range 3 {
		n := parseNumber(s[i])
		if n == nil {
			return nil
		}
		out[i] = *n
	}
	return &out
}

func parseUnixTimestamp(v any) *string {
	sec := parseNumber(v)
	if sec == nil {
		return nil
	}
	formatted := time.Unix(int64(*sec), 0).UTC().Format("2006-01-02T15:04:05.000Z")
	return &formatted
}

func parseTagList(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return []string{}
	}
	tags := make([]string, 0, len(arr))
	for _, item := range arr {
		if tag := parseText(item); tag != nil {
			tags = append(tags, *tag)
		}
	}
	return tags
}

func parseIntegerTuple(v any, size int, minVal int64) ([]*int64, bool) {
	arr := asSlice(v)
	if len(arr) != size {
		return nil, false
	}
	values := make([]*int64, size)
	hasValue := false
	for i := range size {
		parsed := parseInteger(arr[i], minVal, maxSafeInteger)
		values[i] = parsed
		if parsed != nil {
			hasValue = true
		}
	}
	return values, hasValue
}

func parseSwapIO(v any) *SwapIO {
	arr := asSlice(v)
	if len(arr) < 2 {
		return nil
	}
	in := parseNumber(arr[0])
	out := parseNumber(arr[1])
	if in == nil && out == nil {
		return nil
	}
	return &SwapIO{InBytesPerSecond: in, OutBytesPerSecond: out}
}

func parseTcpConnections(v any) *TcpConnections {
	values, ok := parseIntegerTuple(v, 3, 0)
	if !ok || !hasAnyInt(values) {
		return nil
	}
	return &TcpConnections{
		Established: values[0],
		TimeWait:    values[1],
		Total:       values[2],
	}
}

func hasAnyInt(values []*int64) bool {
	for _, v := range values {
		if v != nil {
			return true
		}
	}
	return false
}

func parsePveStatus(info map[string]any) *PveStatus {
	configured, _ := info["pvc"].(bool)
	guests, ok := parseIntegerTuple(info["pve"], 2, 0)
	if !ok && !configured {
		return nil
	}
	status := &PveStatus{Configured: configured || ok}
	if guests != nil {
		status.TotalGuests = guests[0]
		status.RunningGuests = guests[1]
	}
	return status
}

func parseContainerStatus(info map[string]any) *ContainerStatus {
	values, ok := parseIntegerTuple(info["cn"], 2, 0)
	if !ok || !hasAnyInt(values) {
		return nil
	}
	return &ContainerStatus{Running: values[0], Issues: values[1]}
}

func gibibytesToBytes(v any) *int64 {
	gib := parseNumber(v)
	if gib == nil {
		return nil
	}
	rounded := math.Round(*gib * gibBytes)
	return parseNonNegInt(rounded)
}

func mebibytesToBytes(v any) *int64 {
	mib := parseNumber(v)
	if mib == nil {
		return nil
	}
	rounded := math.Round(*mib * mibBytes)
	return parseNonNegInt(rounded)
}

func firstNonNil[T any](values ...*T) *T {
	for _, v := range values {
		if v != nil {
			return v
		}
	}
	return nil
}

type normalizedCapacities struct {
	MemoryUsedBytes      *int64
	MemoryTotalBytes     *int64
	MemoryBuffCacheBytes *int64
	DiskUsedBytes        *int64
	DiskTotalBytes       *int64
	InodesUsed           *int64
	InodesTotal          *int64
}

func normalizeCapacities(statsVal any) normalizedCapacities {
	stats := asObject(statsVal)
	mem := asSlice(stats["mem"])
	return normalizedCapacities{
		MemoryUsedBytes:      firstNonNil(parseNonNegInt(sliceAt(mem, 1)), gibibytesToBytes(stats["mu"])),
		MemoryTotalBytes:     firstNonNil(parseNonNegInt(sliceAt(mem, 0)), gibibytesToBytes(stats["m"])),
		MemoryBuffCacheBytes: firstNonNil(parseNonNegInt(sliceAt(mem, 2)), gibibytesToBytes(stats["mb"])),
		DiskUsedBytes:        gibibytesToBytes(stats["du"]),
		DiskTotalBytes:       gibibytesToBytes(stats["d"]),
		InodesUsed:           parseNonNegInt(stats["iu"]),
		InodesTotal:          parseNonNegInt(stats["it"]),
	}
}

type normalizedSystemMetrics struct {
	SwapUsedBytes       *int64
	SwapTotalBytes      *int64
	SwapIO              *SwapIO
	CPUCorePercents     []*float64
	CPUBreakdown        *CPUBreakdown
	DiskIO              *DiskIO
	TcpConnections      *TcpConnections
	Filesystems         []Filesystem
	TemperaturesCelsius map[string]*float64
	GPUs                map[string]GPUData
	Battery             *BatteryData
}

func normalizeSystemMetrics(statsVal, infoVal any) normalizedSystemMetrics {
	stats := asObject(statsVal)
	info := asObject(infoVal)

	swap := asSlice(stats["swap"])
	breakdown := asSlice(stats["cpub"])
	if len(breakdown) != 8 {
		breakdown = nil
	}
	io := asSlice(stats["dio"])
	ioTotals := asSlice(stats["diot"])
	ioStats := asSlice(stats["dios"])

	weighted := parseNumber(sliceAt(ioStats, 5))
	var queueDepth *float64
	if weighted != nil {
		q := *weighted / 100.0
		queueDepth = &q
	}

	diskIO := DiskIO{
		ReadBytesPerSecond:  parseNumber(sliceAt(io, 0)),
		WriteBytesPerSecond: parseNumber(sliceAt(io, 1)),
		ReadBytesTotal:      parseNonNegInt(sliceAt(ioTotals, 0)),
		WriteBytesTotal:     parseNonNegInt(sliceAt(ioTotals, 1)),
		ReadTimePercent:     parseNumber(sliceAt(ioStats, 0)),
		WriteTimePercent:    parseNumber(sliceAt(ioStats, 1)),
		UtilizationPercent:  parsePercent(sliceAt(ioStats, 2)),
		ReadAwaitMs:         parseNumber(sliceAt(ioStats, 3)),
		WriteAwaitMs:        parseNumber(sliceAt(ioStats, 4)),
		QueueDepth:          queueDepth,
	}
	var diskIOPtr *DiskIO
	if hasAnyDiskIO(diskIO) {
		diskIOPtr = &diskIO
	}

	capacities := normalizeCapacities(stats)
	var filesystems []Filesystem
	if capacities.DiskTotalBytes != nil || capacities.DiskUsedBytes != nil ||
		capacities.InodesUsed != nil || capacities.InodesTotal != nil {
		rootName := "root"
		if rdn := parseText(info["rdn"]); rdn != nil {
			rootName = *rdn
		}
		filesystems = append(filesystems, Filesystem{
			Name:        rootName,
			UsedBytes:   capacities.DiskUsedBytes,
			TotalBytes:  capacities.DiskTotalBytes,
			InodesUsed:  capacities.InodesUsed,
			InodesTotal: capacities.InodesTotal,
		})
	}
	efs := asObject(stats["efs"])
	if len(efs) > 0 {
		keys := make([]string, 0, len(efs))
		for k := range efs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			name := parseText(k)
			if name == nil {
				continue
			}
			fs := asObject(efs[k])
			totalBytes := gibibytesToBytes(fs["d"])
			usedBytes := gibibytesToBytes(fs["du"])
			inodesUsed := parseNonNegInt(fs["iu"])
			inodesTotal := parseNonNegInt(fs["it"])
			if totalBytes != nil || usedBytes != nil || inodesUsed != nil || inodesTotal != nil {
				filesystems = append(filesystems, Filesystem{
					Name:        *name,
					TotalBytes:  totalBytes,
					UsedBytes:   usedBytes,
					InodesUsed:  inodesUsed,
					InodesTotal: inodesTotal,
				})
			}
		}
	}

	rawTemps := asObject(stats["t"])
	var temps map[string]*float64
	hasTempValue := false
	if len(rawTemps) > 0 {
		temps = make(map[string]*float64, len(rawTemps))
		for k, v := range rawTemps {
			name := parseText(k)
			if name == nil {
				continue
			}
			var tempPtr *float64
			if f, ok := v.(float64); ok && !math.IsNaN(f) && !math.IsInf(f, 0) && f >= -273.15 {
				val := f
				tempPtr = &val
				hasTempValue = true
			}
			temps[*name] = tempPtr
		}
	}
	if !hasTempValue {
		temps = nil
	}

	cpuBreakdown := CPUBreakdown{
		UserPercent:    parsePercent(sliceAt(breakdown, 0)),
		SystemPercent:  parsePercent(sliceAt(breakdown, 1)),
		IowaitPercent:  parsePercent(sliceAt(breakdown, 2)),
		StealPercent:   parsePercent(sliceAt(breakdown, 3)),
		IdlePercent:    parsePercent(sliceAt(breakdown, 4)),
		IrqPercent:     parsePercent(sliceAt(breakdown, 5)),
		SoftirqPercent: parsePercent(sliceAt(breakdown, 6)),
		NicePercent:    parsePercent(sliceAt(breakdown, 7)),
	}
	var cpuBreakdownPtr *CPUBreakdown
	if hasAnyCPUBreakdown(cpuBreakdown) {
		cpuBreakdownPtr = &cpuBreakdown
	}

	var corePercents []*float64
	if rawCores := asSlice(stats["cpus"]); len(rawCores) > 0 {
		parsed := make([]*float64, len(rawCores))
		hasCore := false
		for i, c := range rawCores {
			p := parsePercent(c)
			parsed[i] = p
			if p != nil {
				hasCore = true
			}
		}
		if hasCore {
			corePercents = parsed
		}
	}

	rawGPUs := asObject(stats["g"])
	var gpus map[string]GPUData
	if len(rawGPUs) > 0 {
		gpus = make(map[string]GPUData, len(rawGPUs))
		for rawID, rawVal := range rawGPUs {
			id := parseText(rawID)
			if id == nil {
				continue
			}
			g := asObject(rawVal)
			entry := GPUData{
				Name:             parseText(g["n"]),
				UsagePercent:     parsePercent(g["u"]),
				MemoryUsedBytes:  mebibytesToBytes(g["mu"]),
				MemoryTotalBytes: mebibytesToBytes(g["mt"]),
				PowerWatts:       parseNumber(g["p"]),
			}
			if tf, ok := g["t"].(float64); ok && !math.IsNaN(tf) && !math.IsInf(tf, 0) && tf >= -273.15 {
				val := tf
				entry.TemperatureCelsius = &val
			}
			if hasAnyGPUData(entry) {
				gpus[*id] = entry
			}
		}
		if len(gpus) == 0 {
			gpus = nil
		}
	}

	var batteryPtr *BatteryData
	if rawBat := asSlice(stats["bat"]); len(rawBat) > 0 {
		pct := parsePercent(sliceAt(rawBat, 0))
		st := parseInteger(sliceAt(rawBat, 1), 0, 32)
		if pct != nil || st != nil {
			batteryPtr = &BatteryData{
				Percent: pct,
				State:   st,
			}
		}
	}

	return normalizedSystemMetrics{
		SwapUsedBytes:       firstNonNil(parseNonNegInt(sliceAt(swap, 1)), gibibytesToBytes(stats["su"])),
		SwapTotalBytes:      firstNonNil(parseNonNegInt(sliceAt(swap, 0)), gibibytesToBytes(stats["s"])),
		SwapIO:              parseSwapIO(stats["swio"]),
		CPUCorePercents:     corePercents,
		CPUBreakdown:        cpuBreakdownPtr,
		DiskIO:              diskIOPtr,
		TcpConnections:      parseTcpConnections(stats["tcp"]),
		Filesystems:         filesystems,
		TemperaturesCelsius: temps,
		GPUs:                gpus,
		Battery:             batteryPtr,
	}
}

func hasAnyGPUData(g GPUData) bool {
	return g.Name != nil ||
		g.UsagePercent != nil ||
		g.MemoryUsedBytes != nil ||
		g.MemoryTotalBytes != nil ||
		g.PowerWatts != nil ||
		g.TemperatureCelsius != nil
}

func hasAnyDiskIO(d DiskIO) bool {
	return d.ReadBytesPerSecond != nil ||
		d.WriteBytesPerSecond != nil ||
		d.ReadBytesTotal != nil ||
		d.WriteBytesTotal != nil ||
		d.ReadTimePercent != nil ||
		d.WriteTimePercent != nil ||
		d.UtilizationPercent != nil ||
		d.ReadAwaitMs != nil ||
		d.WriteAwaitMs != nil ||
		d.QueueDepth != nil
}

func hasAnyCPUBreakdown(b CPUBreakdown) bool {
	return b.UserPercent != nil ||
		b.SystemPercent != nil ||
		b.IowaitPercent != nil ||
		b.StealPercent != nil ||
		b.IdlePercent != nil ||
		b.IrqPercent != nil ||
		b.SoftirqPercent != nil ||
		b.NicePercent != nil
}

func parseRate(bytesVal, legacyVal any) *float64 {
	if b := parseNumber(bytesVal); b != nil {
		return b
	}
	legacy := parseNumber(legacyVal)
	if legacy == nil {
		return nil
	}
	converted := *legacy * mibBytes
	return parseNumber(converted)
}

func parseMilliseconds(v any) *float64 {
	n := parseNumber(v)
	if n == nil || *n <= 0 {
		return nil
	}
	ms := *n / 1000.0
	return &ms
}

func normalizeNetwork(statsVal any, sampledAt *string) Network {
	stats := asObject(statsVal)
	bandwidth := asSlice(stats["b"])
	interfaces := map[string]NetworkInterface{}

	for rawName, rawVal := range asObject(stats["ni"]) {
		name := parseText(rawName)
		arr := asSlice(rawVal)
		if name == nil || len(arr) != 4 {
			continue
		}
		interfaces[*name] = NetworkInterface{
			TxBytesPerSecond: parseNumber(arr[0]),
			RxBytesPerSecond: parseNumber(arr[1]),
			TxBytesTotal:     parseNonNegInt(arr[2]),
			RxBytesTotal:     parseNonNegInt(arr[3]),
		}
	}

	for rawName, rawVal := range asObject(stats["nie"]) {
		name := parseText(rawName)
		arr := asSlice(rawVal)
		if name == nil || len(arr) != 4 {
			continue
		}
		iface := interfaces[*name]
		iface.ErrorsSent = parseNonNegInt(arr[0])
		iface.ErrorsReceived = parseNonNegInt(arr[1])
		iface.DiscardsSent = parseNonNegInt(arr[2])
		iface.DiscardsReceived = parseNonNegInt(arr[3])
		interfaces[*name] = iface
	}

	return Network{
		SampledAt:        sampledAt,
		TxBytesPerSecond: parseRate(sliceAt(bandwidth, 0), stats["ns"]),
		RxBytesPerSecond: parseRate(sliceAt(bandwidth, 1), stats["nr"]),
		Interfaces:       interfaces,
	}
}

func normalizeMonitor(v any) (NetworkMonitor, bool) {
	m := asObject(v)
	id, ok := parseIdentifier(m["id"])
	if !ok {
		return NetworkMonitor{}, false
	}

	var protocol *string
	if rawProto := parseText(m["protocol"]); rawProto != nil {
		p := strings.ToLower(*rawProto)
		if p == "icmp" || p == "tcp" || p == "http" || p == "dns" {
			protocol = &p
		}
	}

	var port *int64
	if protocol != nil && *protocol == "tcp" {
		port = parseInteger(m["port"], 1, 65535)
	}

	enabled, _ := m["enabled"].(bool)

	var ipVersion *int64
	if version := parseInteger(m["ipVersion"], 0, 6); version != nil &&
		(*version == 0 || *version == 4 || *version == 6) {
		ipVersion = version
	}

	return NetworkMonitor{
		ID:                  id,
		Name:                parseText(m["name"]),
		Target:              parseText(m["target"]),
		Protocol:            protocol,
		Port:                port,
		IPVersion:           ipVersion,
		StatusCodes:         parseText(m["statusCodes"]),
		IntervalSeconds:     parseInteger(m["interval"], 1, 3600),
		Enabled:             enabled,
		ResponseMs:          parseMilliseconds(m["res"]),
		AverageResponseMs1h: parseMilliseconds(m["resAvg1h"]),
		MinimumResponseMs1h: parseMilliseconds(m["resMin1h"]),
		MaximumResponseMs1h: parseMilliseconds(m["resMax1h"]),
		PacketLossPercent1h: parsePercent(m["loss1h"]),
		UpdatedAt:           parseTimestamp(m["updated"]),
	}, true
}
