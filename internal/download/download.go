// Package download implements the multi-threaded download engine.
package download

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"atomgit.com/opcode/kedo/internal/color"
	"atomgit.com/opcode/kedo/internal/fileinfo"
	"atomgit.com/opcode/kedo/internal/httpclient"
	"atomgit.com/opcode/kedo/internal/progress"
)

// bufSize is the I/O buffer used for streaming response bodies.
const bufSize = 256 * 1024

// Options configures a download.
type Options struct {
	URL              string
	Output           string
	RemoteName       bool
	RemoteHeaderName bool
	Threads          int
	Method           string
	Headers          map[string]string
	Data             string
	User             string
	Insecure         bool
	FollowRedirects  bool
	MaxRedirects     int
	Proxy            string
	UserAgent        string
	Referer          string
	Cookie           string
	CookieJar        string
	Range            string
	ContinueAt       string
	Silent           bool
	ShowError        bool
	Verbose          bool
	Head             bool
	Include          bool
	DumpHeader       string
	Fail             bool
	Compressed       bool
	Retry            int
	RetryDelay       int
	ConnectTimeout   int
	MaxTime          int
	NoBuffer         bool
	UploadFile       string
	// internal
	Stdout bool
}

func (o *Options) normalize() {
	if o.Threads <= 0 {
		o.Threads = 6
	}
	if o.Threads > 10 {
		o.Threads = 10
	}
	if o.Method == "" {
		if o.Data != "" {
			o.Method = "POST"
		} else {
			o.Method = "GET"
		}
	}
	if !o.FollowRedirects {
		// curl default follows? curl does not follow redirects by default. But for downloads often want -L.
		// Keep curl semantics: no follow unless -L. We'll set FollowRedirects only if requested by caller.
	}
	if o.MaxRedirects <= 0 {
		o.MaxRedirects = 50
	}
	if o.ConnectTimeout <= 0 {
		o.ConnectTimeout = 30
	}
}

// Result holds outcome.
type Result struct {
	Filename string
	Size     int64
	Icon     string
	TypeName string
}

