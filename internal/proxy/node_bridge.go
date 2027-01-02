package proxy

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"workbuddy2api-pure/internal/config"
)

//go:embed node_sidecar.mjs
var nodeSidecarScript []byte

// NodeBridge executes outbound HTTP/HTTPS requests through a zero-dependency
// local Node.js sidecar so TLS (JA3/JA4), HTTP/1.1 framing, keep-alive agents,
// and zlib gzip headers match the official Node.js CodeBuddy CLI stack.
type NodeBridge struct {
	mu          sync.Mutex
	nodeBin     string
	dir         string
	scriptPath  string
	socketPath  string
	cmd         *exec.Cmd
	httpClient  *http.Client
	nodeVersion string
	closed      bool
}

type nodeBridgeMeta struct {
	Method     string      `json:"method"`
	URL        string      `json:"url"`
	Headers    [][2]string `json:"headers"`
	AccountID  string      `json:"accountId,omitempty"`
	ProxyURL   string      `json:"proxyUrl,omitempty"`
	TimeoutMs  int64       `json:"timeoutMs"`
	Gzip       bool        `json:"gzip,omitempty"`
	FetchStyle bool        `json:"fetchStyle,omitempty"`
}

func StartNodeBridge() (*NodeBridge, error) {
	if raw := config.Env("WBP_DISABLE_NODE_BRIDGE", "CCP_DISABLE_NODE_BRIDGE"); raw == "1" || strings.EqualFold(raw, "true") {
		return nil, errors.New("node bridge disabled by WBP_DISABLE_NODE_BRIDGE")
	}
	bin := config.Env("WBP_NODE_BIN", "CCP_NODE_BIN")
	if bin == "" {
		found, err := exec.LookPath("node")
		if err != nil {
			return nil, fmt.Errorf("node binary not found in PATH: %w", err)
		}
		bin = found
	}
	dir, err := os.MkdirTemp("", "wbp-nb-*")
	if err != nil {
		return nil, err
	}
	_ = os.Chmod(dir, 0o700)
	b := &NodeBridge{
		nodeBin:    bin,
		dir:        dir,
		scriptPath: filepath.Join(dir, "node_sidecar.mjs"),
		socketPath: filepath.Join(dir, "bridge.sock"),
	}
	if err := os.WriteFile(b.scriptPath, nodeSidecarScript, 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	b.httpClient = &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", b.socketPath)
			},
			DisableCompression: true,
			MaxIdleConns:       64,
			MaxIdleConnsPerHost: 64,
			IdleConnTimeout:    90 * time.Second,
		},
	}
	if err := b.spawnLocked(); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return b, nil
}

