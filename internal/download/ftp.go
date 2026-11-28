// ftp.go integrates the minimal FTP client into the download engine:
// ftp:// URLs route to single- or multi-threaded FTP downloads built on
// REST resumption, with the same progress bar and options as HTTP.
package download

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"atomgit.com/opcode/kedo/internal/color"
	"atomgit.com/opcode/kedo/internal/fileinfo"
	"atomgit.com/opcode/kedo/internal/ftp"
	"atomgit.com/opcode/kedo/internal/progress"
)

// ftpTarget holds parsed ftp:// URL details.
type ftpTarget struct {
	host    string
	port    int
	user    string
	pass    string
	path    string
	timeout time.Duration
}

// runFTP executes an FTP download.
func runFTP(ctx context.Context, o Options) (*Result, error) {
	u, err := url.Parse(o.URL)
	if err != nil {
		return nil, fmt.Errorf("ftp: invalid URL %q", o.URL)
	}
	host := u.Hostname()
	if host == "" {
		return nil, fmt.Errorf("ftp: missing host in %q", o.URL)
	}
	port := 21
	if p := u.Port(); p != "" {
		if port, err = strconv.Atoi(p); err != nil {
			return nil, fmt.Errorf("ftp: invalid port %q", p)
		}
	}
	path := u.Path
	if path == "" || path == "/" {
		return nil, fmt.Errorf("ftp: URL has no file path")
	}
	user, pass := "", ""
	if o.User != "" {
		user, pass = splitUser(o.User)
	} else if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
	}
	t := ftpTarget{
		host:    host,
		port:    port,
		user:    user,
		pass:    pass,
		path:    path,
		timeout: time.Duration(o.ConnectTimeout) * time.Second,
	}

	if o.Head {
		return nil, fmt.Errorf("ftp: HEAD is not supported for FTP URLs")
	}

	conn, err := ftp.Dial(ctx, t.host, t.port, t.user, t.pass, t.timeout)
	if err != nil {
		return nil, err
	}
	defer conn.Quit()

	// File size; unknown if the server lacks SIZE.
	size := int64(-1)
	if s, serr := conn.Size(path); serr == nil && s >= 0 {
		size = s
	}
	restOK := conn.SupportsRest()

	// Resume offset (-C), same semantics as the HTTP path.
	resumeOffset := int64(0)
	if o.ContinueAt != "" {
		if o.ContinueAt == "-" {
			if o.Output != "" {
				if st, serr := os.Stat(o.Output); serr == nil {
					resumeOffset = st.Size()
				}
			}
		} else if n, perr := strconv.ParseInt(o.ContinueAt, 10, 64); perr == nil {
			resumeOffset = n
		}
	}

	// Range (-r): FTP can only start at an offset, with an optional
	// client-side byte limit.
	var rangeLimit int64 = -1
	if o.Range != "" {
		start, limit, ok := parseFtpRange(o.Range, size)
		if !ok {
			return nil, fmt.Errorf("ftp: unsupported range %q", o.Range)
		}
		resumeOffset = start
		rangeLimit = limit
	}

	if resumeOffset > 0 && !restOK {
		return nil, fmt.Errorf("ftp: server does not support REST (resume)")
	}

	toStdout := o.Output == "" && !o.RemoteName && !o.RemoteHeaderName
	filename := ""
	if !toStdout {
		filename = o.Output
		if filename == "" {
			filename = filenameFromURL(o.URL)
		}
	}

	displayName := filename
	if displayName == "" {
		displayName = filenameFromURL(o.URL)
	}
	fi := fileinfo.IconFor(displayName, "")

	if !o.Silent {
		fmt.Fprintf(os.Stderr, "%s %s %s\n", color.BoldStr("Downloading"), fi.Icon, color.CyanStr(displayName))
		if size > 0 {
			fmt.Fprintf(os.Stderr, "  %s %s (%s)\n", color.DimStr("Type:"), fi.TypeName, humanSize(size))
		} else {
			fmt.Fprintf(os.Stderr, "  %s %s\n", color.DimStr("Type:"), fi.TypeName)
		}
	}

	if toStdout {
		r, finish, rerr := conn.Retr(ctx, path, resumeOffset, t.timeout)
		if rerr != nil {
			return nil, rerr
		}
		if rangeLimit >= 0 {
			r = io.LimitReader(r, rangeLimit)
		}
		buf := make([]byte, bufSize)
		n, cerr := io.CopyBuffer(os.Stdout, r, buf)
		ferr := finish()
		if cerr != nil {
			return nil, cerr
		}
		if ferr != nil && !(rangeLimit >= 0 && n >= rangeLimit) {
			return nil, ferr
		}
		return &Result{Size: n + resumeOffset}, nil
	}

	// Multi-threaded only when the server supports REST and size is known.
	single := resumeOffset > 0 || o.Range != "" || o.Threads <= 1 || size <= 0 || !restOK
	if single {
		// -C resume appends to the existing file; -r range writes fresh.
		return downloadFTPSingle(ctx, o, conn, t, filename, fi, size, resumeOffset, rangeLimit, o.Range == "")
	}
	return downloadFTPMulti(ctx, o, t, filename, fi, size)
}

