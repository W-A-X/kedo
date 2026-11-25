// Package httpclient builds an *http.Client from download options.
package httpclient

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"time"
)

// We'll define options locally to avoid import cycle.
type Options struct {
	Insecure        bool
	Proxy           string
	UserAgent       string
	ConnectTimeout  int
	MaxTime         int
	FollowRedirects bool
	MaxRedirects    int
}

func NewClient(o Options) *http.Client {
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout: time.Duration(o.ConnectTimeout) * time.Second,
		}).DialContext,
		TLSClientConfig: &tls.Config{InsecureSkipVerify: o.Insecure},
	}
	if o.Proxy != "" {
		if u, err := url.Parse(o.Proxy); err == nil {
			tr.Proxy = http.ProxyURL(u)
		}
	}
	if o.ConnectTimeout <= 0 {
		tr.DialContext = (&net.Dialer{Timeout: 30 * time.Second}).DialContext
	}
	client := &http.Client{Transport: tr}
	if o.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if o.MaxRedirects > 0 && len(via) >= o.MaxRedirects {
				return http.ErrUseLastResponse
			}
			// propagate auth on redirect if trusted? keep simple: copy headers
			if len(via) > 0 {
				for k, v := range via[0].Header {
					if _, ok := req.Header[k]; !ok {
						req.Header[k] = v
					}
				}
			}
			return nil
		}
	} else {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	if o.MaxTime > 0 {
		// handled by caller context maybe; store not here
	}
	return client
}

// ApplyHeaders sets common headers on req.
func ApplyHeaders(req *http.Request, userAgent, referer, cookie string, headers map[string]string) {
	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	} else if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "kedo/1.0")
	}
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
}
