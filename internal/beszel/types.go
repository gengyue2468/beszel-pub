package beszel

import (
	"errors"
	"time"
)

var (
	// ErrConfig indicates missing or invalid Beszel upstream configuration.
	ErrConfig = errors.New("beszel configuration is missing or invalid")
	// ErrUpstream indicates the upstream Beszel hub could not be reached or returned invalid data.
	ErrUpstream = errors.New("beszel data is unavailable")
	// ErrInvalidParam indicates a caller provided an invalid query or path parameter.
	ErrInvalidParam = errors.New("invalid parameter")
	// ErrTooManySubscribers indicates the event hub has reached its subscriber limit.
	ErrTooManySubscribers = errors.New("too many event subscribers")
	// ErrTooManyStatsRequests indicates the shared upstream query limit was reached.
	ErrTooManyStatsRequests = errors.New("too many statistics requests")
)

// Config holds the connection settings for an upstream Beszel (PocketBase) hub.
type Config struct {
	BaseURL  string
	Email    string
	Password string
	// DisableRealtime disables the background PocketBase realtime SSE overlay when true.
	DisableRealtime bool
}

// NetworkInterface holds per-interface bandwidth rates and byte counters.
type NetworkInterface struct {
	TxBytesPerSecond *float64 `json:"txBytesPerSecond"`
	RxBytesPerSecond *float64 `json:"rxBytesPerSecond"`
	TxBytesTotal     *int64   `json:"txBytesTotal"`
	RxBytesTotal     *int64   `json:"rxBytesTotal"`
	ErrorsSent       *int64   `json:"errorsSent"`
	ErrorsReceived   *int64   `json:"errorsReceived"`
	DiscardsSent     *int64   `json:"discardsSent"`
	DiscardsReceived *int64   `json:"discardsReceived"`
}

// Network holds aggregate network throughput and per-interface metrics.
type Network struct {
	SampledAt        *string                     `json:"sampledAt"`
	TxBytesPerSecond *float64                    `json:"txBytesPerSecond"`
	RxBytesPerSecond *float64                    `json:"rxBytesPerSecond"`
	Interfaces       map[string]NetworkInterface `json:"interfaces"`
}

// NetworkMonitor represents a Beszel network_monitors record.
type NetworkMonitor struct {
	ID                  string   `json:"id"`
	Name                *string  `json:"name"`
	Target              *string  `json:"target"`
	Protocol            *string  `json:"protocol"`
	Port                *int64   `json:"port"`
	IPVersion           *int64   `json:"ipVersion"`
	StatusCodes         *string  `json:"statusCodes"`
	IntervalSeconds     *int64   `json:"intervalSeconds"`
	Enabled             bool     `json:"enabled"`
	ResponseMs          *float64 `json:"responseMs"`
	AverageResponseMs1h *float64 `json:"averageResponseMs1h"`
	MinimumResponseMs1h *float64 `json:"minimumResponseMs1h"`
	MaximumResponseMs1h *float64 `json:"maximumResponseMs1h"`
	PacketLossPercent1h *float64 `json:"packetLossPercent1h"`
	UpdatedAt           *string  `json:"updatedAt"`
}

// CPUBreakdown holds the 8-part CPU time percentage breakdown.
type CPUBreakdown struct {
	UserPercent    *float64 `json:"userPercent"`
	SystemPercent  *float64 `json:"systemPercent"`
	IowaitPercent  *float64 `json:"iowaitPercent"`
	StealPercent   *float64 `json:"stealPercent"`
	IdlePercent    *float64 `json:"idlePercent"`
	IrqPercent     *float64 `json:"irqPercent"`
	SoftirqPercent *float64 `json:"softirqPercent"`
	NicePercent    *float64 `json:"nicePercent"`
}

// DiskIO holds disk throughput, totals, utilization, await, and queue depth.
type DiskIO struct {
	ReadBytesPerSecond  *float64 `json:"readBytesPerSecond"`
	WriteBytesPerSecond *float64 `json:"writeBytesPerSecond"`
	ReadBytesTotal      *int64   `json:"readBytesTotal"`
	WriteBytesTotal     *int64   `json:"writeBytesTotal"`
	ReadTimePercent     *float64 `json:"readTimePercent"`
	WriteTimePercent    *float64 `json:"writeTimePercent"`
	UtilizationPercent  *float64 `json:"utilizationPercent"`
	ReadAwaitMs         *float64 `json:"readAwaitMs"`
	WriteAwaitMs        *float64 `json:"writeAwaitMs"`
	QueueDepth          *float64 `json:"queueDepth"`
}