func downloadFTPSingle(ctx context.Context, o Options, conn *ftp.Conn, t ftpTarget, filename string, fi fileinfo.Info, size, offset, limit int64, appendMode bool) (*Result, error) {
	r, finish, err := conn.Retr(ctx, t.path, offset, t.timeout)
	if err != nil {
		return nil, err
	}
	if limit >= 0 {
		r = io.LimitReader(r, limit)
	}

	flags := os.O_CREATE | os.O_WRONLY
	if appendMode {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(filename, flags, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Displayed total: full size when resuming or downloading whole file,
	// just the range length for -r.
	total := size
	if limit >= 0 {
		total = limit
	}
	bar := progress.New(total, fi.Icon+" "+filepath.Base(filename))
	bar.SetSilent(o.Silent)
	if appendMode && offset > 0 && total > 0 {
		bar.Add(offset)
		bar.ResetSpeed()
	}

	written, werr := copyStream(f, r, bar)
	ferr := finish()
	if werr != nil {
		return nil, werr
	}
	// A client-side limit means we cut the data connection early; the
	// server may report an aborted transfer even though we got everything.
	if ferr != nil && !(limit >= 0 && written >= limit) {
		return nil, ferr
	}
	finalSize := written
	if appendMode {
		finalSize = offset + written
	}
	bar.Finish()
	if !o.Silent {
		fmt.Fprintf(os.Stderr, "%s %s (%s)\n", color.Ok("✔"), filename, humanSize(finalSize))
	}
	return &Result{Filename: filename, Size: finalSize, Icon: fi.Icon, TypeName: fi.TypeName}, nil
}

func downloadFTPMulti(ctx context.Context, o Options, t ftpTarget, filename string, fi fileinfo.Info, total int64) (*Result, error) {
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return nil, err
	}
	f.Close()

	bar := progress.New(total, fi.Icon+" "+filepath.Base(filename))
	bar.SetSilent(o.Silent)
	chunks := computeChunks(total, o.Threads)
	errs := make(chan error, len(chunks))
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1)
		go func(c chunk) {
			defer wg.Done()
			errs <- downloadFTPChunk(ctx, o, t, filename, c, bar)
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

func downloadFTPChunk(ctx context.Context, o Options, t ftpTarget, filename string, c chunk, bar *progress.Bar) error {
	attempts := o.Retry
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for a := 0; a < attempts; a++ {
		if a > 0 {
			time.Sleep(time.Duration(o.RetryDelay) * time.Second)
		}
		got, err := downloadFTPChunkOnce(ctx, o, t, filename, c, bar)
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
		if ctx.Err() != nil {
			return lastErr
		}
	}
	return lastErr
}

func downloadFTPChunkOnce(ctx context.Context, o Options, t ftpTarget, filename string, c chunk, bar *progress.Bar) (int64, error) {
	// Each chunk gets its own control connection: one data transfer per
	// control connection, parallel chunks in parallel.
	conn, err := ftp.Dial(ctx, t.host, t.port, t.user, t.pass, t.timeout)
	if err != nil {
		return 0, err
	}
	defer conn.Quit()
	r, finish, err := conn.Retr(ctx, t.path, c.start, t.timeout)
	if err != nil {
		return 0, err
	}
	f, err := os.OpenFile(filename, os.O_WRONLY, 0644)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	want := c.end - c.start + 1
	buf := make([]byte, bufSize)
	pos := c.start
	var got int64
	for got < want {
		n, rerr := r.Read(buf)
		if n > 0 {
			if got+int64(n) > want {
				n = int(want - got)
			}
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
	if got < want {
		return got, fmt.Errorf("ftp: short chunk read: got %d of %d bytes", got, want)
	}
	// The server streams from the REST offset to EOF, so closing the data
	// connection after our chunk may yield an "aborted" status; that is
	// expected once the chunk is complete.
	_ = finish()
	return got, nil
}

// parseFtpRange maps a curl -r spec onto FTP REST semantics: a start offset
// plus an optional client-side byte limit (-1 for unlimited).
// "N" and "-M" mean the last N/M bytes and require a known size.
func parseFtpRange(spec string, size int64) (start, limit int64, ok bool) {
	spec = strings.TrimSpace(spec)
	spec = strings.TrimPrefix(spec, "bytes=")
	if spec == "" {
		return 0, -1, false
	}
	if i := strings.Index(spec, "-"); i >= 0 {
		first, second := spec[:i], spec[i+1:]
		if first == "" {
			n, err := strconv.ParseInt(second, 10, 64)
			if err != nil || n <= 0 || size < 0 || n > size {
				return 0, -1, false
			}
			return size - n, n, true
		}
		s, err := strconv.ParseInt(first, 10, 64)
		if err != nil || s < 0 {
			return 0, -1, false
		}
		if second == "" {
			return s, -1, true
		}
		e, err := strconv.ParseInt(second, 10, 64)
		if err != nil || e < s {
			return 0, -1, false
		}
		return s, e - s + 1, true
	}
	n, err := strconv.ParseInt(spec, 10, 64)
	if err != nil || n <= 0 || size < 0 || n > size {
		return 0, -1, false
	}
	return size - n, n, true
}

// copyStream copies r into w, updating the progress bar, and returns the
// number of bytes written.
func copyStream(w io.Writer, r io.Reader, bar *progress.Bar) (int64, error) {
	buf := make([]byte, bufSize)
	var written int64
	for {
		n, rerr := r.Read(buf)
		if n > 0 {
			wn, werr := w.Write(buf[:n])
			if werr != nil {
				return written, werr
			}
			written += int64(wn)
			bar.Add(int64(wn))
		}
		if rerr == io.EOF {
			return written, nil
		}
		if rerr != nil {
			return written, rerr
		}
	}
}
