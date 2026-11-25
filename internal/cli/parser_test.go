package cli

import "testing"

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
