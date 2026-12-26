// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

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
	"runtime"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
)

// Shared proxy-free transports avoid leaking per-client connection pools and
// prevent controller calls or Bearer tokens from routing through env proxies.
var (
	controllerTransport = func() *http.Transport {
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.Proxy = nil
		return t
	}()
	streamTransport = func() *http.Transport {
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.Proxy = nil
		t.ResponseHeaderTimeout = 15 * time.Second
		return t
	}()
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
			Transport: controllerTransport,
			// A controller redirect must never carry a bearer token or replay a write.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// IsCleartextRemote reports whether address is a valid HTTP (non-HTTPS)
// controller URL targeting a non-loopback host.
func IsCleartextRemote(address string) bool {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || !strings.EqualFold(u.Scheme, "http") {
		return false
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return false
	}
	return true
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

func (c *Client) authorize(req *http.Request) {
	if runtime.GOOS == "js" {
		// Fetch follows redirects before http.Client can apply CheckRedirect.
		req.Header.Set("js.fetch:redirect", "error")
		req.Header.Set("js.fetch:credentials", "omit")
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
}

func (c *Client) request(ctx context.Context, method, path string, body []byte, out any) error {
	// Respect longer caller deadlines (e.g. 30-45s reloads/provider updates),
	// while bounding calls that pass a context without a deadline.
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("控制器地址无效")
	}
	c.authorize(req)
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
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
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
	path := "/logs?level=" + url.QueryEscape(level)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return errors.New("控制器地址无效")
	}
	c.authorize(req)
	client := &http.Client{Transport: streamTransport, CheckRedirect: c.client.CheckRedirect}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("无法连接控制器数据流")
	}
	defer resp.Body.Close()
	if runtime.GOOS == "js" {
		// Fetch stops observing req.Context once it delivers the headers.
		// Cancel the body reader too, even when no more lines arrive.
		stop := context.AfterFunc(ctx, func() { resp.Body.Close() })
		defer stop()
	}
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
		var raw struct {
			Type    string `json:"type"`
			Payload string `json:"payload"`
		}
		if json.Unmarshal(line, &raw) == nil {
			emit(model.LogEntry{Time: time.Now(), Level: strings.ToLower(raw.Type), Message: raw.Payload})
		}
	}
	if err := scanner.Err(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errors.New("无法读取控制器数据流")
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

func (c *Client) Version(ctx context.Context) (string, error) {
	var version struct{ Version string }
	err := c.request(ctx, http.MethodGet, "/version", nil, &version)
	return strings.TrimSpace(version.Version), err
}

func (c *Client) Reachable(ctx context.Context) bool {
	version, err := c.Version(ctx)
	return err == nil && version != ""
}

type DNSAnswer struct {
	Name, Data string
	Type       uint16
	TTL        uint32
}

func (c *Client) QueryDNS(ctx context.Context, name, kind string) ([]DNSAnswer, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 254 || strings.ContainsAny(name, "/:?#@ \t\r\n") {
		return nil, errors.New("请输入域名，例如 example.org")
	}
	var result struct {
		Status *int
		Answer []DNSAnswer
	}
	query := url.Values{"name": {name}, "type": {kind}}
	if err := c.request(ctx, http.MethodGet, "/dns/query?"+query.Encode(), nil, &result); err != nil {
		return nil, err
	}
	if result.Status == nil {
		return nil, errors.New("无法读取 DNS 查询结果")
	}
	switch *result.Status {
	case 0:
		return result.Answer, nil
	case 3:
		return nil, errors.New("域名不存在")
	default:
		return nil, fmt.Errorf("DNS 查询失败，响应码 %d", *result.Status)
	}
}

func (c *Client) SetMode(ctx context.Context, mode string) error {
	raw, err := json.Marshal(map[string]string{"mode": mode})
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPatch, "/configs", raw, nil)
}

func (c *Client) Connections(ctx context.Context, out *traffic.Metrics) error {
	if err := c.request(ctx, http.MethodGet, "/connections", nil, out); err != nil {
		return err
	}
	// The list uses IDs as keys. An empty ID would also mean close all.
	seen := make(map[string]bool, len(out.Connections))
	for i := range out.Connections {
		id := out.Connections[i].ID
		if id == "" || seen[id] {
			return errors.New("控制器返回的连接 ID 无效")
		}
		seen[id] = true
		// A remote controller's path separators need not match this desktop.
		m := &out.Connections[i].Metadata
		if m.Process == "" && m.ProcessPath != "" {
			m.Process = m.ProcessPath[strings.LastIndexAny(m.ProcessPath, `/\`)+1:]
		}
		// Mihomo may leave plain TCP implicit.
		if m.Network == "" {
			m.Network = "tcp"
		}
	}
	return nil
}

func (c *Client) CloseConnection(ctx context.Context, id string) error {
	path := "/connections"
	if id != "" {
		path += "/" + url.PathEscape(id)
	}
	return c.request(ctx, http.MethodDelete, path, nil, nil)
}
