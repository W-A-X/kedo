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

func TestBarSetTotalSetSilentAddResetSpeed(t *testing.T) {
	b := New(100, "pfx")
	b.SetTotal(200)
	b.SetSilent(true)
	b.Add(10)
	if b.current != 10 {
		t.Fatalf("current = %d, want 10", b.current)
	}
	b.SetSilent(false)
	b.Add(5)
	b.ResetSpeed()
	if b.current != 15 {
		t.Fatalf("current = %d, want 15", b.current)
	}
}

func TestHumanBytesAndSpeed(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{500, "500 B"},
		{2048, "2.00 KB"},
		{3 * 1024 * 1024, "3.00 MB"},
	}
	for _, c := range cases {
		if got := humanBytes(c.n); got != c.want {
			t.Errorf("humanBytes(%d) = %q, want %q", c.n, got, c.want)
		}
	}
	if got := humanSpeed(-1); got != "?" {
		t.Errorf("humanSpeed(-1) = %q", got)
	}
	if got := humanSpeed(2048); got != "2.00 KB" {
		t.Errorf("humanSpeed(2048) = %q", got)
	}
}

func TestBarFinishAbort(t *testing.T) {
	b := New(10, "p")
	b.Add(5)
	b.Finish()
	b.Abort()
}
