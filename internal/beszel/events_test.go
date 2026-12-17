package beszel

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func floatPtr(v float64) *float64 { return &v }
func strPtr(v string) *string     { return &v }

func TestParseEventInterval(t *testing.T) {
	cases := []struct {
		raw     string
		want    time.Duration
		wantErr bool
	}{
		{"", DefaultEventInterval, false},
		{"   ", DefaultEventInterval, false},
		{"500ms", 500 * time.Millisecond, false},
		{"1s", time.Second, false},
		{"2.5s", 2500 * time.Millisecond, false},
		{"200ms", 200 * time.Millisecond, false},
		{"60s", 60 * time.Second, false},
		{"100ms", 0, true},
		{"61s", 0, true},
		{"-1s", 0, true},
		{"fast", 0, true},
	}
	for _, tc := range cases {
		got, err := ParseEventInterval(tc.raw)
		if (err != nil) != tc.wantErr {
			t.Fatalf("ParseEventInterval(%q) err=%v, wantErr=%v", tc.raw, err, tc.wantErr)
		}
		if !tc.wantErr && got != tc.want {
			t.Fatalf("ParseEventInterval(%q) = %s, want %s", tc.raw, got, tc.want)
		}
	}
}

func TestEventHubSnapshotAndPatch(t *testing.T) {
	var call atomic.Int32
	loader := func(_ context.Context) (Snapshot, error) {
		n := call.Add(1)
		cpu := 10.0
		if n >= 2 {
			cpu = 42.5
		}
		return Snapshot{
			GeneratedAt: "2026-12-09T10:00:00.000Z",
			Nodes: []Node{
				{
					ID:         "sys1",
					Name:       strPtr("Node-1"),
					Status:     "up",
					CPUPercent: floatPtr(cpu),
					Network: Network{
						Interfaces: map[string]NetworkInterface{},
					},
					Monitors: []NetworkMonitor{},
				},
			},
		}, nil
	}

	hub := NewEventHubWithOptions(loader, 25*time.Millisecond, 5*time.Second, 5*time.Minute, nil)
	defer hub.Close()

	sub, err := hub.Subscribe(context.Background())
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	defer sub.Cancel()

	// Frame 1: initial snapshot with retry
	select {
	case frame := <-sub.Events:
		if !strings.HasPrefix(frame, "retry: 3000\nevent: snapshot\n") {
			t.Fatalf("unexpected initial frame: %q", frame)
		}
		if !strings.Contains(frame, `"cpuPercent":10`) {
			t.Fatalf("expected initial cpuPercent 10, got %q", frame)
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for initial snapshot")
	}

	// Frame 2: delta patch
	select {
	case frame := <-sub.Events:
		if !strings.HasPrefix(frame, "event: patch\n") {
			t.Fatalf("expected patch frame, got %q", frame)
		}
		if !strings.Contains(frame, `"cpuPercent":42.5`) {
			t.Fatalf("expected updated cpuPercent 42.5 in patch, got %q", frame)
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for patch frame")
	}
}

func TestEventHubSubscriberLimit(t *testing.T) {
	loader := func(_ context.Context) (Snapshot, error) {
		return Snapshot{GeneratedAt: "2026-12-09T10:00:00.000Z"}, nil
	}
	hub := NewEventHubWithOptions(loader, time.Hour, time.Hour, time.Hour, nil)
	defer hub.Close()

	subs := make([]*Subscription, 0, maxSubscribers)
	defer func() {
		for _, sub := range subs {
			sub.Cancel()
		}
	}()

	for i := 0; i < maxSubscribers; i++ {
		sub, err := hub.Subscribe(context.Background())
		if err != nil {
			t.Fatalf("Subscribe %d failed: %v", i, err)
		}
		subs = append(subs, sub)
	}

	if _, err := hub.Subscribe(context.Background()); !errors.Is(err, ErrTooManySubscribers) {
		t.Fatalf("expected ErrTooManySubscribers, got %v", err)
	}
}

func TestEventHubReusesStateDuringIdleGrace(t *testing.T) {
	var calls atomic.Int32
	hub := NewEventHubWithOptions(func(context.Context) (Snapshot, error) {
		calls.Add(1)
		return Snapshot{GeneratedAt: "initial", Nodes: []Node{}}, nil
	}, time.Hour, time.Hour, time.Hour, nil)
	defer hub.Close()

	first, err := hub.Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	frame := <-first.Events
	first.Cancel()

	hub.mu.Lock()
	oldTimer := hub.idleTimer
	hub.mu.Unlock()
	second, err := hub.Subscribe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := <-second.Events; got != frame {
		t.Fatalf("reconnected snapshot differs: %q", got)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("expected one load, got %d", got)
	}
	second.Cancel()

	// A callback already in flight from the previous idle period must not
	// stop the new grace period.
	hub.stopIfIdle(oldTimer)
	hub.mu.Lock()
	newTimer := hub.idleTimer
	retained := hub.latest != nil
	hub.mu.Unlock()
	if !retained || newTimer == nil || newTimer == oldTimer {
		t.Fatal("old idle timer cleared the new idle period")
	}
	hub.stopIfIdle(newTimer)
	hub.mu.Lock()
	cleared := hub.latest == nil && hub.stopLoop == nil
	hub.mu.Unlock()
	if !cleared {
		t.Fatal("idle state was not released")
	}
}

func TestTemperatureChangesUseNestedPatchWhenSmaller(t *testing.T) {
	before := Node{
		ID:       "sys1",
		Network:  Network{Interfaces: map[string]NetworkInterface{}},
		Monitors: []NetworkMonitor{},
		TemperaturesCelsius: map[string]*float64{
			"sensor-one": floatPtr(30), "sensor-two": floatPtr(31),
			"sensor-three": floatPtr(32), "sensor-four": floatPtr(33),
		},
	}
	after := cloneNode(before)
	after.TemperaturesCelsius["sensor-one"] = floatPtr(35)
	prev, next := []Node{before}, []Node{after}
	patches, removed, orderChanged := diffSnapshots(prev, nodesToMaps(prev), next, nodesToMaps(next))
	if len(patches) != 1 || len(removed) != 0 || orderChanged {
		t.Fatalf("unexpected diff: %#v, %#v, %v", patches, removed, orderChanged)
	}
	if len(patches[0].Nested) != 1 {
		t.Fatalf("expected a nested temperature patch, got %#v", patches[0])
	}
}
