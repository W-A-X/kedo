package ftp

import (
	"net"
	"net/textproto"
	"testing"
)

func TestParsePASVPort(t *testing.T) {
	cases := []struct {
		name    string
		msg     string
		want    int
		wantErr bool
	}{
		{"standard", "Entering Passive Mode (127,0,0,1,196,17)", 196*256 + 17, false},
		{"with prefix text", "227 Entering Passive Mode (10,0,0,1,4,0)", 4 * 256, false},
		{"missing paren", "no parens here", 0, true},
		{"too few fields", "(1,2,3,4)", 0, true},
		{"non numeric", "(1,2,3,4,a,b)", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parsePASVPort(c.msg)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got port %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %d, want %d", got, c.want)
			}
		})
	}
}

func TestParseEPSVPort(t *testing.T) {
	cases := []struct {
		name    string
		msg     string
		want    int
		wantErr bool
	}{
		{"standard", "Entering Extended Passive Mode (|||50135|)", 50135, false},
		{"missing marker", "some message", 0, true},
		{"port zero", "(|||0|)", 0, true},
		{"non numeric", "(|||abc|)", 0, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseEPSVPort(c.msg)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got port %d", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %d, want %d", got, c.want)
			}
		})
	}
}

// scriptedConn wraps a net.Pipe server side that writes a canned response.
func newTestConn(t *testing.T, response []byte) *Conn {
	t.Helper()
	client, server := net.Pipe()
	go func() {
		defer server.Close()
		_, _ = server.Write(response)
	}()
	c := &Conn{raw: client, text: textproto.NewConn(client), host: "test"}
	t.Cleanup(func() { c.text.Close() })
	return c
}

func TestReadResp(t *testing.T) {
	cases := []struct {
		name     string
		response string
		wantCode int
		wantMsg  string
		wantErr  bool
	}{
		{"single line", "220 hello\r\n", 220, "hello", false},
		{"bare code", "220\r\n", 220, "", false},
		{"multiline greeting", "220-welcome\r\nkedo test server\r\n220 \r\n", 220, "welcome\nkedo test server", false},
		{"error reply", "530 not logged in\r\n", 530, "not logged in", false},
		{"garbage", "garbage\r\n", 0, "", true},
		{"short line", "22\r\n", 0, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			conn := newTestConn(t, []byte(c.response))
			code, msg, err := conn.readResp()
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got code %d msg %q", code, msg)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if code != c.wantCode || msg != c.wantMsg {
				t.Fatalf("got (%d, %q), want (%d, %q)", code, msg, c.wantCode, c.wantMsg)
			}
		})
	}
}

func TestIsDigits(t *testing.T) {
	for _, ok := range []string{"123", "0", "999"} {
		if !isDigits(ok) {
			t.Errorf("isDigits(%q) = false, want true", ok)
		}
	}
	for _, bad := range []string{"", "12a", "a12", "1 2"} {
		if isDigits(bad) {
			t.Errorf("isDigits(%q) = true, want false", bad)
		}
	}
}
