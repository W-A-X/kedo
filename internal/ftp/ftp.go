// Package ftp implements a minimal FTP client (RFC 959) sufficient for
// downloads: login, binary mode, passive data connections (EPSV with PASV
// fallback), SIZE, REST resumption and RETR. Standard library only, no
// third-party dependencies.
package ftp

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

// respTimeout bounds every control-connection read.
const respTimeout = 30 * time.Second

// Conn is a control connection to an FTP server.
type Conn struct {
	raw  net.Conn
	text *textproto.Conn
	host string
}

// Dial connects to host:port, logs in and switches to binary mode.
// An empty user logs in as "anonymous".
func Dial(ctx context.Context, host string, port int, user, pass string, timeout time.Duration) (*Conn, error) {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	if strings.ContainsAny(user, "\r\n") || strings.ContainsAny(pass, "\r\n") {
		return nil, fmt.Errorf("ftp: user/password must not contain CR/LF")
	}
	if user == "" {
		user = "anonymous"
	}
	if pass == "" {
		pass = "kedo"
	}
	d := net.Dialer{Timeout: timeout}
	raw, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return nil, err
	}
	c := &Conn{raw: raw, text: textproto.NewConn(raw), host: host}

	code, msg, err := c.readResp()
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("ftp: read greeting: %w", err)
	}
	if code != 220 {
		c.Close()
		return nil, fmt.Errorf("ftp: unexpected greeting: %d %s", code, msg)
	}
	code, msg, err = c.cmd("USER %s", user)
	if err != nil {
		c.Close()
		return nil, err
	}
	if code == 331 {
		code, msg, err = c.cmd("PASS %s", pass)
		if err != nil {
			c.Close()
			return nil, err
		}
	}
	if code != 230 && code != 202 {
		c.Close()
		return nil, fmt.Errorf("ftp: login failed: %d %s", code, msg)
	}
	code, msg, err = c.cmd("TYPE I")
	if err != nil {
		c.Close()
		return nil, err
	}
	if code != 200 && code != 202 {
		c.Close()
		return nil, fmt.Errorf("ftp: TYPE I failed: %d %s", code, msg)
	}
	return c, nil
}

// Quit sends QUIT and closes the control connection.
func (c *Conn) Quit() {
	_, _, _ = c.cmd("QUIT")
	c.Close()
}

// Close closes the control connection immediately.
func (c *Conn) Close() { c.text.Close() }

// Size returns the file size in bytes via SIZE (binary mode).
func (c *Conn) Size(path string) (int64, error) {
	if strings.ContainsAny(path, "\r\n") {
		return 0, fmt.Errorf("ftp: path must not contain CR/LF")
	}
	code, msg, err := c.cmd("SIZE %s", path)
	if err != nil {
		return 0, err
	}
	if code != 213 {
		return 0, fmt.Errorf("ftp: SIZE failed: %d %s", code, msg)
	}
	return strconv.ParseInt(strings.TrimSpace(msg), 10, 64)
}

// SupportsRest reports whether the server accepts REST (resume offsets).
func (c *Conn) SupportsRest() bool {
	code, _, err := c.cmd("REST 0")
	return err == nil && (code == 350 || code == 351)
}