// Filesystem represents a mounted filesystem's capacity.
type Filesystem struct {
	Name        string `json:"name"`
	UsedBytes   *int64 `json:"usedBytes"`
	TotalBytes  *int64 `json:"totalBytes"`
	InodesUsed  *int64 `json:"inodesUsed"`
	InodesTotal *int64 `json:"inodesTotal"`
}

// SwapIO holds swap-in and swap-out throughput in bytes per second.
type SwapIO struct {
	InBytesPerSecond  *float64 `json:"inBytesPerSecond"`
	OutBytesPerSecond *float64 `json:"outBytesPerSecond"`
}

// TcpConnections holds TCP socket counts reported by Linux hosts.
type TcpConnections struct {
	Established *int64 `json:"established"`
	TimeWait    *int64 `json:"timeWait"`
	Total       *int64 `json:"total"`
}

// PveStatus summarizes Proxmox VE guest monitoring for a system.
type PveStatus struct {
	Configured    bool   `json:"configured"`
	TotalGuests   *int64 `json:"totalGuests"`
	RunningGuests *int64 `json:"runningGuests"`
}

// ContainerStatus summarizes running containers and containers with issues.
type ContainerStatus struct {
	Running *int64 `json:"running"`
	Issues  *int64 `json:"issues"`
}

// GPUData holds per-GPU utilization, VRAM, power, and temperature metrics.
type GPUData struct {
	Name               *string  `json:"name"`
	UsagePercent       *float64 `json:"usagePercent"`
	MemoryUsedBytes    *int64   `json:"memoryUsedBytes"`
	MemoryTotalBytes   *int64   `json:"memoryTotalBytes"`
	PowerWatts         *float64 `json:"powerWatts"`
	TemperatureCelsius *float64 `json:"temperatureCelsius"`
}

// BatteryData holds battery charge percentage and state code reported by Beszel.
type BatteryData struct {
	Percent *float64 `json:"percent"`
	State   *int64   `json:"state"`
}

// Node represents a single monitored system in Beszel.
type Node struct {
	ID                   string              `json:"id"`
	Name                 *string             `json:"name"`
	Tags                 []string            `json:"tags"`
	Status               string              `json:"status"`
	UpdatedAt            *string             `json:"updatedAt"`
	LastSeenAt           *string             `json:"lastSeenAt"`
	OS                   *string             `json:"os"`
	Kernel               *string             `json:"kernel"`
	Arch                 *string             `json:"arch"`
	CPUModel             *string             `json:"cpuModel"`
	Cores                *int64              `json:"cores"`
	Threads              *int64              `json:"threads"`
	Sockets              *int64              `json:"sockets"`
	CPUPercent           *float64            `json:"cpuPercent"`
	CPUCorePercents      []*float64          `json:"cpuCorePercents"`
	CPUBreakdown         *CPUBreakdown       `json:"cpuBreakdown"`
	MemoryPercent        *float64            `json:"memoryPercent"`
	DiskPercent          *float64            `json:"diskPercent"`
	SwapPercent          *float64            `json:"swapPercent"`
	InodesPercent        *float64            `json:"inodesPercent"`
	MemoryUsedBytes      *int64              `json:"memoryUsedBytes"`
	MemoryTotalBytes     *int64              `json:"memoryTotalBytes"`
	MemoryBuffCacheBytes *int64              `json:"memoryBuffCacheBytes"`
	DiskUsedBytes        *int64              `json:"diskUsedBytes"`
	DiskTotalBytes       *int64              `json:"diskTotalBytes"`
	InodesUsed           *int64              `json:"inodesUsed"`
	InodesTotal          *int64              `json:"inodesTotal"`
	SwapUsedBytes        *int64              `json:"swapUsedBytes"`
	SwapTotalBytes       *int64              `json:"swapTotalBytes"`
	SwapIO               *SwapIO             `json:"swapIo"`
	DiskIO               *DiskIO             `json:"diskIo"`
	TcpConnections       *TcpConnections     `json:"tcpConnections"`
	Filesystems          []Filesystem        `json:"filesystems"`
	TemperaturesCelsius  map[string]*float64 `json:"temperaturesCelsius"`
	GPUs                 map[string]GPUData  `json:"gpus"`
	Battery              *BatteryData        `json:"battery,omitempty"`
	UptimeSeconds        *int64              `json:"uptimeSeconds"`
	LoadAverage          *[3]float64         `json:"loadAverage"`
	AgentVersion         *string             `json:"agentVersion"`
	Network              Network             `json:"network"`
	Monitors             []NetworkMonitor    `json:"monitors"`
	Pve                  *PveStatus          `json:"pve"`
	Containers           *ContainerStatus    `json:"containers"`
}

