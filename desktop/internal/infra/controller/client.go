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
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"sync/atomic"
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

// Keep status codes separate from the message until the UI chooses a language.
type responseError struct {
	format string
	code   int
}

func (e responseError) Error() string { return fmt.Sprintf(e.format, e.code) }

func Message(err error, tr func(string) string) string {
	if err == nil {
		return ""
	}
	if e, ok := err.(responseError); ok {
		return fmt.Sprintf(tr(e.format), e.code)
	}
	return tr(err.Error())
}

// Client talks to one local, preview or remote controller over HTTP(S).
type Client struct {
	endpoint    string
	base        string
	secret      string
	csrf        string
	client      *http.Client
	stream      *http.Transport
	probeSlots  chan struct{}
	connections atomic.Pointer[connectionCache]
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
	c := &Client{
		endpoint: endpoint, base: endpoint, secret: secret, stream: streamTransport,
		client: &http.Client{
			Transport: controllerTransport,
			// A controller redirect must never carry a bearer token or replay a write.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	if runtime.GOOS == "js" {
		c.probeSlots = make(chan struct{}, 3)
	}
	return c, nil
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

// NewLuCI uses the signed-in panel's same-origin POST bridge. The CSRF
// token is sent only in the form body, never to the kernel or in a URL.
func NewLuCI(address, token string) (*Client, error) {
	if token == "" {
		return nil, errors.New("请重新登录 LuCI")
	}
	c, err := New(address, "")
	if err != nil {
		return nil, err
	}
	c.csrf = token
	// Leave HTTP workers available for writes, polling and LuCI itself.
	c.probeSlots = make(chan struct{}, 3)
	c.endpoint = "Mihomo Alpha · OpenWrt"
	return c, nil
}

func (c *Client) newRequest(ctx context.Context, method, path string, body []byte) (*http.Request, error) {
	if c.csrf != "" {
		form := url.Values{"api": {"1"}, "token": {c.csrf}, "method": {method}, "path": {path}, "body": {string(body)}}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base, strings.NewReader(form.Encode()))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if runtime.GOOS == "js" {
			req.Header.Set("js.fetch:redirect", "error")
			req.Header.Set("js.fetch:credentials", "same-origin")
			req.Header.Set("js.fetch:mode", "same-origin")
		}
		return req, nil
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	c.authorize(req)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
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

const maxResponseSize = 16 << 20

// Parsing must yield to input and animation in a browser. Limit the read
// size as well as the time slice: one Fetch chunk can contain the entire
// response. Native clients leave scheduling to the runtime.
var yieldDecode func()

type browserReader struct {
	ctx      context.Context
	body     io.Reader
	deadline time.Time
}

func responseBody(ctx context.Context, body io.Reader) io.Reader {
	if yieldDecode == nil {
		return body
	}
	return &browserReader{ctx: ctx, body: body, deadline: time.Now().Add(decodeSlice)}
}

const decodeSlice = 2 * time.Millisecond

func (r *browserReader) Read(p []byte) (int, error) {
	if time.Now().After(r.deadline) {
		yieldDecode()
		r.deadline = time.Now().Add(decodeSlice)
	}
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.body.Read(p[:min(len(p), 8<<10)])
}

type writeStatus int

func (c *Client) request(ctx context.Context, method, path string, body []byte, out any) error {
	// Respect longer caller deadlines (e.g. 30-45s reloads/provider updates),
	// while bounding calls that pass a context without a deadline.
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
	}
	req, err := c.newRequest(ctx, method, path, body)
	if err != nil {
		return errors.New("控制器地址无效")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		if c.csrf != "" {
			return errors.New("无法访问路由器，请检查 LuCI 登录状态")
		}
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
	case c.csrf != "" && (resp.StatusCode == 403 || resp.StatusCode == 401):
		return errors.New("请重新登录 LuCI 或检查管理权限")
	case c.csrf != "" && resp.StatusCode == 503:
		return errors.New("路由器内核未就绪")
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return errors.New("控制器拒绝访问，请检查密钥和权限")
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return responseError{"控制器返回 HTTP %d", resp.StatusCode}
	}
	if status, ok := out.(*writeStatus); ok {
		*status = writeStatus(resp.StatusCode)
		out = nil
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil
	}
	if metrics, ok := out.(*traffic.Metrics); ok {
		err = c.decodeConnections(ctx, resp.Body, resp.ContentLength, metrics)
		if err == errInvalidID {
			return err
		}
	} else {
		// Decode proxies, rules and providers as they arrive. Keep the
		// controller's existing field matching and numeric semantics. Legacy
		// error reporting would buffer and pre-scan the entire document.
		limited := &io.LimitedReader{R: responseBody(ctx, resp.Body), N: maxResponseSize + 1}
		err = jsonv2.UnmarshalRead(limited, out, json.DefaultOptionsV1(), json.ReportErrorsWithLegacySemantics(false))
		if limited.N == 0 {
			return errors.New("无法读取控制器响应，请检查接口地址")
		}
	}
	if err != nil {
		return errors.New("无法读取控制器响应，请检查接口地址")
	}
	return nil
}

func (c *Client) Endpoint() string { return c.endpoint }

// StreamLogs follows the kernel's line-delimited /logs stream until ctx is
// canceled or the stream closes.
func (c *Client) StreamLogs(ctx context.Context, level string, emit func(model.LogEntry)) error {
	for {
		err := c.readLogs(ctx, level, emit)
		if c.csrf == "" || !errors.Is(err, io.EOF) {
			return err
		}
		// The LuCI bridge closes short streams to release its HTTP worker.
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (c *Client) readLogs(ctx context.Context, level string, emit func(model.LogEntry)) error {
	path := "/logs?level=" + url.QueryEscape(level)
	req, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return errors.New("控制器地址无效")
	}
	client := &http.Client{Transport: c.stream, CheckRedirect: c.client.CheckRedirect}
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
		return responseError{"控制器返回 HTTP %d", resp.StatusCode}
	}
	scanner := bufio.NewScanner(responseBody(ctx, resp.Body))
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
	if c.csrf != "" {
		return io.EOF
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
		return nil, responseError{"DNS 查询失败，响应码 %d", *result.Status}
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
	for i := range out.Connections {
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

func (c *Client) IsLuCI() bool { return c.csrf != "" }

// GeoSizes is a LuCI extension. Stock controllers do not expose file metadata.
func (c *Client) GeoSizes(ctx context.Context) (map[string]int64, error) {
	if !c.IsLuCI() {
		return nil, nil
	}
	var sizes map[string]int64
	err := c.request(ctx, http.MethodGet, "/geo", nil, &sizes)
	return sizes, err
}

func (c *Client) UpdateGeo(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 95*time.Second)
	defer cancel()
	return c.request(ctx, http.MethodPost, "/configs/geo", nil, nil)
}