// Retr starts retrieving path from byte offset on a fresh passive data
// connection. The returned reader streams the file body; after reading
// (or stopping early) the caller MUST call the returned finish func to
// collect the final server status and release the data connection.
func (c *Conn) Retr(ctx context.Context, path string, offset int64, timeout time.Duration) (io.Reader, func() error, error) {
	if strings.ContainsAny(path, "\r\n") {
		return nil, nil, fmt.Errorf("ftp: path must not contain CR/LF")
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	data, err := c.enterPassive(ctx, timeout)
	if err != nil {
		return nil, nil, err
	}
	// Honor a context deadline (e.g. --max-time) on data reads too, so a
	// stalled transfer cannot outlive the deadline.
	if dl, ok := ctx.Deadline(); ok {
		_ = data.SetDeadline(dl)
	}
	if offset > 0 {
		code, msg, err := c.cmd("REST %s", strconv.FormatInt(offset, 10))
		if err != nil {
			data.Close()
			return nil, nil, err
		}
		if code != 350 && code != 351 {
			data.Close()
			return nil, nil, fmt.Errorf("ftp: REST %d not supported: %d %s", offset, code, msg)
		}
	}
	code, msg, err := c.cmd("RETR %s", path)
	if err != nil {
		data.Close()
		return nil, nil, err
	}
	if code != 150 && code != 125 {
		data.Close()
		return nil, nil, fmt.Errorf("ftp: RETR failed: %d %s", code, msg)
	}
	finish := func() error {
		data.Close()
		code, msg, err := c.readResp()
		if err != nil {
			return err
		}
		if code != 226 && code != 250 {
			return fmt.Errorf("ftp: transfer failed: %d %s", code, msg)
		}
		return nil
	}
	return data, finish, nil
}

// enterPassive puts the server in passive mode (EPSV first, PASV fallback)
// and returns the established data connection. The data connection always
// targets the control host, ignoring the server-reported IP.
func (c *Conn) enterPassive(ctx context.Context, timeout time.Duration) (net.Conn, error) {
	if code, msg, err := c.cmd("EPSV"); err == nil && code == 229 {
		if port, perr := parseEPSVPort(msg); perr == nil {
			return c.dialData(ctx, port, timeout)
		}
	}
	code, msg, err := c.cmd("PASV")
	if err != nil {
		return nil, err
	}
	if code != 227 {
		return nil, fmt.Errorf("ftp: PASV failed: %d %s", code, msg)
	}
	port, err := parsePASVPort(msg)
	if err != nil {
		return nil, err
	}
	return c.dialData(ctx, port, timeout)
}

func (c *Conn) dialData(ctx context.Context, port int, timeout time.Duration) (net.Conn, error) {
	d := net.Dialer{Timeout: timeout}
	return d.DialContext(ctx, "tcp", net.JoinHostPort(c.host, strconv.Itoa(port)))
}

// cmd sends one command and reads its (possibly multiline) response.
func (c *Conn) cmd(format string, args ...interface{}) (int, string, error) {
	id, err := c.text.Cmd(format, args...)
	if err != nil {
		return 0, "", err
	}
	c.text.StartResponse(id)
	defer c.text.EndResponse(id)
	return c.readResp()
}

// readResp reads one FTP response. Multiline replies continue until a line
// starting with the initial three-digit code followed by a space (or the
// bare code alone).
func (c *Conn) readResp() (int, string, error) {
	_ = c.raw.SetDeadline(time.Now().Add(respTimeout))
	line, err := c.text.ReadLine()
	if err != nil {
		return 0, "", err
	}
	if len(line) < 3 || !isDigits(line[:3]) {
		return 0, "", fmt.Errorf("ftp: malformed response %q", line)
	}
	codeStr := line[:3]
	code, _ := strconv.Atoi(codeStr)
	var msg strings.Builder
	if len(line) > 4 {
		msg.WriteString(line[4:])
	}
	if len(line) > 3 && line[3] == '-' {
		for {
			line, err = c.text.ReadLine()
			if err != nil {
				return 0, "", err
			}
			if line == codeStr || strings.HasPrefix(line, codeStr+" ") {
				break
			}
			msg.WriteString("\n")
			msg.WriteString(line)
		}
	}
	return code, msg.String(), nil
}

func isDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// parseEPSVPort extracts the port from "229 ... (|||port|)" messages.
func parseEPSVPort(msg string) (int, error) {
	i := strings.Index(msg, "(|||")
	if i < 0 {
		return 0, fmt.Errorf("ftp: cannot parse EPSV response %q", msg)
	}
	rest := msg[i+4:]
	j := strings.Index(rest, "|")
	if j < 0 {
		return 0, fmt.Errorf("ftp: cannot parse EPSV response %q", msg)
	}
	port, err := strconv.Atoi(strings.TrimSpace(rest[:j]))
	if err != nil || port <= 0 {
		return 0, fmt.Errorf("ftp: cannot parse EPSV response %q", msg)
	}
	return port, nil
}

// parsePASVPort extracts the port from "227 ... (h1,h2,h3,h4,p1,p2)".
func parsePASVPort(msg string) (int, error) {
	i := strings.LastIndex(msg, "(")
	if i < 0 {
		return 0, fmt.Errorf("ftp: cannot parse PASV response %q", msg)
	}
	j := strings.Index(msg[i:], ")")
	if j < 0 {
		return 0, fmt.Errorf("ftp: cannot parse PASV response %q", msg)
	}
	fields := strings.Split(msg[i+1:i+j], ",")
	if len(fields) < 6 {
		return 0, fmt.Errorf("ftp: cannot parse PASV response %q", msg)
	}
	p1, err1 := strconv.Atoi(strings.TrimSpace(fields[4]))
	p2, err2 := strconv.Atoi(strings.TrimSpace(fields[5]))
	if err1 != nil || err2 != nil {
		return 0, fmt.Errorf("ftp: cannot parse PASV response %q", msg)
	}
	return p1*256 + p2, nil
}
