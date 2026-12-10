package beszel

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestReadRealtimeLineBounded(t *testing.T) {
	t.Run("oversized line", func(t *testing.T) {
		input := strings.NewReader(strings.Repeat("x", 10000))
		reader := bufio.NewReaderSize(input, 32)
		if _, err := readRealtimeLine(reader, 100); !errors.Is(err, errRealtimeEventTooLarge) {
			t.Fatalf("expected size error, got %v", err)
		}
		if input.Len() < 9800 {
			t.Fatal("read consumed the entire oversized input")
		}
	})
	t.Run("line and eof", func(t *testing.T) {
		reader := bufio.NewReaderSize(strings.NewReader("hello\nend"), 16)
		line, err := readRealtimeLine(reader, 6)
		if line != "hello\n" || err != nil {
			t.Fatalf("got %q, %v", line, err)
		}
		line, err = readRealtimeLine(reader, 3)
		if line != "end" || !errors.Is(err, io.EOF) {
			t.Fatalf("got %q, %v", line, err)
		}
	})
}

func TestRealtimeOldIdleTimerDoesNotStopNewConnection(t *testing.T) {
	r := newRealtime(nil, nil, nil, nil)
	old := time.NewTimer(time.Hour)
	defer old.Stop()
	current := time.NewTimer(time.Hour)
	defer current.Stop()
	r.idleTimer = current
	r.running = true
	r.stopIfIdle(old)
	if !r.running || r.idleTimer != current {
		t.Fatal("old timer stopped the current connection")
	}
	r.stopIfIdle(current)
	if r.running || r.idleTimer != nil {
		t.Fatal("current timer failed to stop the connection")
	}
}
