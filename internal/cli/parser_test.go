package cli

import (
	"testing"

	"atomgit.com/opcode/kedo/internal/download"
)

func TestParseContinueAtInCluster(t *testing.T) {
	cases := []struct {
		name       string
		args       []string
		wantURLs   []string
		wantCont   string
		wantFollow bool
		wantFail   bool
	}{
		{
			name:       "cluster -fLC followed by URL",
			args:       []string{"-fLC", "https://example.com/f.dmg"},
			wantURLs:   []string{"https://example.com/f.dmg"},
			wantCont:   "-",
			wantFollow: true,
			wantFail:   true,
		},
		{
			name:     "cluster -C- with attached value",
			args:     []string{"-C-", "https://example.com/f"},
			wantURLs: []string{"https://example.com/f"},
			wantCont: "-",
		},
		{
			name:     "plain URL untouched",
			args:     []string{"https://example.com/f"},
			wantURLs: []string{"https://example.com/f"},
			wantCont: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, err := Parse(c.args)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if len(p.URLs) != len(c.wantURLs) {
				t.Fatalf("URLs = %v, want %v", p.URLs, c.wantURLs)
			}
			for i, u := range c.wantURLs {
				if p.URLs[i] != u {
					t.Fatalf("URLs = %v, want %v", p.URLs, c.wantURLs)
				}
			}
			if p.Opts.ContinueAt != c.wantCont {
				t.Fatalf("ContinueAt = %q, want %q", p.Opts.ContinueAt, c.wantCont)
			}
			if c.wantFollow && !p.Opts.FollowRedirects {
				t.Fatal("FollowRedirects = false, want true")
			}
			if c.wantFail && !p.Opts.Fail {
				t.Fatal("Fail = false, want true")
			}
		})
	}
}

func TestParseJobsEnv(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		kedoJobs  string
		kedoThred string
		want      int
	}{
		{"default", []string{"http://x/f"}, "", "", 6},
		{"kedo_jobs", []string{"http://x/f"}, "8", "", 8},
		{"kedo_jobs capped", []string{"http://x/f"}, "99", "", 10},
		{"kedo_jobs invalid", []string{"http://x/f"}, "abc", "", 6},
		{"kedo_jobs wins over legacy", []string{"http://x/f"}, "8", "4", 8},
		{"legacy only", []string{"http://x/f"}, "", "4", 4},
		{"flag overrides env", []string{"--jobs", "3", "http://x/f"}, "8", "", 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.kedoJobs != "" {
				t.Setenv("KEDO_JOBS", c.kedoJobs)
			}
			if c.kedoThred != "" {
				t.Setenv("KEDO_THREADS", c.kedoThred)
			}
			p, err := Parse(c.args)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if p.Opts.Threads != c.want {
				t.Fatalf("Threads = %d, want %d", p.Opts.Threads, c.want)
			}
		})
	}
}

func TestParseBoolFlags(t *testing.T) {
	for _, args := range [][]string{
		{"-f"},
		{"-s"},
		{"-S"},
		{"-v"},
		{"-k"},
		{"-O"},
		{"-J"},
		{"-I"},
		{"-N"},
		{"-G"},
		{"-h"},
		{"-V"},
	} {
		if _, err := Parse(args); err != nil {
			t.Fatalf("Parse(%v) err: %v", args, err)
		}
	}
	p, err := Parse([]string{"-f", "-s", "-S", "-v", "-k", "-O", "-J", "-I", "-N", "-G"})
	if err != nil {
		t.Fatal(err)
	}
	if !p.Opts.Fail || !p.Opts.Silent || !p.Opts.ShowError || !p.Opts.Verbose || !p.Opts.Insecure || !p.Opts.RemoteName || !p.Opts.RemoteHeaderName || !p.Opts.Head || !p.Opts.NoBuffer || p.Opts.Method != "GET" {
		t.Fatalf("bool flags not applied: %+v", p.Opts)
	}
}

func TestParseLongBoolFlags(t *testing.T) {
	p, err := Parse([]string{"--no-color", "--compressed", "--insecure", "--fail", "--silent", "--verbose", "--include", "--dump-header=x", "--head", "--jobs", "4", "http://x"})
	if err != nil {
		t.Fatal(err)
	}
	if !p.NoColor || !p.Opts.Compressed || !p.Opts.Insecure || !p.Opts.Fail || !p.Opts.Silent || !p.Opts.Verbose || !p.Opts.Include || !p.Opts.Head || p.Opts.Threads != 4 {
		t.Fatalf("long bool flags not applied: %+v %+v", p.Opts, p)
	}
	if p.Opts.DumpHeader != "x" {
		t.Fatalf("dump-header = %q", p.Opts.DumpHeader)
	}
}

func TestApplyLongUnknownAndDefaults(t *testing.T) {
	p := &Parsed{Opts: download.Options{Headers: map[string]string{}}}
	// unknown long option should be ignored without error
	if err := applyLong(p, "totally-unknown", "", &[]string{}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}
