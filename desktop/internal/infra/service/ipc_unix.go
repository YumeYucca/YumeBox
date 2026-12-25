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

//go:build !windows

package service

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
)

const maxConcurrentIPC = 32

func dialIPC(ctx context.Context) (io.ReadWriteCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", socketPath())
	if err != nil {
		return nil, errors.Join(ErrUnavailable, err)
	}
	// Authenticate the privileged service process before disclosing the user's token.
	if uid, ok := peerUID(conn); !ok || uid != 0 {
		_ = conn.Close()
		return nil, errors.New("内核服务身份验证失败")
	}
	return conn, nil
}

func serveIPC(ctx context.Context, handle func(io.ReadWriteCloser)) error {
	path := socketPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	_ = os.Remove(path)
	listener, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	var (
		mu     sync.Mutex
		active = make(map[net.Conn]struct{})
	)
	closeActive := func() {
		mu.Lock()
		for c := range active {
			_ = c.Close()
		}
		mu.Unlock()
	}
	defer func() {
		_ = listener.Close()
		closeActive()
		_ = os.Remove(path)
	}()
	if err := os.Chmod(path, 0o666); err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		_ = listener.Close()
		closeActive()
	}()
	slots := make(chan struct{}, maxConcurrentIPC)
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		select {
		case slots <- struct{}{}:
		default:
			_ = conn.Close()
			continue
		}
		mu.Lock()
		if ctx.Err() != nil {
			mu.Unlock()
			_ = conn.Close()
			<-slots
			return nil
		}
		active[conn] = struct{}{}
		mu.Unlock()
		go func(c net.Conn) {
			defer func() {
				mu.Lock()
				delete(active, c)
				mu.Unlock()
				_ = c.Close()
				<-slots
			}()
			handle(c)
		}(conn)
	}
}
