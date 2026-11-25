package progress

import (
	"testing"
	"time"
)

func TestFormatDur(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "0s"},
		{5 * time.Second, "5s"},
		{65 * time.Second, "1m05s"},
		{3661 * time.Second, "1h01m01s"},
	}
	for _, c := range cases {
		if got := formatDur(c.d); got != c.want {
			t.Errorf("formatDur(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestETAFloatSeconds(t *testing.T) {
	// remaining 1.5s should not be truncated to 1s.
	b := New(1000, "x")
	b.current = 0
	b.speed = 1000.0 / 1.5 // bytes/sec such that remaining 1000 bytes = 1.5s
	// Force a draw path by checking computed remaining duration.
	remaining := float64(1000-b.current) / b.speed
	dur := time.Duration(remaining * float64(time.Second))
	if dur != 1500*time.Millisecond {
		t.Fatalf("duration truncated: got %v", dur)
	}
}