// Snapshot represents a point-in-time view of all Beszel nodes.
type Snapshot struct {
	GeneratedAt string `json:"generatedAt"`
	Nodes       []Node `json:"nodes"`
}

// StatsPoint represents a single historical data point from Beszel's system_stats collection.
type StatsPoint struct {
	CreatedAt            string              `json:"createdAt"`
	CPUPercent           *float64            `json:"cpuPercent"`
	CPUCorePercents      []*float64          `json:"cpuCorePercents,omitempty"`
	MemoryPercent        *float64            `json:"memoryPercent"`
	MemoryUsedBytes      *int64              `json:"memoryUsedBytes"`
	MemoryTotalBytes     *int64              `json:"memoryTotalBytes"`
	MemoryBuffCacheBytes *int64              `json:"memoryBuffCacheBytes"`
	DiskPercent          *float64            `json:"diskPercent"`
	DiskUsedBytes        *int64              `json:"diskUsedBytes"`
	DiskTotalBytes       *int64              `json:"diskTotalBytes"`
	InodesUsed           *int64              `json:"inodesUsed"`
	InodesTotal          *int64              `json:"inodesTotal"`
	SwapUsedBytes        *int64              `json:"swapUsedBytes"`
	SwapTotalBytes       *int64              `json:"swapTotalBytes"`
	SwapIO               *SwapIO             `json:"swapIo"`
	LoadAverage          *[3]float64         `json:"loadAverage"`
	Network              Network             `json:"network"`
	DiskIO               *DiskIO             `json:"diskIo"`
	TcpConnections       *TcpConnections     `json:"tcpConnections"`
	TemperaturesCelsius  map[string]*float64 `json:"temperaturesCelsius"`
	GPUs                 map[string]GPUData  `json:"gpus"`
	Battery              *BatteryData        `json:"battery,omitempty"`
}

// SystemStatsResponse is returned by the historical system stats endpoint.
type SystemStatsResponse struct {
	SystemID    string       `json:"systemId"`
	Type        string       `json:"type"`
	GeneratedAt string       `json:"generatedAt"`
	Points      []StatsPoint `json:"points"`
}

// MonitorStatsPoint represents a single historical point from Beszel's network_monitor_stats collection.
type MonitorStatsPoint struct {
	CreatedAt   string   `json:"createdAt"`
	MonitorID   string   `json:"monitorId"`
	AvgMs       *float64 `json:"avgMs"`
	MinMs       *float64 `json:"minMs"`
	MaxMs       *float64 `json:"maxMs"`
	LossPercent *float64 `json:"lossPercent"`
}

// MonitorStatsResponse is returned by the historical network monitor stats endpoint.
type MonitorStatsResponse struct {
	SystemID    string              `json:"systemId"`
	Type        string              `json:"type"`
	GeneratedAt string              `json:"generatedAt"`
	Points      []MonitorStatsPoint `json:"points"`
}

// RealtimeSample holds the latest realtime SSE payload received for a system.
type RealtimeSample struct {
	ReceivedAt time.Time
	Info       map[string]any
	Stats      map[string]any
}

// cloneSnapshot returns a deep copy of a Snapshot so callers can safely overlay live metrics.
func cloneSnapshot(src Snapshot) Snapshot {
	dst := Snapshot{
		GeneratedAt: src.GeneratedAt,
		Nodes:       make([]Node, len(src.Nodes)),
	}
	for i, n := range src.Nodes {
		dst.Nodes[i] = cloneNode(n)
	}
	return dst
}

