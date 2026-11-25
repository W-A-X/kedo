package download

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// fakeFTPServer is a minimal in-memory FTP server for tests. It supports
// USER/PASS/TYPE/SIZE/REST/RETR/EPSV/PASV/QUIT against a fixed content blob.
type fakeFTPServer struct {
	content []byte
	noEPSV  bool
	ln      net.Listener
}

func newFakeFTPServer(t *testing.T, content []byte, noEPSV bool) *fakeFTPServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &fakeFTPServer{content: content, noEPSV: noEPSV, ln: ln}
	go s.serve()
	t.Cleanup(func() { ln.Close() })
	return s
}

func (s *fakeFTPServer) url(path string) string {
	return "ftp://user:pass@" + s.ln.Addr().String() + path
}

func (s *fakeFTPServer) serve() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.handle(c)
	}
}

func (s *fakeFTPServer) handle(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	say := func(format string, args ...interface{}) {
		fmt.Fprintf(conn, format+"\r\n", args...)
	}
	say("220 fake ftp ready")
	rest := int64(0)
	var dataLn net.Listener
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.TrimSpace(line)
		fields := strings.SplitN(cmd, " ", 2)
		arg := ""
		if len(fields) == 2 {
			arg = fields[1]
		}
		switch strings.ToUpper(fields[0]) {
		case "USER":
			say("331 need password")
		case "PASS":
			say("230 logged in")
		case "TYPE":
			say("200 type set")
		case "SIZE":
			say("213 %d", len(s.content))
		case "REST":
			rest, _ = strconv.ParseInt(arg, 10, 64)
			say("350 restarting at %d", rest)
		case "EPSV":
			if s.noEPSV {
				say("500 EPSV not supported")
				continue
			}
			dataLn = s.openData()
			if dataLn == nil {
				say("425 cannot open data connection")
				continue
			}
			say("229 Entering Extended Passive Mode (|||%d|)", dataLn.Addr().(*net.TCPAddr).Port)
		case "PASV":
			dataLn = s.openData()
			if dataLn == nil {
				say("425 cannot open data connection")
				continue
			}
			port := dataLn.Addr().(*net.TCPAddr).Port
			say("227 Entering Passive Mode (127,0,0,1,%d,%d)", port/256, port%256)
		case "RETR":
			if dataLn == nil {
				say("425 no data connection")
				continue
			}
			ln := dataLn
			dataLn = nil
			say("150 opening data connection")
			s.serveData(ln, rest)
			say("226 transfer complete")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("502 not implemented")
		}
	}
}

func (s *fakeFTPServer) openData() net.Listener {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil
	}
	return ln
}

// serveData streams the content from the rest offset once the client's
// queued data connection is accepted.
func (s *fakeFTPServer) serveData(ln net.Listener, rest int64) {
	defer ln.Close()
	c, err := ln.Accept()
	if err != nil {
		return
	}
	defer c.Close()
	if rest < 0 {
		rest = 0
	}
	if rest > int64(len(s.content)) {
		rest = int64(len(s.content))
	}
	_, _ = c.Write(s.content[rest:])
}

func requireFile(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("content mismatch: got %d bytes, want %d bytes", len(got), len(want))
	}
}

func TestRunFTPSingle(t *testing.T) {
	content := bytes.Repeat([]byte("kedo-ftp-test-"), 100) // 1400 bytes
	s := newFakeFTPServer(t, content, false)
	out := filepath.Join(t.TempDir(), "out.bin")
	res, err := Run(context.Background(), Options{URL: s.url("/file.bin"), Output: out})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Size != int64(len(content)) {
		t.Fatalf("result size %d, want %d", res.Size, len(content))
	}
	requireFile(t, out, content)
}

func TestRunFTPMulti(t *testing.T) {
	content := make([]byte, 100003)
	for i := range content {
		content[i] = byte(i % 251)
	}
	s := newFakeFTPServer(t, content, false)
	out := filepath.Join(t.TempDir(), "multi.bin")
	_, err := Run(context.Background(), Options{URL: s.url("/big.bin"), Output: out, Threads: 7})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	requireFile(t, out, content)
}

func TestRunFTPResume(t *testing.T) {
	content := bytes.Repeat([]byte("abcdefg"), 300) // 2100 bytes
	s := newFakeFTPServer(t, content, false)
	out := filepath.Join(t.TempDir(), "resume.bin")
	if err := os.WriteFile(out, content[:500], 0644); err != nil {
		t.Fatal(err)
	}
	_, err := Run(context.Background(), Options{URL: s.url("/f.bin"), Output: out, ContinueAt: "-"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	requireFile(t, out, content)
}

func TestRunFTPPasvFallback(t *testing.T) {
	content := []byte("pasv fallback content")
	s := newFakeFTPServer(t, content, true)
	out := filepath.Join(t.TempDir(), "pasv.bin")
	if _, err := Run(context.Background(), Options{URL: s.url("/f.bin"), Output: out}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	requireFile(t, out, content)
}

func TestRunFTPRange(t *testing.T) {
	content := bytes.Repeat([]byte("0123456789"), 100) // 1000 bytes
	s := newFakeFTPServer(t, content, false)
	out := filepath.Join(t.TempDir(), "range.bin")
	_, err := Run(context.Background(), Options{URL: s.url("/f.bin"), Output: out, Range: "100-199"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	requireFile(t, out, content[100:200])
}

func TestRunFTPStdout(t *testing.T) {
	content := []byte("to stdout")
	s := newFakeFTPServer(t, content, false)
	res, err := Run(context.Background(), Options{URL: s.url("/f.bin"), Silent: true})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Size != int64(len(content)) {
		t.Fatalf("result size %d, want %d", res.Size, len(content))
	}
}

func TestRunFTPErrors(t *testing.T) {
	cases := []struct {
		name string
		url  string
	}{
		{"no path", "ftp://127.0.0.1:1"},
		{"root only", "ftp://127.0.0.1:1/"},
		{"missing host", "ftp:///file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := Run(context.Background(), Options{URL: c.url}); err == nil {
				t.Fatalf("expected error for %q", c.url)
			}
		})
	}
}

func TestParseFtpRange(t *testing.T) {
	cases := []struct {
		spec  string
		size  int64
		start int64
		limit int64
		ok    bool
	}{
		{"100-", 1000, 100, -1, true},
		{"100-199", 1000, 100, 100, true},
		{"-200", 1000, 800, 200, true},
		{"200", 1000, 800, 200, true},
		{"bytes=5-9", 1000, 5, 5, true},
		{"200", -1, 0, -1, false},  // last-N needs size
		{"-200", -1, 0, -1, false}, // ditto
		{"199-100", 1000, 0, -1, false},
		{"abc", 1000, 0, -1, false},
		{"", 1000, 0, -1, false},
		{"-200", 100, 0, -1, false}, // larger than size
	}
	for _, c := range cases {
		start, limit, ok := parseFtpRange(c.spec, c.size)
		if ok != c.ok {
			t.Errorf("parseFtpRange(%q, %d) ok = %v, want %v", c.spec, c.size, ok, c.ok)
			continue
		}
		if ok && (start != c.start || limit != c.limit) {
			t.Errorf("parseFtpRange(%q, %d) = (%d, %d), want (%d, %d)",
				c.spec, c.size, start, limit, c.start, c.limit)
		}
	}
}
