package color

import (
	"os"
	"testing"
)

func TestSetEnabledAndWrap(t *testing.T) {
	orig := enabled
	defer func() { enabled = orig }()
	SetEnabled(true)
	if Enabled() != true {
		t.Fatal("enabled = false")
	}
	s := RedStr("x")
	if s == "x" {
		t.Fatal("expected ANSI wrapping when enabled")
	}
	SetEnabled(false)
	if got := RedStr("x"); got != "x" {
		t.Fatalf("got %q, want x", got)
	}
}

func TestStrip(t *testing.T) {
	in := RedStr("hello")
	out := Strip(in)
	if out != "hello" {
		t.Fatalf("Strip(%q) = %q", in, out)
	}
}

func TestSprintfAndColorize(t *testing.T) {
	orig := enabled
	defer func() { enabled = orig }()
	SetEnabled(true)
	if got := Sprintf("%s-%d", "a", 1); got != "a-1" {
		t.Fatalf("Sprintf = %q", got)
	}
	SetEnabled(false)
	if got := Sprintf("%s-%d", "a", 1); got != "a-1" {
		t.Fatalf("Sprintf = %q", got)
	}
	if got := Colorize(Red, "x=%s", "1"); got != "x=1" {
		t.Fatalf("Colorize = %q", got)
	}
}

func TestNoColorEnv(t *testing.T) {
	if os.Getenv("NO_COLOR") == "" {
		t.Log("NO_COLOR not set; init() behavior not exercised")
	}
}

func TestColorHelpers(t *testing.T) {
	orig := enabled
	defer func() { enabled = orig }()
	SetEnabled(true)
	RedStr("x")
	BlueStr("x")
	GreenStr("x")
	YellowStr("x")
	CyanStr("x")
	MagentaStr("x")
	WhiteStr("x")
	DimStr("x")
	BoldStr("x")
	Err("x")
	Warn("x")
	Info("x")
	Ok("x")
	Banner("x")
	SetEnabled(false)
	// all helpers should return plain text when disabled
	if got := GreenStr("g"); got != "g" {
		t.Fatalf("GreenStr disabled = %q", got)
	}
	if got := Banner("b"); got != "b" {
		t.Fatalf("Banner disabled = %q", got)
	}
	if got := Ok("ok"); got != "ok" {
		t.Fatalf("Ok disabled = %q", got)
	}
	if got := Strip("\x1b[31mred\x1b[0m"); got != "red" {
		t.Fatalf("Strip = %q", got)
	}
}