func cloneNode(n Node) Node {
	out := n
	out.Name = clonePtr(n.Name)
	out.Tags = append([]string(nil), n.Tags...)
	out.UpdatedAt = clonePtr(n.UpdatedAt)
	out.LastSeenAt = clonePtr(n.LastSeenAt)
	out.OS = clonePtr(n.OS)
	out.Kernel = clonePtr(n.Kernel)
	out.Arch = clonePtr(n.Arch)
	out.CPUModel = clonePtr(n.CPUModel)
	out.Cores = clonePtr(n.Cores)
	out.Threads = clonePtr(n.Threads)
	out.Sockets = clonePtr(n.Sockets)
	out.CPUPercent = clonePtr(n.CPUPercent)
	out.MemoryPercent = clonePtr(n.MemoryPercent)
	out.DiskPercent = clonePtr(n.DiskPercent)
	out.SwapPercent = clonePtr(n.SwapPercent)
	out.InodesPercent = clonePtr(n.InodesPercent)
	out.MemoryUsedBytes = clonePtr(n.MemoryUsedBytes)
	out.MemoryTotalBytes = clonePtr(n.MemoryTotalBytes)
	out.MemoryBuffCacheBytes = clonePtr(n.MemoryBuffCacheBytes)
	out.DiskUsedBytes = clonePtr(n.DiskUsedBytes)
	out.DiskTotalBytes = clonePtr(n.DiskTotalBytes)
	out.InodesUsed = clonePtr(n.InodesUsed)
	out.InodesTotal = clonePtr(n.InodesTotal)
	out.SwapUsedBytes = clonePtr(n.SwapUsedBytes)
	out.SwapTotalBytes = clonePtr(n.SwapTotalBytes)
	out.UptimeSeconds = clonePtr(n.UptimeSeconds)
	out.LoadAverage = clonePtr(n.LoadAverage)
	out.AgentVersion = clonePtr(n.AgentVersion)

	if n.CPUCorePercents != nil {
		out.CPUCorePercents = make([]*float64, len(n.CPUCorePercents))
		for i, v := range n.CPUCorePercents {
			out.CPUCorePercents[i] = clonePtr(v)
		}
	}
	if n.CPUBreakdown != nil {
		b := *n.CPUBreakdown
		b.UserPercent = clonePtr(b.UserPercent)
		b.SystemPercent = clonePtr(b.SystemPercent)
		b.IowaitPercent = clonePtr(b.IowaitPercent)
		b.StealPercent = clonePtr(b.StealPercent)
		b.IdlePercent = clonePtr(b.IdlePercent)
		b.IrqPercent = clonePtr(b.IrqPercent)
		b.SoftirqPercent = clonePtr(b.SoftirqPercent)
		b.NicePercent = clonePtr(b.NicePercent)
		out.CPUBreakdown = &b
	}
	if n.SwapIO != nil {
		out.SwapIO = &SwapIO{
			InBytesPerSecond:  clonePtr(n.SwapIO.InBytesPerSecond),
			OutBytesPerSecond: clonePtr(n.SwapIO.OutBytesPerSecond),
		}
	}
	if n.DiskIO != nil {
		d := *n.DiskIO
		d.ReadBytesPerSecond = clonePtr(d.ReadBytesPerSecond)
		d.WriteBytesPerSecond = clonePtr(d.WriteBytesPerSecond)
		d.ReadBytesTotal = clonePtr(d.ReadBytesTotal)
		d.WriteBytesTotal = clonePtr(d.WriteBytesTotal)
		d.ReadTimePercent = clonePtr(d.ReadTimePercent)
		d.WriteTimePercent = clonePtr(d.WriteTimePercent)
		d.UtilizationPercent = clonePtr(d.UtilizationPercent)
		d.ReadAwaitMs = clonePtr(d.ReadAwaitMs)
		d.WriteAwaitMs = clonePtr(d.WriteAwaitMs)
		d.QueueDepth = clonePtr(d.QueueDepth)
		out.DiskIO = &d
	}
	if n.TcpConnections != nil {
		out.TcpConnections = &TcpConnections{
			Established: clonePtr(n.TcpConnections.Established),
			TimeWait:    clonePtr(n.TcpConnections.TimeWait),
			Total:       clonePtr(n.TcpConnections.Total),
		}
	}
	if n.Filesystems != nil {
		out.Filesystems = make([]Filesystem, len(n.Filesystems))
		for i, fs := range n.Filesystems {
			out.Filesystems[i] = Filesystem{
				Name:        fs.Name,
				UsedBytes:   clonePtr(fs.UsedBytes),
				TotalBytes:  clonePtr(fs.TotalBytes),
				InodesUsed:  clonePtr(fs.InodesUsed),
				InodesTotal: clonePtr(fs.InodesTotal),
			}
		}
	}
	if n.TemperaturesCelsius != nil {
		out.TemperaturesCelsius = make(map[string]*float64, len(n.TemperaturesCelsius))
		for k, v := range n.TemperaturesCelsius {
			out.TemperaturesCelsius[k] = clonePtr(v)
		}
	}
	if n.GPUs != nil {
		out.GPUs = make(map[string]GPUData, len(n.GPUs))
		for k, g := range n.GPUs {
			out.GPUs[k] = GPUData{
				Name:               clonePtr(g.Name),
				UsagePercent:       clonePtr(g.UsagePercent),
				MemoryUsedBytes:    clonePtr(g.MemoryUsedBytes),
				MemoryTotalBytes:   clonePtr(g.MemoryTotalBytes),
				PowerWatts:         clonePtr(g.PowerWatts),
				TemperatureCelsius: clonePtr(g.TemperatureCelsius),
			}
		}
	}
	if n.Battery != nil {
		out.Battery = &BatteryData{
			Percent: clonePtr(n.Battery.Percent),
			State:   clonePtr(n.Battery.State),
		}
	}

	out.Network = Network{
		SampledAt:        clonePtr(n.Network.SampledAt),
		TxBytesPerSecond: clonePtr(n.Network.TxBytesPerSecond),
		RxBytesPerSecond: clonePtr(n.Network.RxBytesPerSecond),
		Interfaces:       make(map[string]NetworkInterface, len(n.Network.Interfaces)),
	}
	for k, iface := range n.Network.Interfaces {
		out.Network.Interfaces[k] = NetworkInterface{
			TxBytesPerSecond: clonePtr(iface.TxBytesPerSecond),
			RxBytesPerSecond: clonePtr(iface.RxBytesPerSecond),
			TxBytesTotal:     clonePtr(iface.TxBytesTotal),
			RxBytesTotal:     clonePtr(iface.RxBytesTotal),
			ErrorsSent:       clonePtr(iface.ErrorsSent),
			ErrorsReceived:   clonePtr(iface.ErrorsReceived),
			DiscardsSent:     clonePtr(iface.DiscardsSent),
			DiscardsReceived: clonePtr(iface.DiscardsReceived),
		}
	}

	out.Monitors = make([]NetworkMonitor, len(n.Monitors))
	for i, m := range n.Monitors {
		out.Monitors[i] = NetworkMonitor{
			ID:                  m.ID,
			Name:                clonePtr(m.Name),
			Target:              clonePtr(m.Target),
			Protocol:            clonePtr(m.Protocol),
			Port:                clonePtr(m.Port),
			IPVersion:           clonePtr(m.IPVersion),
			StatusCodes:         clonePtr(m.StatusCodes),
			IntervalSeconds:     clonePtr(m.IntervalSeconds),
			Enabled:             m.Enabled,
			ResponseMs:          clonePtr(m.ResponseMs),
			AverageResponseMs1h: clonePtr(m.AverageResponseMs1h),
			MinimumResponseMs1h: clonePtr(m.MinimumResponseMs1h),
			MaximumResponseMs1h: clonePtr(m.MaximumResponseMs1h),
			PacketLossPercent1h: clonePtr(m.PacketLossPercent1h),
			UpdatedAt:           clonePtr(m.UpdatedAt),
		}
	}
	if n.Pve != nil {
		out.Pve = &PveStatus{
			Configured:    n.Pve.Configured,
			TotalGuests:   clonePtr(n.Pve.TotalGuests),
			RunningGuests: clonePtr(n.Pve.RunningGuests),
		}
	}
	if n.Containers != nil {
		out.Containers = &ContainerStatus{
			Running: clonePtr(n.Containers.Running),
			Issues:  clonePtr(n.Containers.Issues),
		}
	}
	return out
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
