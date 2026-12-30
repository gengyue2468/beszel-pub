package beszel

import (
	"math"
	"testing"
)

func TestNormalizeCapacitiesAndMetrics(t *testing.T) {
	stats := map[string]any{
		"mem":  []any{float64(16_000_000_000), float64(4_000_000_000)},
		"d":    float64(100),
		"du":   float64(25.5),
		"swap": []any{float64(2_000_000_000), float64(500_000_000)},
		"cpus": []any{float64(12.5), float64(55.0)},
		"cpub": []any{float64(10), float64(5), float64(1), float64(0), float64(82), float64(0.5), float64(1), float64(0.5)},
		"dio":  []any{float64(1024), float64(2048)},
		"diot": []any{float64(10000), float64(20000)},
		"dios": []any{float64(120), float64(50), float64(45), float64(1.2), float64(2.4), float64(250)},
		"efs": map[string]any{
			"/data": map[string]any{"d": float64(500), "du": float64(100)},
		},
		"t": map[string]any{
			"cpu":     float64(48.5),
			"invalid": float64(-300),
		},
	}
	info := map[string]any{"rdn": "/"}

	caps := normalizeCapacities(stats)
	if caps.MemoryTotalBytes == nil || *caps.MemoryTotalBytes != 16_000_000_000 {
		t.Fatalf("unexpected memory total: %v", caps.MemoryTotalBytes)
	}
	if caps.MemoryUsedBytes == nil || *caps.MemoryUsedBytes != 4_000_000_000 {
		t.Fatalf("unexpected memory used: %v", caps.MemoryUsedBytes)
	}
	expectedDisk := int64(math.Round(100 * gibBytes))
	if caps.DiskTotalBytes == nil || *caps.DiskTotalBytes != expectedDisk {
		t.Fatalf("unexpected disk total: %v", caps.DiskTotalBytes)
	}

	m := normalizeSystemMetrics(stats, info)
	if m.SwapTotalBytes == nil || *m.SwapTotalBytes != 2_000_000_000 {
		t.Fatalf("unexpected swap total: %v", m.SwapTotalBytes)
	}
	if len(m.CPUCorePercents) != 2 || *m.CPUCorePercents[0] != 12.5 {
		t.Fatalf("unexpected cpu core percents: %v", m.CPUCorePercents)
	}
	if m.CPUBreakdown == nil || m.CPUBreakdown.IdlePercent == nil || *m.CPUBreakdown.IdlePercent != 82 {
		t.Fatalf("unexpected cpu breakdown: %+v", m.CPUBreakdown)
	}
	if m.DiskIO == nil || m.DiskIO.QueueDepth == nil || *m.DiskIO.QueueDepth != 2.5 {
		t.Fatalf("unexpected disk io: %+v", m.DiskIO)
	}
	if len(m.Filesystems) != 2 || m.Filesystems[0].Name != "/" || m.Filesystems[1].Name != "/data" {
		t.Fatalf("unexpected filesystems: %+v", m.Filesystems)
	}
	if m.TemperaturesCelsius == nil || m.TemperaturesCelsius["cpu"] == nil || *m.TemperaturesCelsius["cpu"] != 48.5 {
		t.Fatalf("unexpected temperatures: %+v", m.TemperaturesCelsius)
	}
	if m.TemperaturesCelsius["invalid"] != nil {
		t.Fatalf("expected invalid temperature below absolute zero to be nil")
	}
}

