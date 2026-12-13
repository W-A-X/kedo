package httpclient

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestApplyHeaders(t *testing.T) {
	req, _ := http.NewRequest("GET", "http://example.com", nil)
	ApplyHeaders(req, "ua/1.0", "http://ref", "a=b", map[string]string{"X-T": "1"})
	if req.Header.Get("User-Agent") != "ua/1.0" {
		t.Errorf("UA = %q", req.Header.Get("User-Agent"))
	}
	if req.Header.Get("Referer") != "http://ref" {
		t.Errorf("Referer = %q", req.Header.Get("Referer"))
	}
	if req.Header.Get("Cookie") != "a=b" {
		t.Errorf("Cookie = %q", req.Header.Get("Cookie"))
	}
	if req.Header.Get("X-T") != "1" {
		t.Errorf("X-T = %q", req.Header.Get("X-T"))
	}
	// default UA
	req2, _ := http.NewRequest("GET", "http://example.com", nil)
	ApplyHeaders(req2, "", "", "", nil)
	if req2.Header.Get("User-Agent") == "" {
		t.Error("default UA missing")
	}
}

func TestNewClient(t *testing.T) {
	c := NewClient(Options{})
	if c == nil {
		t.Fatal("nil client")
	}
	// proxy set
	c2 := NewClient(Options{Proxy: "http://proxy:8080"})
	if c2.Transport.(*http.Transport).Proxy == nil {
		t.Fatal("proxy not set")
	}
	// redirects disabled
	c3 := NewClient(Options{FollowRedirects: false})
	if c3.CheckRedirect == nil {
		t.Fatal("CheckRedirect should be set")
	}
}

func TestNewClientRedirectLimit(t *testing.T) {
	c := NewClient(Options{FollowRedirects: true, MaxRedirects: 1})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusFound)
	}))
	defer srv.Close()
	client := &http.Client{Transport: c.Transport, CheckRedirect: c.CheckRedirect}
	req, _ := http.NewRequest("GET", srv.URL, nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}
