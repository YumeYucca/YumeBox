// SPDX-License-Identifier: AGPL-3.0-only
package substore

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

type Config struct{ Front, Back, Minutes int }

func Defaults() Config       { return Config{Front: 8080, Back: 8081} }
func (c Config) URL() string { return origin(c.Front) + "/subs?api=" + url.QueryEscape(origin(c.Back)) }
func origin(port int) string { return "http://127.0.0.1:" + strconv.Itoa(port) }
func (c Config) Validate() error {
	if c.Front < 1024 || c.Front > 65535 || c.Back < 1024 || c.Back > 65535 || c.Back == c.Front {
		return errors.New("请选择两个不同的端口，范围 1024–65535")
	}
	if c.Minutes != 0 && c.Minutes != 5 && c.Minutes != 10 {
		return errors.New("自动停止时间无效")
	}
	return nil
}

type Service struct {
	Root string
	mu   sync.Mutex
	cmd  *exec.Cmd
	done chan struct{}
}

func (s *Service) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cmd != nil
}
func (s *Service) Stop() {
	s.mu.Lock()
	cmd, done := s.cmd, s.done
	s.mu.Unlock()
	if cmd == nil {
		return
	}
	_ = cmd.Process.Signal(os.Interrupt)
	select {
	case <-done:
		return
	case <-time.After(2 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
}
func (s *Service) Start(ctx context.Context, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if s.Running() {
		return errors.New("Sub-Store 已在运行")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		return errors.New("需要 PATH 中可用的 Node.js 24")
	}
	for _, port := range []int{c.Front, c.Back} {
		listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			return fmt.Errorf("Sub-Store 端口 %d 已被占用", port)
		}
		listener.Close()
	}
	data := filepath.Join(s.Root, "data")
	if err = os.MkdirAll(data, 0700); err != nil {
		return err
	}
	dir, err := os.MkdirTemp(s.Root, "run-*")
	if err != nil {
		return err
	}
	if err = s.stage(dir); err != nil {
		os.RemoveAll(dir)
		return err
	}
	cmd := exec.Command(node, filepath.Join(dir, "sub-store.bundle.js"))
	cmd.Dir = dir
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + dir, "LANG=C.UTF-8",
		"SUB_STORE_WORKING_DIR=" + dir, "SUB_STORE_DATA_BASE_PATH=" + data,
		"SUB_STORE_FRONTEND_PATH=" + filepath.Join(dir, "dist"),
		"SUB_STORE_FRONTEND_HOST=127.0.0.1", "SUB_STORE_BACKEND_API_HOST=127.0.0.1",
		"SUB_STORE_FRONTEND_PORT=" + strconv.Itoa(c.Front), "SUB_STORE_BACKEND_API_PORT=" + strconv.Itoa(c.Back),
		"SUB_STORE_CORS_ALLOWED_ORIGINS=" + origin(c.Front), "SUB_STORE_BACKEND_CUSTOM_NAME=YumeBox",
	}
	parentLifetime(cmd)
	s.mu.Lock()
	if s.cmd != nil {
		s.mu.Unlock()
		os.RemoveAll(dir)
		return errors.New("Sub-Store 正在运行")
	}
	if err = cmd.Start(); err != nil {
		s.mu.Unlock()
		os.RemoveAll(dir)
		return err
	}
	done := make(chan struct{})
	s.cmd, s.done = cmd, done
	s.mu.Unlock()
	go func() {
		_ = cmd.Wait()
		os.RemoveAll(dir)
		s.mu.Lock()
		s.cmd = nil
		close(done)
		s.mu.Unlock()
	}()
	if err = ready(ctx, c, done); err != nil {
		s.Stop()
		return err
	}
	if c.Minutes > 0 {
		go func() {
			select {
			case <-done:
				return
			case <-time.After(time.Duration(c.Minutes) * time.Minute):
				_ = cmd.Process.Signal(os.Interrupt)
				select {
				case <-done:
				case <-time.After(2 * time.Second):
					_ = cmd.Process.Kill()
				}
			}
		}()
	}
	return nil
}
func ready(ctx context.Context, c Config, done <-chan struct{}) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	client := http.Client{Timeout: time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("等待 Sub-Store 就绪 · %w", ctx.Err())
		case <-done:
			return errors.New("Sub-Store 已退出，请检查 Node.js 版本与端口")
		case <-ticker.C:
			ok := true
			for _, endpoint := range []string{origin(c.Front) + "/", origin(c.Back) + "/api/utils/env"} {
				req, _ := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
				resp, err := client.Do(req)
				if err != nil {
					ok = false
					break
				}
				resp.Body.Close()
				if resp.StatusCode != 200 {
					ok = false
					break
				}
			}
			if ok {
				return nil
			}
		}
	}
}