func TestNormalizeV22PublicFields(t *testing.T) {
	ts := "2026-12-09T10:00:00.000Z"
	stats := map[string]any{
		"it":   float64(1000),
		"iu":   float64(250),
		"swio": []any{float64(4096), float64(0)},
		"tcp":  []any{float64(12), float64(3), float64(40)},
		"ni": map[string]any{
			"eth0": []any{float64(100), float64(200), float64(1000), float64(2000)},
		},
		"nie": map[string]any{
			"eth0": []any{float64(5), float64(6), float64(7), float64(8)},
		},
		"efs": map[string]any{
			"/data": map[string]any{
				"d": float64(500), "du": float64(100),
				"it": float64(2000), "iu": float64(500),
			},
		},
	}

	caps := normalizeCapacities(stats)
	if caps.InodesUsed == nil || *caps.InodesUsed != 250 || caps.InodesTotal == nil || *caps.InodesTotal != 1000 {
		t.Fatalf("unexpected inode capacities: %+v", caps)
	}

	metrics := normalizeSystemMetrics(stats, nil)
	if metrics.SwapIO == nil || metrics.SwapIO.InBytesPerSecond == nil ||
		*metrics.SwapIO.InBytesPerSecond != 4096 || metrics.SwapIO.OutBytesPerSecond == nil ||
		*metrics.SwapIO.OutBytesPerSecond != 0 {
		t.Fatalf("unexpected swap io: %+v", metrics.SwapIO)
	}
	if metrics.TcpConnections == nil || metrics.TcpConnections.Established == nil ||
		*metrics.TcpConnections.Established != 12 || metrics.TcpConnections.TimeWait == nil ||
		*metrics.TcpConnections.TimeWait != 3 || metrics.TcpConnections.Total == nil ||
		*metrics.TcpConnections.Total != 40 {
		t.Fatalf("unexpected tcp connections: %+v", metrics.TcpConnections)
	}
	var dataFs *Filesystem
	for i := range metrics.Filesystems {
		if metrics.Filesystems[i].Name == "/data" {
			dataFs = &metrics.Filesystems[i]
			break
		}
	}
	if dataFs == nil || dataFs.InodesUsed == nil || *dataFs.InodesUsed != 500 ||
		dataFs.InodesTotal == nil || *dataFs.InodesTotal != 2000 {
		t.Fatalf("unexpected filesystem inodes: %+v", metrics.Filesystems)
	}

	net := normalizeNetwork(stats, &ts)
	iface := net.Interfaces["eth0"]
	if iface.ErrorsSent == nil || *iface.ErrorsSent != 5 || iface.ErrorsReceived == nil ||
		*iface.ErrorsReceived != 6 || iface.DiscardsSent == nil || *iface.DiscardsSent != 7 ||
		iface.DiscardsReceived == nil || *iface.DiscardsReceived != 8 {
		t.Fatalf("unexpected interface events: %+v", iface)
	}

	info := map[string]any{
		"sp":  float64(25),
		"ip":  float64(12.5),
		"ls":  float64(1767000000),
		"pvc": true,
		"pve": []any{float64(3), float64(2)},
		"cn":  []any{float64(4), float64(1)},
	}
	if got := parseUnixTimestamp(info["ls"]); got == nil || *got == "" {
		t.Fatalf("unexpected last seen: %v", got)
	}
	if pve := parsePveStatus(info); pve == nil || !pve.Configured ||
		pve.TotalGuests == nil || *pve.TotalGuests != 3 ||
		pve.RunningGuests == nil || *pve.RunningGuests != 2 {
		t.Fatalf("unexpected pve status: %+v", pve)
	}
	if containers := parseContainerStatus(info); containers == nil ||
		containers.Running == nil || *containers.Running != 4 ||
		containers.Issues == nil || *containers.Issues != 1 {
		t.Fatalf("unexpected container status: %+v", containers)
	}

	mon, ok := normalizeMonitor(map[string]any{
		"id":          "mon_2",
		"name":        "Gateway",
		"target":      "example.com",
		"protocol":    "http",
		"ipVersion":   float64(6),
		"statusCodes": "200-299,401",
		"interval":    float64(30),
		"enabled":     true,
	})
	if !ok || mon.Name == nil || *mon.Name != "Gateway" || mon.IPVersion == nil ||
		*mon.IPVersion != 6 || mon.StatusCodes == nil || *mon.StatusCodes != "200-299,401" {
		t.Fatalf("unexpected monitor: %+v", mon)
	}
}

func TestNormalizeNetworkAndMonitor(t *testing.T) {
	ts := "2026-12-09T10:00:00.000Z"
	net := normalizeNetwork(map[string]any{
		"ns": float64(2), // legacy MiB/s
		"nr": float64(4),
		"ni": map[string]any{
			"eth0": []any{float64(100), float64(200), float64(1000), float64(2000)},
		},
	}, &ts)

	if net.TxBytesPerSecond == nil || *net.TxBytesPerSecond != 2*mibBytes {
		t.Fatalf("unexpected tx rate: %v", net.TxBytesPerSecond)
	}
	if net.RxBytesPerSecond == nil || *net.RxBytesPerSecond != 4*mibBytes {
		t.Fatalf("unexpected rx rate: %v", net.RxBytesPerSecond)
	}
	if iface, ok := net.Interfaces["eth0"]; !ok || iface.RxBytesTotal == nil || *iface.RxBytesTotal != 2000 {
		t.Fatalf("unexpected eth0 interface: %+v", iface)
	}

	mon, ok := normalizeMonitor(map[string]any{
		"id":       "mon_1",
		"target":   "1.1.1.1",
		"protocol": "TCP",
		"port":     float64(443),
		"interval": float64(60),
		"enabled":  true,
		"res":      float64(12500),
		"loss1h":   float64(0.5),
		"updated":  "2026-12-09 10:00:00.000Z",
	})
	if !ok {
		t.Fatalf("expected valid monitor")
	}
	if mon.Protocol == nil || *mon.Protocol != "tcp" || mon.Port == nil || *mon.Port != 443 {
		t.Fatalf("unexpected protocol/port: %+v", mon)
	}
	if mon.ResponseMs == nil || *mon.ResponseMs != 12.5 {
		t.Fatalf("unexpected responseMs: %v", mon.ResponseMs)
	}
	if mon.UpdatedAt == nil || *mon.UpdatedAt != "2026-12-09T10:00:00.000Z" {
		t.Fatalf("unexpected updatedAt: %v", mon.UpdatedAt)
	}
}
