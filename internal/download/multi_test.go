package download

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadMultiRange(t *testing.T) {
	content := make([]byte, 1000)
	for i := range content {
		content[i] = byte('a' + i%26)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		rng := r.Header.Get("Range")
		if rng == "" {
			w.Write(content)
			return
		}
		// parse "bytes=start-end"
		var start, end int64
		fmt.Sscanf(rng, "bytes=%d-%d", &start, &end)
		w.WriteHeader(http.StatusPartialContent)
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, len(content)))
		w.Write(content[start : end+1])
	}))
	defer srv.Close()
	out := filepath.Join(t.TempDir(), "f.bin")
	res, err := Run(context.Background(), Options{URL: srv.URL, Output: out, Threads: 4, Silent: true})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if len(b) != len(content) {
		t.Fatalf("size = %d, want %d", len(b), len(content))
	}
	for i := range content {
		if b[i] != content[i] {
			t.Fatalf("mismatch at %d", i)
		}
	}
	if res == nil || res.Size != int64(len(content)) {
		t.Fatalf("bad result: %+v", res)
	}
}

func TestDumpHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Test", "v")
		w.WriteHeader(200)
	}))
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	path := filepath.Join(t.TempDir(), "h.txt")
	dumpHeaders(path, resp)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) == 0 {
		t.Fatal("empty dump")
	}
}
