// SPDX-License-Identifier: AGPL-3.0-only

package controller

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/traffic"
)

// Client talks to one local, preview or remote controller over HTTP(S).
type Client struct {
	endpoint string
	base     string
	secret   string
	client   *http.Client
}

// New creates a client for an explicit HTTP(S) controller endpoint.
func New(address, secret string) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New("请输入完整的 HTTP 或 HTTPS 控制器地址，地址中请勿包含密钥")
	}
	secret = strings.TrimSpace(secret)
	if strings.ContainsAny(secret, "\r\n") {
		return nil, errors.New("密钥中包含换行符")
	}
	endpoint := strings.TrimRight(u.String(), "/")
	return &Client{
		endpoint: endpoint, base: endpoint, secret: secret,
		client: &http.Client{
			Timeout: 10 * time.Second,
			// A controller redirect must never carry a bearer token or replay a write.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Open accepts the local controller address written into kernel configs
// (host:port) as well as a full HTTP(S) URL.
func Open(address, secret string) (*Client, error) {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "http://" + address
	}
	return New(address, secret)
}

func (c *Client) request(ctx context.Context, method, path string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("控制器地址无效")
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var networkError net.Error
		if errors.As(err, &networkError) && networkError.Timeout() {
			return errors.New("连接超时，请检查控制器地址和网络")
		}
		return errors.New("无法连接，请确认控制器已启动并检查地址")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return errors.New("控制器拒绝访问，请检查密钥和权限")
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return fmt.Errorf("控制器返回 HTTP %d", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20+1))
	if err != nil || len(data) > 16<<20 || json.Unmarshal(data, out) != nil {
		return errors.New("无法读取控制器响应，请检查接口地址")
	}
	return nil
}

func (c *Client) Endpoint() string { return c.endpoint }

// StreamLogs follows the kernel's line-delimited /logs stream until ctx is
// canceled or the stream closes.
func (c *Client) StreamLogs(ctx context.Context, level string, emit func(model.LogEntry)) error {
	return c.stream(ctx, "/logs?level="+url.QueryEscape(level), func(line []byte) {
		var raw struct {
			Type    string `json:"type"`
			Payload string `json:"payload"`
		}
		if json.Unmarshal(line, &raw) == nil {
			emit(model.LogEntry{Level: raw.Type, Message: raw.Payload})
		}
	})
}

// Mihomo updates RSS while /memory is subscribed and sends a synthetic
// zero first. The memory field in /connections alone can stay stale.
func (c *Client) StreamMemory(ctx context.Context, emit func(int64)) error {
	return c.stream(ctx, "/memory", func(line []byte) {
		var sample struct {
			Inuse int64 `json:"inuse"`
		}
		if json.Unmarshal(line, &sample) == nil && sample.Inuse > 0 {
			emit(sample.Inuse)
		}
	})
}

func (c *Client) stream(ctx context.Context, path string, emit func([]byte)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return errors.New("控制器地址无效")
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
	client := &http.Client{Transport: c.client.Transport, CheckRedirect: c.client.CheckRedirect}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("无法连接控制器数据流")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return errors.New("控制器拒绝访问，请检查密钥和权限")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("控制器返回 HTTP %d", resp.StatusCode)
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 1<<20)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		emit(line)
	}
	if err := scanner.Err(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.New("控制器数据流已断开")
}

func (c *Client) Configs(ctx context.Context, out any) error {
	return c.request(ctx, http.MethodGet, "/configs", nil, out)
}

func (c *Client) UpdateConfig(ctx context.Context, raw []byte) error {
	data, err := json.Marshal(map[string]string{"payload": string(raw)})
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPut, "/configs?force=true", data, nil)
}

func (c *Client) Reachable(ctx context.Context) bool {
	var version struct{ Version string }
	return c.request(ctx, http.MethodGet, "/version", nil, &version) == nil && version.Version != ""
}

func (c *Client) SetMode(ctx context.Context, mode string) error {
	raw, err := json.Marshal(map[string]string{"mode": mode})
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPatch, "/configs", raw, nil)
}

func (c *Client) Connections(ctx context.Context, out *traffic.Metrics) error {
	return c.request(ctx, http.MethodGet, "/connections", nil, out)
}

func (c *Client) CloseConnection(ctx context.Context, id string) error {
	path := "/connections"
	if id != "" {
		path += "/" + url.PathEscape(id)
	}
	return c.request(ctx, http.MethodDelete, path, nil, nil)
}
