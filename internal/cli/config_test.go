package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigMissing(t *testing.T) {
	c, err := LoadConfig(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if c.Jobs != 0 || c.UserAgent != "" || c.Proxy != "" || c.NoColor {
		t.Fatalf("bad config: %+v", c)
	}
}

func TestLoadConfigValid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	os.WriteFile(path, []byte(`{"jobs":8,"user_agent":"ua/1","proxy":"http://p:1","headers":["X-A: b"],"no_color":true}`), 0644)
	c, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if c.Jobs != 8 || c.UserAgent != "ua/1" || c.Proxy != "http://p:1" || !c.NoColor || len(c.Headers) != 1 {
		t.Fatalf("bad config: %+v", c)
	}
}

func TestLoadConfigInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "c.json")
	os.WriteFile(path, []byte(`{not json`), 0644)
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected error")
	}
}

func TestDefaultConfigPath(t *testing.T) {
	p := DefaultConfigPath()
	if p == "" {
		t.Skip("no home")
	}
	if filepath.Base(p) != ".kedorc.json" {
		t.Fatalf("bad path: %s", p)
	}
}
