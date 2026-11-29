// Package progress provides a thread-safe terminal progress bar.
package progress

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"atomgit.com/opcode/kedo/internal/color"
)

// Bar is a progress bar.
type Bar struct {
	mu         sync.Mutex
	total      int64
	current    int64
	width      int
	start      time.Time
	lastDraw   time.Time
	out        io.Writer
	prefix     string
	done       bool
	silent     bool
	speed      float64 // bytes/sec EMA
	speedBytes int64   // bytes accounted at last speed sample
	speedTime  time.Time
}

func New(total int64, prefix string) *Bar {
	now := time.Now()
	return &Bar{
		total:     total,
		width:     30,
		start:     now,
		speedTime: now,
		out:       os.Stderr,
		prefix:    prefix,
	}
}

func (b *Bar) SetTotal(t int64) {
	b.mu.Lock()
	b.total = t
	b.mu.Unlock()
}

func (b *Bar) SetSilent(v bool) {
	b.mu.Lock()
	b.silent = v
	b.mu.Unlock()
}

func (b *Bar) Add(n int64) {
	b.mu.Lock()
	if b.silent {
		b.current += n
		b.mu.Unlock()
		return
	}
	b.current += n
	now := time.Now()
	// Sample speed at most roughly every 200ms using cumulative bytes so
	// concurrent goroutines and tiny per-call deltas cannot skew the EMA.
	if dt := now.Sub(b.speedTime).Seconds(); dt >= 0.2 {
		if delta := b.current - b.speedBytes; delta > 0 && dt > 0 {
			inst := float64(delta) / dt
			if b.speed == 0 {
				b.speed = inst
			} else {
				b.speed = b.speed*0.7 + inst*0.3
			}
		}
		b.speedBytes = b.current
		b.speedTime = now
	}
	b.mu.Unlock()
	b.draw(false)
}

// ResetSpeed re-baselines the speed sampler without changing current progress.
// Useful after seeding the bar with already-downloaded bytes (resume) so the
// resumed amount is not mistaken for fresh throughput.
func (b *Bar) ResetSpeed() {
	b.mu.Lock()
	b.speedBytes = b.current
	b.speedTime = time.Now()
	b.mu.Unlock()
}

func (b *Bar) draw(final bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.silent {
		return
	}
	now := time.Now()
	if !final && now.Sub(b.lastDraw) < 100*time.Millisecond {
		return
	}
	b.lastDraw = now

	total := b.total
	cur := b.current
	var pct float64
	if total > 0 {
		pct = float64(cur) / float64(total) * 100
		if pct > 100 {
			pct = 100
		}
	}

	filled := 0
	if total > 0 {
		filled = int(float64(b.width) * float64(cur) / float64(total))
		if filled > b.width {
			filled = b.width
		}
	}
	bar := stringsRepeat("█", filled) + stringsRepeat("░", b.width-filled)

	speed := b.speed
	eta := ""
	if speed > 0 && total > 0 && cur < total {
		remaining := float64(total-cur) / speed
		eta = fmt.Sprintf(" ETA %s", formatDur(time.Duration(remaining*float64(time.Second))))
	}

	line := fmt.Sprintf("\r\033[2K%s %s %6.2f%%  %s / %s  %s/s%s   ",
		b.prefix,
		color.CyanStr(bar),
		pct,
		humanBytes(cur),
		humanBytes(total),
		humanSpeed(speed),
		eta,
	)
	fmt.Fprint(b.out, line)
	if final {
		fmt.Fprintln(b.out)
		b.done = true
	}
}

func (b *Bar) Finish() { b.draw(true) }

func (b *Bar) Abort() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.silent {
		return
	}
	fmt.Fprintln(b.out)
}

func stringsRepeat(s string, n int) string {
	if n < 0 {
		n = 0
	}
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}

func humanBytes(n int64) string {
	if n < 0 {
		return "?"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d %s", n, units[i])
	}
	return fmt.Sprintf("%.2f %s", f, units[i])
}

func humanSpeed(f float64) string {
	if f < 0 {
		return "?"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%.0f %s", f, units[i])
	}
	return fmt.Sprintf("%.2f %s", f, units[i])
}

func formatDur(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second
	if h > 0 {
		return fmt.Sprintf("%dh%02dm%02ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm%02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}