// Run executes the download.
func Run(ctx context.Context, o Options) (*Result, error) {
	o.normalize()

	// -m/--max-time bounds the whole transfer via a context deadline,
	// shared by the HTTP and FTP engines.
	if o.MaxTime > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(o.MaxTime)*time.Second)
		defer cancel()
	}

	// ftp:// URLs are handled by the FTP engine.
	if strings.HasPrefix(strings.ToLower(o.URL), "ftp://") {
		return runFTP(ctx, o)
	}

	client := httpclient.NewClient(httpclient.Options{
		Insecure:        o.Insecure,
		Proxy:           o.Proxy,
		UserAgent:       o.UserAgent,
		ConnectTimeout:  o.ConnectTimeout,
		MaxTime:         o.MaxTime,
		FollowRedirects: o.FollowRedirects,
		MaxRedirects:    o.MaxRedirects,
		Compressed:      o.Compressed,
	})

	// HEAD mode
	if o.Head {
		req, _ := http.NewRequestWithContext(ctx, "HEAD", o.URL, nil)
		httpclient.ApplyHeaders(req, o.UserAgent, o.Referer, o.Cookie, o.Headers)
		if o.User != "" {
			u, p := splitUser(o.User)
			req.SetBasicAuth(u, p)
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		// print headers
		fmt.Printf("%s %s\n", color.BoldStr(resp.Proto), color.GreenStr(resp.Status))
		for k, vv := range resp.Header {
			for _, v := range vv {
				fmt.Printf("%s: %s\n", color.CyanStr(k), v)
			}
		}
		return &Result{}, nil
	}

	// Determine output filename / stdout
	toStdout := false
	if o.Output == "" && !o.RemoteName && !o.RemoteHeaderName {
		toStdout = true
		o.Stdout = true
	}

	// Resume handling
	resumeOffset := int64(0)
	if o.ContinueAt != "" {
		if o.ContinueAt == "-" {
			if o.Output != "" {
				if st, err := os.Stat(o.Output); err == nil {
					resumeOffset = st.Size()
				}
			}
		} else {
			n, err := strconv.ParseInt(o.ContinueAt, 10, 64)
			if err == nil {
				resumeOffset = n
			}
		}
	}

	// Probe. For stdout/resume/range paths we need a GET (and its body);
	// otherwise use a lightweight HEAD to fetch metadata without downloading
	// the body, falling back to GET if the server rejects HEAD.
	var resp *http.Response
	if toStdout || resumeOffset > 0 || o.Range != "" {
		req, rerr := http.NewRequestWithContext(ctx, "GET", o.URL, nil)
		if rerr != nil {
			return nil, rerr
		}
		httpclient.ApplyHeaders(req, o.UserAgent, o.Referer, o.Cookie, o.Headers)
		if o.User != "" {
			u, p := splitUser(o.User)
			req.SetBasicAuth(u, p)
		}
		if resumeOffset > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", resumeOffset))
		} else if o.Range != "" {
			req.Header.Set("Range", normalizeRange(o.Range))
		}
		if o.Compressed {
			req.Header.Set("Accept-Encoding", "gzip, deflate, br")
		}
		r, rerr := client.Do(req)
		if rerr != nil {
			return nil, rerr
		}
		resp = r
	} else {
		req, rerr := http.NewRequestWithContext(ctx, "HEAD", o.URL, nil)
		if rerr != nil {
			return nil, rerr
		}
		httpclient.ApplyHeaders(req, o.UserAgent, o.Referer, o.Cookie, o.Headers)
		if o.User != "" {
			u, p := splitUser(o.User)
			req.SetBasicAuth(u, p)
		}
		if o.Compressed {
			req.Header.Set("Accept-Encoding", "gzip, deflate, br")
		}
		r, rerr := client.Do(req)
		if rerr != nil || r == nil || r.StatusCode >= 400 {
			if r != nil {
				r.Body.Close()
			}
			// Fallback to GET.
			greq, gerr := http.NewRequestWithContext(ctx, "GET", o.URL, nil)
			if gerr != nil {
				return nil, gerr
			}
			httpclient.ApplyHeaders(greq, o.UserAgent, o.Referer, o.Cookie, o.Headers)
			if o.User != "" {
				u, p := splitUser(o.User)
				greq.SetBasicAuth(u, p)
			}
			if o.Compressed {
				greq.Header.Set("Accept-Encoding", "gzip, deflate, br")
			}
			gr, gerr := client.Do(greq)
			if gerr != nil {
				return nil, gerr
			}
			resp = gr
		} else {
			resp = r
		}
	}
	if o.Fail && resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}

	// filename resolution
	filename := o.Output
	if filename == "" {
		if o.RemoteName || o.RemoteHeaderName {
			filename = filenameFromResponse(resp, o.URL)
		}
	}
	if filename == "" && !toStdout {
		filename = filenameFromURL(o.URL)
	}
	if filename == "" {
		toStdout = true
		o.Stdout = true
	}

	// Content info
	total := resp.ContentLength
	// For an explicit byte range (-r), the response covers only that range,
	// so the progress total must be the range length, not the whole file.
	// For resume (-C), the 206 covers the remainder up to the full size, so
	// resolve the full size from Content-Range to keep overall progress.
	if resp.StatusCode == 206 && o.Range == "" {
		if cr := resp.Header.Get("Content-Range"); cr != "" {
			if idx := strings.LastIndex(cr, "/"); idx >= 0 {
				if t, err := strconv.ParseInt(strings.TrimSpace(cr[idx+1:]), 10, 64); err == nil && t > 0 {
					total = t
				}
			}
		}
	}
	contentType := resp.Header.Get("Content-Type")

	// If stdout, stream single
	if toStdout {
		defer resp.Body.Close()
		// include headers?
		if o.Include {
			// print response headers to stdout? curl prints to stdout before body
			var hdr strings.Builder
			hdr.WriteString(resp.Proto + " " + resp.Status + "\r\n")
			for k, vv := range resp.Header {
				for _, v := range vv {
					hdr.WriteString(k + ": " + v + "\r\n")
				}
			}
			hdr.WriteString("\r\n")
			os.Stdout.WriteString(hdr.String())
		}
		if o.DumpHeader != "" {
			dumpHeaders(o.DumpHeader, resp)
		}
		buf := make([]byte, bufSize)
		_, err := io.CopyBuffer(os.Stdout, resp.Body, buf)
		return &Result{Filename: "", Size: total, Icon: "", TypeName: ""}, err
	}

	// File download
	fi := fileinfo.IconFor(filename, contentType)

	if !o.Silent {
		fmt.Fprintf(os.Stderr, "%s %s %s\n", color.BoldStr("Downloading"), fi.Icon, color.CyanStr(filename))
		if contentType != "" {
			fmt.Fprintf(os.Stderr, "  %s %s\n", color.DimStr("Type:"), fi.TypeName)
		}
	}

	// Dump header
	if o.DumpHeader != "" {
		dumpHeaders(o.DumpHeader, resp)
	}

	// Decide multi-thread
	supportsRange := strings.Contains(strings.ToLower(resp.Header.Get("Accept-Ranges")), "bytes") || resp.StatusCode == 206
	// close probe body if we will re-request
	resp.Body.Close()

	// If resume or range specified, force single stream append
	single := false
	if resumeOffset > 0 || o.Range != "" {
		single = true
	}
	if !supportsRange {
		single = true
	}
	if o.Threads <= 1 {
		single = true
	}
	if total <= 0 {
		single = true
	}

	if single {
		return downloadSingle(ctx, client, o, filename, fi, total, contentType, resumeOffset)
	}
	return downloadMulti(ctx, client, o, filename, fi, total, contentType)
}

