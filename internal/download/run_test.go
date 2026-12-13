package download

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRunDownloadFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write([]byte("hello kedo"))
	}))
	defer srv.Close()
	out := filepath.Join(t.TempDir(), "f.bin")
	res, err := Run(context.Background(), Options{URL: srv.URL, Output: out, Threads: 2})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(out)
	if string(b) != "hello kedo" {
		t.Fatalf("content = %q", b)
	}
	if res == nil || res.Size != int64(len(b)) {
		t.Fatalf("bad result: %+v", res)
	}
}

