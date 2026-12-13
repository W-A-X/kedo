package download

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSplitUser(t *testing.T) {
	u, p := splitUser("user:pass")
	if u != "user" || p != "pass" {
		t.Fatalf("got %q %q", u, p)
	}
	u, p = splitUser("user")
	if u != "user" || p != "" {
		t.Fatalf("got %q %q", u, p)
	}
}

func TestFilenameFromURL(t *testing.T) {
	cases := map[string]string{
		"http://x/a/b/file.zip": "file.zip",
		"http://x/":             "download",
		"ftp://host/dir/":      "dir",
	}
	for in, want := range cases {
		if got := filenameFromURL(in); got != want {
			t.Errorf("filenameFromURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeRange(t *testing.T) {
	cases := map[string]string{
		"bytes=0-":   "bytes=0-",
		"0-":         "bytes=0-",
		" bytes=5-9 ": "bytes=5-9",
	}
	for in, want := range cases {
		if got := normalizeRange(in); got != want {
			t.Errorf("normalizeRange(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFilenameFromResponseCD(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="a.zip"`)
	}))
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if got := filenameFromResponse(resp, srv.URL); got != "a.zip" {
		t.Fatalf("got %q, want a.zip", got)
	}
}