func downloadSingle(ctx context.Context, client *http.Client, o Options, filename string, fi fileinfo.Info, total int64, contentType string, resumeOffset int64) (*Result, error) {
	req, err := http.NewRequestWithContext(ctx, o.Method, o.URL, nil)
	if err != nil {
		return nil, err
	}
	httpclient.ApplyHeaders(req, o.UserAgent, o.Referer, o.Cookie, o.Headers)
	if o.User != "" {
		u, p := splitUser(o.User)
		req.SetBasicAuth(u, p)
	}
	if resumeOffset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", resumeOffset))
	} else if o.Range != "" {
		req.Header.Set("Range", normalizeRange(o.Range))
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if o.Fail && resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %s", resp.Status)
	}

	// If the server does not honour Range (returns 200 instead of 206),
	// or signals the range is unsatisfiable (416, already complete), adjust.
	if resumeOffset > 0 {
		if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
			// Already fully downloaded.
			return &Result{Filename: filename, Size: resumeOffset}, nil
		}
		if resp.StatusCode != http.StatusPartialContent {
			// Server ignored Range: restart from scratch.
			resumeOffset = 0
		}
	}

	// open file
	flags := os.O_CREATE | os.O_WRONLY
	if resumeOffset > 0 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(filename, flags, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if resumeOffset > 0 {
		// seek to resume point (O_APPEND alone is not portable enough)
		if _, serr := f.Seek(resumeOffset, io.SeekStart); serr != nil {
			return nil, serr
		}
		// truncate any trailing partial bytes beyond resume point
		if err := f.Truncate(resumeOffset); err != nil {
			return nil, err
		}
	}

	bar := progress.New(total, fi.Icon+" "+filepath.Base(filename))
	bar.SetSilent(o.Silent)
	if resumeOffset > 0 {
		bar.Add(resumeOffset)
		bar.ResetSpeed()
	}

	buf := make([]byte, bufSize)
	written := resumeOffset
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			wn, werr := f.Write(buf[:n])
			if werr != nil {
				return nil, werr
			}
			written += int64(wn)
			bar.Add(int64(wn))
		}
		if rerr != nil {
			if rerr == io.EOF {
				break
			}
			return nil, rerr
		}
	}
	bar.Finish()
	if !o.Silent {
		fmt.Fprintf(os.Stderr, "%s %s (%s)\n", color.Ok("✔"), filename, humanSize(written))
	}
	return &Result{Filename: filename, Size: written, Icon: fi.Icon, TypeName: fi.TypeName}, nil
}

// chunk is an inclusive byte range [start, end].
type chunk struct{ start, end int64 }

// computeChunks splits the byte range [0, total) into at most n inclusive
// chunks. The chunk count is capped at total so every chunk covers at least
// one byte and no empty Range request is produced when total < n. The
// remainder is spread one byte at a time across the earlier chunks, so chunk
// sizes differ by at most one and the ranges stay contiguous.
func computeChunks(total int64, n int) []chunk {
	if total <= 0 {
		return nil
	}
	if n < 1 {
		n = 1
	}
	if int64(n) > total {
		n = int(total)
	}
	base := total / int64(n)
	rem := total % int64(n)
	chunks := make([]chunk, 0, n)
	start := int64(0)
	for i := 0; i < n; i++ {
		size := base
		if int64(i) < rem {
			size++
		}
		chunks = append(chunks, chunk{start: start, end: start + size - 1})
		start += size
	}
	return chunks
}

