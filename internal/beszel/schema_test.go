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
