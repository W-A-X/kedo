// Package color provides lightweight ANSI colored output helpers.
package color

import (
	"fmt"
	"os"
	"strings"
)

// ANSI color codes.
const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Dim    = "\033[2m"
	Italic = "\033[3m"
	Under  = "\033[4m"

	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"

	BrightBlack   = "\033[90m"
	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
	BrightWhite   = "\033[97m"
)

var enabled = true

func init() {
	// Disable color if NO_COLOR set or not a tty.
	if os.Getenv("NO_COLOR") != "" {
		enabled = false
		return
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return
	}
	if (fi.Mode() & os.ModeCharDevice) == 0 {
		// stdout not a tty; but allow FORCE_COLOR
		if os.Getenv("FORCE_COLOR") == "" {
			enabled = false
		}
	}
}

func Enabled() bool { return enabled }

func SetEnabled(v bool) { enabled = v }

func wrap(code, s string) string {
	if !enabled {
		return s
	}
	return code + s + Reset
}

func RedStr(s string) string     { return wrap(Red, s) }
func GreenStr(s string) string   { return wrap(Green, s) }
func YellowStr(s string) string  { return wrap(Yellow, s) }
func BlueStr(s string) string    { return wrap(Blue, s) }
func CyanStr(s string) string    { return wrap(Cyan, s) }
func MagentaStr(s string) string { return wrap(Magenta, s) }
func WhiteStr(s string) string   { return wrap(White, s) }
func DimStr(s string) string     { return wrap(Dim, s) }
func BoldStr(s string) string    { return wrap(Bold, s) }

func Sprintf(format string, args ...interface{}) string {
	return fmt.Sprintf(format, args...)
}

// Colorize applies a color code to formatted text.
func Colorize(code, format string, args ...interface{}) string {
	return wrap(code, fmt.Sprintf(format, args...))
}

// Banner returns a styled banner line.
func Banner(s string) string {
	return wrap(Bold+BrightCyan, s)
}

// Err returns styled error prefix.
func Err(s string) string  { return wrap(Bold+Red, s) }
func Warn(s string) string { return wrap(Bold+Yellow, s) }
func Info(s string) string { return wrap(Bold+Blue, s) }
func Ok(s string) string   { return wrap(Bold+Green, s) }

// Strip removes ANSI codes (best-effort).
func Strip(s string) string {
	// simple state machine
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			if j < len(s) {
				j++
			}
			i = j
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