func downloadMulti(ctx context.Context, client *http.Client, o Options, filename string, fi fileinfo.Info, total int64, contentType string) (*Result, error) {
	// pre-create/truncate file
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return nil, err
	}
	f.Close()

	bar := progress.New(total, fi.Icon+" "+filepath.Base(filename))
	bar.SetSilent(o.Silent)

	threads := o.Threads
	if threads > 10 {
		threads = 10
	}
	if threads < 1 {
		threads = 1
	}

	// compute chunks (capped so every chunk covers at least 1 byte)
	chunks := computeChunks(total, threads)

	var wg sync.WaitGroup
	errs := make(chan error, len(chunks))
	for _, c := range chunks {
		wg.Add(1)
		go func(c chunk) {
			defer wg.Done()
			if err := downloadChunk(ctx, client, o, filename, c.start, c.end, bar); err != nil {
				errs <- err
			}
		}(c)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		if e != nil {
			bar.Abort()
			return nil, e
		}
	}
	bar.Finish()
	if !o.Silent {
		fmt.Fprintf(os.Stderr, "%s %s (%s)\n", color.Ok("✔"), filename, humanSize(total))
	}
	return &Result{Filename: filename, Size: total, Icon: fi.Icon, TypeName: fi.TypeName}, nil
}

func downloadChunk(ctx context.Context, client *http.Client, o Options, filename string, start, end int64, bar *progress.Bar) error {
	// retry loop
	attempts := o.Retry
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for a := 0; a < attempts; a++ {
		if a > 0 {
			time.Sleep(time.Duration(o.RetryDelay) * time.Second)
		}
		got, err := downloadChunkOnce(ctx, client, o, filename, start, end, bar)
		if err == nil {
			return nil
		}
		// Roll back the partial progress of the failed attempt so the
		// retry, which restarts the chunk from its beginning, does not
		// double-count those bytes.
		if got > 0 {
			bar.Add(-got)
		}
		lastErr = err
	}
	return lastErr
}

func downloadChunkOnce(ctx context.Context, client *http.Client, o Options, filename string, start, end int64, bar *progress.Bar) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", o.URL, nil)
	if err != nil {
		return 0, err
	}
	httpclient.ApplyHeaders(req, o.UserAgent, o.Referer, o.Cookie, o.Headers)
	if o.User != "" {
		u, p := splitUser(o.User)
		req.SetBasicAuth(u, p)
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 206 && resp.StatusCode != 200 {
		return 0, fmt.Errorf("HTTP %s", resp.Status)
	}

	f, err := os.OpenFile(filename, os.O_WRONLY, 0644)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	buf := make([]byte, bufSize)
	pos := start
	var got int64
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			// write at pos
			wn, werr := f.WriteAt(buf[:n], pos)
			if werr != nil {
				return got, werr
			}
			pos += int64(wn)
			got += int64(wn)
			bar.Add(int64(wn))
		}
		if rerr != nil {
			if rerr == io.EOF {
				break
			}
			return got, rerr
		}
	}
	return got, nil
}

// helpers
func splitUser(s string) (string, string) {
	if i := strings.Index(s, ":"); i >= 0 {
		return s[:i], s[i+1:]
	}
	return s, ""
}

func filenameFromURL(u string) string {
	pu, err := url.Parse(u)
	if err != nil {
		return "download"
	}
	base := path.Base(pu.Path)
	if base == "" || base == "/" || base == "." {
		return "download"
	}
	return base
}

func filenameFromResponse(resp *http.Response, u string) string {
	cd := resp.Header.Get("Content-Disposition")
	if cd != "" {
		// parse filename
		for _, part := range strings.Split(cd, ";") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(strings.ToLower(part), "filename=") {
				v := strings.TrimPrefix(part, "filename=")
				// handle filename*=
				v = strings.Trim(v, "\"")
				if v != "" {
					return filepath.Base(v)
				}
			}
			if strings.HasPrefix(strings.ToLower(part), "filename*=") {
				v := strings.TrimPrefix(part, "filename*=")
				// encoding'lang'value
				if idx := strings.Index(v, "''"); idx >= 0 {
					v = v[idx+2:]
				}
				v = strings.Trim(v, "\"")
				if v != "" {
					return filepath.Base(v)
				}
			}
		}
	}
	return filenameFromURL(u)
}

func normalizeRange(r string) string {
	r = strings.TrimSpace(r)
	if !strings.HasPrefix(strings.ToLower(r), "bytes=") {
		r = "bytes=" + r
	}
	return r
}

func dumpHeaders(path string, resp *http.Response) {
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", resp.Proto, resp.Status)
	for k, vv := range resp.Header {
		for _, v := range vv {
			fmt.Fprintf(f, "%s: %s\n", k, v)
		}
	}
	fmt.Fprintln(f)
}

func humanSize(n int64) string {
	// reuse progress? just format
	units := []string{"B", "KB", "MB", "GB", "TB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d %s", n, units[i])
	}
	return fmt.Sprintf("%.2f %s", f, units[i])
}
