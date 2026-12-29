package proxy

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func ExpandProxyTemplate(raw, uid string) string {
	s := strings.TrimSpace(raw)
	if s == "" || (!strings.Contains(s, "{uid}") && !strings.Contains(s, "{session}")) {
		return s
	}
	schemeEnd := strings.Index(s, "://")
	if schemeEnd < 0 {
		return s
	}
	rest := s[schemeEnd+3:]
	slash := strings.IndexByte(rest, '/')
	authority := rest
	if slash >= 0 {
		authority = rest[:slash]
	}
	at := strings.LastIndexByte(authority, '@')
	if at < 0 {
		return s
	}
	userinfo := authority[:at]
	if !strings.Contains(userinfo, "{uid}") && !strings.Contains(userinfo, "{session}") {
		return s
	}
	seed := strings.TrimSpace(uid)
	if seed == "" {
		seed = "default"
	}
	sum := sha256.Sum256([]byte("ccp-sticky:" + seed))
	tok := hex.EncodeToString(sum[:])[:12]
	replaced := strings.ReplaceAll(strings.ReplaceAll(userinfo, "{uid}", tok), "{session}", tok)
	return s[:schemeEnd+3] + replaced + rest[at:]
}

func NormalizeProxyURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") {
		parts := strings.Split(s, ":")
		if len(parts) == 4 {
			if _, err := strconv.Atoi(parts[1]); err == nil {
				return fmt.Sprintf("http://%s:%s@%s:%s",
					url.QueryEscape(parts[2]), url.QueryEscape(parts[3]), parts[0], parts[1])
			}
		}
		return "http://" + s
	}
	return s
}

func ValidateProxyURL(raw string) (*url.URL, error) {
	s := NormalizeProxyURL(raw)
	if s == "" {
		return nil, nil
	}
	u, err := url.Parse(s)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy url: %w", err)
	}
	if u.Hostname() == "" {
		return nil, errors.New("proxy url missing host")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		return u, nil
	case "socks5", "socks5h":
		if u.Port() == "" {
			return nil, errors.New("socks5 proxy requires port")
		}
		return u, nil
	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q", u.Scheme)
	}
}

// NewProxyTransport builds an isolated http.Transport supporting HTTP/HTTPS
// and RFC 1928/1929 SOCKS5/SOCKS5h proxies without forcing DisableCompression.
func NewProxyTransport(proxyURL string) (*http.Transport, error) {
	u, err := ValidateProxyURL(proxyURL)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 20 * time.Second, KeepAlive: 30 * time.Second}
	tr := &http.Transport{
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          4,
		MaxIdleConnsPerHost:   2,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 90 * time.Second,
	}
	if u != nil {
		scheme := strings.ToLower(u.Scheme)
		if scheme == "http" || scheme == "https" {
			tr.Proxy = http.ProxyURL(u)
			tr.DialContext = dialer.DialContext
		} else {
			tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return dialSOCKS5(ctx, dialer, u, addr)
			}
		}
	} else {
		tr.DialContext = dialer.DialContext
	}
	return tr, nil
}

// NewAccountClient builds an isolated http.Client with its own http.Transport
// so two accounts never share a TCP/TLS connection even through the same exit.
func NewAccountClient(proxyURL string, timeout time.Duration) (*http.Client, error) {
	tr, err := NewProxyTransport(proxyURL)
	if err != nil {
		return nil, err
	}
	tr.DisableCompression = true
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

func dialSOCKS5(ctx context.Context, dialer *net.Dialer, proxyURL *url.URL, targetAddr string) (net.Conn, error) {
	host, portStr, err := net.SplitHostPort(targetAddr)
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid target port %q", portStr)
	}
	conn, err := dialer.DialContext(ctx, "tcp", proxyURL.Host)
	if err != nil {
		return nil, err
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(20 * time.Second))
	}
	ok := false
	defer func() {
		if !ok {
			_ = conn.Close()
		}
	}()

	var user, pass string
	hasAuth := false
	if proxyURL.User != nil {
		user = proxyURL.User.Username()
		pass, _ = proxyURL.User.Password()
		hasAuth = user != "" || pass != ""
	}
	if hasAuth {
		if _, err := conn.Write([]byte{0x05, 0x02, 0x00, 0x02}); err != nil {
			return nil, err
		}
	} else {
		if _, err := conn.Write([]byte{0x05, 0x01, 0x00}); err != nil {
			return nil, err
		}
	}
	var resp [2]byte
	if _, err := io.ReadFull(conn, resp[:]); err != nil {
		return nil, err
	}
	if resp[0] != 0x05 {
		return nil, errors.New("socks5: invalid greeting version")
	}
	switch resp[1] {
	case 0x00:
	case 0x02:
		if !hasAuth || len(user) > 255 || len(pass) > 255 {
			return nil, errors.New("socks5: invalid credentials")
		}
		buf := make([]byte, 0, 3+len(user)+len(pass))
		buf = append(buf, 0x01, byte(len(user)))
		buf = append(buf, user...)
		buf = append(buf, byte(len(pass)))
		buf = append(buf, pass...)
		if _, err := conn.Write(buf); err != nil {
			return nil, err
		}
		var authResp [2]byte
		if _, err := io.ReadFull(conn, authResp[:]); err != nil {
			return nil, err
		}
		if authResp[1] != 0x00 {
			return nil, errors.New("socks5: authentication failed")
		}
	default:
		return nil, fmt.Errorf("socks5: unsupported auth method 0x%02x", resp[1])
	}

	req := make([]byte, 0, 7+len(host))
	req = append(req, 0x05, 0x01, 0x00)
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			req = append(req, 0x01)
			req = append(req, ip4...)
		} else {
			req = append(req, 0x04)
			req = append(req, ip.To16()...)
		}
	} else {
		if len(host) > 255 {
			return nil, errors.New("socks5: hostname too long")
		}
		req = append(req, 0x03, byte(len(host)))
		req = append(req, host...)
	}
	var portBuf [2]byte
	binary.BigEndian.PutUint16(portBuf[:], uint16(port))
	req = append(req, portBuf[:]...)
	if _, err := conn.Write(req); err != nil {
		return nil, err
	}

	var reply [4]byte
	if _, err := io.ReadFull(conn, reply[:]); err != nil {
		return nil, err
	}
	if reply[0] != 0x05 || reply[1] != 0x00 {
		return nil, fmt.Errorf("socks5: connect failed code=0x%02x", reply[1])
	}
	switch reply[3] {
	case 0x01:
		_, err = io.CopyN(io.Discard, conn, 4+2)
	case 0x04:
		_, err = io.CopyN(io.Discard, conn, 16+2)
	case 0x03:
		var ln [1]byte
		if _, err = io.ReadFull(conn, ln[:]); err == nil {
			_, err = io.CopyN(io.Discard, conn, int64(ln[0])+2)
		}
	default:
		return nil, fmt.Errorf("socks5: unknown address type 0x%02x", reply[3])
	}
	if err != nil {
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	ok = true
	return conn, nil
}