func (b *NodeBridge) spawnLocked() error {
	_ = os.Remove(b.socketPath)
	cmd := exec.Command(b.nodeBin, b.scriptPath, b.socketPath)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start node sidecar: %w", err)
	}
	readyCh := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(stdout)
		if sc.Scan() {
			readyCh <- sc.Text()
			return
		}
		if e := sc.Err(); e != nil {
			errCh <- e
			return
		}
		errCh <- fmt.Errorf("node sidecar exited before READY: %s", strings.TrimSpace(stderrBuf.String()))
	}()
	select {
	case line := <-readyCh:
		if !strings.HasPrefix(line, "READY ") {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
			return fmt.Errorf("unexpected sidecar output: %s", line)
		}
		var info struct {
			NodeVersion string `json:"nodeVersion"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "READY ")), &info); err == nil && info.NodeVersion != "" {
			b.nodeVersion = info.NodeVersion
		}
		b.cmd = cmd
		return nil
	case err := <-errCh:
		_, _ = cmd.Process.Wait()
		return err
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return errors.New("node sidecar startup timed out")
	}
}

func (b *NodeBridge) NodeVersion() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.nodeVersion
}

func (b *NodeBridge) ensureAlive() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return errors.New("node bridge closed")
	}
	if b.cmd != nil && b.cmd.Process != nil {
		// Check if socket still exists; if not, respawn.
		if _, err := os.Stat(b.socketPath); err == nil {
			return nil
		}
		_ = b.cmd.Process.Kill()
		_, _ = b.cmd.Process.Wait()
	}
	return b.spawnLocked()
}

// Do forwards req through Node.js using isolated per-account keep-alive agents.
// If compressGzip is true, Node compresses body bytes via zlib.gzipSync before sending.
func (b *NodeBridge) Do(ctx context.Context, method, targetURL string, headers http.Header, body []byte, accountID, proxyURL string, timeout time.Duration, compressGzip bool) (*http.Response, error) {
	return b.DoWithStyle(ctx, method, targetURL, headers, body, accountID, proxyURL, timeout, compressGzip, false)
}

func (b *NodeBridge) DoWithStyle(ctx context.Context, method, targetURL string, headers http.Header, body []byte, accountID, proxyURL string, timeout time.Duration, compressGzip, fetchStyle bool) (*http.Response, error) {
	if err := b.ensureAlive(); err != nil {
		return nil, err
	}
	pairs := make([][2]string, 0, len(headers))
	for k, vals := range headers {
		if len(vals) == 0 {
			continue
		}
		if strings.EqualFold(k, "Host") || strings.EqualFold(k, "Content-Length") {
			continue
		}
		pairs = append(pairs, [2]string{k, strings.Join(vals, ", ")})
	}
	meta := nodeBridgeMeta{
		Method:     method,
		URL:        targetURL,
		Headers:    pairs,
		AccountID:  accountID,
		ProxyURL:   strings.TrimSpace(proxyURL),
		TimeoutMs:  timeout.Milliseconds(),
		Gzip:       compressGzip,
		FetchStyle: fetchStyle,
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return nil, err
	}
	reqCtx, cancel := ctx, func() {}
	if timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, timeout+10*time.Second)
	}
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, "http://unix/forward", bodyReader)
	if err != nil {
		cancel()
		return nil, err
	}
	req.Header.Set("X-CCP-Meta", base64.RawURLEncoding.EncodeToString(metaJSON))
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := b.httpClient.Do(req)
	if err != nil {
		cancel()
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		rawErr, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
		cancel()
		var obj struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(rawErr, &obj) == nil && obj.Error != "" {
			return nil, errors.New(obj.Error)
		}
		return nil, fmt.Errorf("node bridge HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(rawErr)))
	}
	statusCode, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("X-CCP-Status")))
	if err != nil || statusCode <= 0 {
		statusCode = http.StatusBadGateway
	}
	outHdr := make(http.Header)
	if rawHdr := strings.TrimSpace(resp.Header.Get("X-CCP-Headers")); rawHdr != "" {
		if decoded, dErr := base64.RawURLEncoding.DecodeString(rawHdr); dErr == nil {
			var m map[string]any
			if json.Unmarshal(decoded, &m) == nil {
				for k, v := range m {
					switch tv := v.(type) {
					case string:
						outHdr.Add(k, tv)
					case []any:
						for _, item := range tv {
							outHdr.Add(k, fmt.Sprint(item))
						}
					}
				}
			}
		}
	}
	return &http.Response{
		StatusCode: statusCode,
		Status:     fmt.Sprintf("%d %s", statusCode, http.StatusText(statusCode)),
		Header:     outHdr,
		Body:       &cancelOnCloseBody{ReadCloser: resp.Body, cancel: cancel},
	}, nil
}

type cancelOnCloseBody struct {
	io.ReadCloser
	cancel context.CancelFunc
	once   sync.Once
}

func (c *cancelOnCloseBody) Close() error {
	err := c.ReadCloser.Close()
	c.once.Do(c.cancel)
	return err
}

func (b *NodeBridge) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil
	}
	b.closed = true
	if b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Signal(os.Interrupt)
		done := make(chan struct{})
		go func() {
			_, _ = b.cmd.Process.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			_ = b.cmd.Process.Kill()
			<-done
		}
	}
	if b.dir != "" {
		_ = os.RemoveAll(b.dir)
	}
	return nil
}
