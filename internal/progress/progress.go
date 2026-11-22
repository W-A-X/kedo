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
	mu       sync.Mutex
	total    int64
	current  int64
	width    int
	start    time.Time
	lastDraw time.Time
	out      io.Writer
	prefix   string
	done     bool
	speed    float64 // bytes/sec EMA
	lastBytes int64
	lastTime  time.Time
}

func New(total int64, prefix string) *Bar {
	return &Bar{
		total:    total,
		width:    30,
		start:    time.Now(),
		lastTime: time.Now(),
		out:      os.Stderr,
		prefix:   prefix,
	}
}

func (b *Bar) SetTotal(t int64) {
	b.mu.Lock()
	b.total = t
	b.mu.Unlock()
}

func (b *Bar) Add(n int64) {
	b.mu.Lock()
	b.current += n
	now := time.Now()
	dt := now.Sub(b.lastTime).Seconds()
	if dt > 0 {
		inst := float64(n) / dt
		if b.speed == 0 {
			b.speed = inst
		} else {
			b.speed = b.speed*0.7 + inst*0.3
		}
	}
	b.lastBytes += n
	b.lastTime = now
	b.mu.Unlock()
	b.draw(false)
}

func (b *Bar) draw(final bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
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

	// speed
	speed := b.speed
	eta := ""
	if speed > 0 && total > 0 && cur < total {
		remaining := float64(total-cur) / speed
		eta = fmt.Sprintf(" ETA %s", formatDur(time.Duration(remaining)*time.Second))
	}

	line := fmt.Sprintf("\r%s %s %6.2f%%  %s / %s  %s/s%s   ",
		b.prefix,
		color.CyanStr(bar),
		pct,
		humanBytes(cur),
		humanBytes(total),
		humanBytes(int64(speed)),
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
