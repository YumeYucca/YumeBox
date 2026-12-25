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

//go:build windows

package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const maxConcurrentIPC = 32

// CreateFileW also requires FILE_READ_ATTRIBUTES when opening the pipe.
// GENERIC_WRITE would grant FILE_CREATE_PIPE_INSTANCE to interactive users.
const pipeClientAccess = windows.FILE_READ_DATA | windows.FILE_WRITE_DATA |
	windows.FILE_READ_ATTRIBUTES | windows.READ_CONTROL | windows.SYNCHRONIZE

var pipeSecurity = fmt.Sprintf("O:SYD:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;0x%x;;;IU)", pipeClientAccess)

type pipeConn struct {
	mu            sync.Mutex
	wg            sync.WaitGroup
	handle        windows.Handle
	closed        bool
	readDeadline  time.Time
	writeDeadline time.Time
}

func (c *pipeConn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	c.readDeadline = t
	c.mu.Unlock()
	return nil
}

func (c *pipeConn) SetWriteDeadline(t time.Time) error {
	c.mu.Lock()
	c.writeDeadline = t
	c.mu.Unlock()
	return nil
}

func (c *pipeConn) beginIO(write bool) (windows.Handle, time.Time, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return 0, time.Time{}, os.ErrClosed
	}
	c.wg.Add(1)
	if write {
		return c.handle, c.writeDeadline, nil
	}
	return c.handle, c.readDeadline, nil
}

func waitOverlapped(h windows.Handle, ov *windows.Overlapped, deadline time.Time) (uint32, error) {
	waitMs := uint32(windows.INFINITE)
	if !deadline.IsZero() {
		rem := time.Until(deadline)
		if rem <= 0 {
			_ = windows.CancelIoEx(h, ov)
			var n uint32
			_ = windows.GetOverlappedResult(h, ov, &n, true)
			return n, os.ErrDeadlineExceeded
		}
		waitMs = max(1, uint32(rem.Milliseconds()))
	}
	event, err := windows.WaitForSingleObject(ov.HEvent, waitMs)
	if err != nil {
		_ = windows.CancelIoEx(h, ov)
		var n uint32
		_ = windows.GetOverlappedResult(h, ov, &n, true)
		return n, err
	}
	if event == uint32(windows.WAIT_TIMEOUT) {
		_ = windows.CancelIoEx(h, ov)
		var n uint32
		_ = windows.GetOverlappedResult(h, ov, &n, true)
		return n, os.ErrDeadlineExceeded
	}
	var n uint32
	err = windows.GetOverlappedResult(h, ov, &n, false)
	return n, err
}

func (c *pipeConn) Read(p []byte) (int, error) {
	h, deadline, err := c.beginIO(false)
	if err != nil {
		return 0, err
	}
	defer c.wg.Done()
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(ev)
	ov := windows.Overlapped{HEvent: ev}
	var n uint32
	err = windows.ReadFile(h, p, &n, &ov)
	if errors.Is(err, windows.ERROR_IO_PENDING) {
		n, err = waitOverlapped(h, &ov, deadline)
	}
	if err != nil {
		if errors.Is(err, windows.ERROR_BROKEN_PIPE) || errors.Is(err, windows.ERROR_PIPE_NOT_CONNECTED) {
			return int(n), io.EOF
		}
		return int(n), err
	}
	return int(n), nil
}

func (c *pipeConn) Write(p []byte) (int, error) {
	h, deadline, err := c.beginIO(true)
	if err != nil {
		return 0, err
	}
	defer c.wg.Done()
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(ev)
	written := 0
	for len(p) > 0 {
		if err := windows.ResetEvent(ev); err != nil {
			return written, err
		}
		ov := windows.Overlapped{HEvent: ev}
		var n uint32
		err = windows.WriteFile(h, p, &n, &ov)
		if errors.Is(err, windows.ERROR_IO_PENDING) {
			n, err = waitOverlapped(h, &ov, deadline)
		}
		if err != nil {
			return written, err
		}
		if n == 0 {
			return written, io.ErrShortWrite
		}
		written += int(n)
		p = p[n:]
	}
	return written, nil
}

func (c *pipeConn) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	h := c.handle
	_ = windows.CancelIoEx(h, nil)
	c.mu.Unlock()
	// Wait for all in-flight overlapped I/O to observe cancellation before
	// closing the handle, preventing Windows handle-value reuse races.
	c.wg.Wait()
	return windows.CloseHandle(h)
}

func dialIPC(ctx context.Context) (io.ReadWriteCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString(socketPath())
	if err != nil {
		return nil, err
	}
	for attempt := 0; ; attempt++ {
		handle, err := windows.CreateFile(name, pipeClientAccess,
			0, nil, windows.OPEN_EXISTING,
			windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION|windows.FILE_FLAG_OVERLAPPED, 0)
		if errors.Is(err, windows.ERROR_PIPE_BUSY) && attempt < 10 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(20 * time.Millisecond):
				continue
			}
		}
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return nil, fmt.Errorf("当前用户无权连接内核服务 · %w", err)
		}
		if err != nil {
			return nil, errors.Join(ErrUnavailable, err)
		}
		// Authenticate the server before disclosing the user's token.
		sd, err := windows.GetSecurityInfo(handle, windows.SE_KERNEL_OBJECT, windows.OWNER_SECURITY_INFORMATION)
		if err != nil {
			windows.CloseHandle(handle)
			return nil, err
		}
		owner, _, err := sd.Owner()
		if err != nil || owner == nil || !owner.IsWellKnown(windows.WinLocalSystemSid) {
			windows.CloseHandle(handle)
			return nil, errors.New("内核服务身份验证失败")
		}
		return &pipeConn{handle: handle}, nil
	}
}

func listenPipe() (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(socketPath())
	if err != nil {
		return 0, err
	}
	sd, err := windows.SecurityDescriptorFromString(pipeSecurity)
	if err != nil {
		return 0, err
	}
	attrs := &windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: sd,
	}
	return windows.CreateNamedPipe(
		name,
		windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_OVERLAPPED,
		windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT|windows.PIPE_REJECT_REMOTE_CLIENTS,
		windows.PIPE_UNLIMITED_INSTANCES,
		64*1024,
		64*1024,
		0,
		attrs,
	)
}

func acceptPipe(ctx context.Context, pipe windows.Handle) error {
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(ev)
	ov := windows.Overlapped{HEvent: ev}
	err = windows.ConnectNamedPipe(pipe, &ov)
	if err == nil || errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		return nil
	}
	if !errors.Is(err, windows.ERROR_IO_PENDING) {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = windows.CancelIoEx(pipe, &ov) })
	defer stop()
	if _, err := windows.WaitForSingleObject(ev, windows.INFINITE); err != nil {
		return err
	}
	var n uint32
	if err := windows.GetOverlappedResult(pipe, &ov, &n, false); err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		return err
	}
	return nil
}

func serveIPC(ctx context.Context, handle func(io.ReadWriteCloser)) error {
	var (
		mu     sync.Mutex
		active = make(map[*pipeConn]struct{})
	)
	closeActive := func() {
		mu.Lock()
		conns := make([]*pipeConn, 0, len(active))
		for c := range active {
			conns = append(conns, c)
		}
		mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	}
	defer closeActive()
	stop := context.AfterFunc(ctx, closeActive)
	defer stop()
	slots := make(chan struct{}, maxConcurrentIPC)
	for ctx.Err() == nil {
		pipe, err := listenPipe()
		if err != nil {
			return err
		}
		if err := acceptPipe(ctx, pipe); err != nil {
			_ = windows.CloseHandle(pipe)
			if ctx.Err() != nil {
				return nil
			}
			continue
		}
		select {
		case slots <- struct{}{}:
		default:
			_ = windows.CloseHandle(pipe)
			continue
		}
		conn := &pipeConn{handle: pipe}
		mu.Lock()
		if ctx.Err() != nil {
			mu.Unlock()
			_ = conn.Close()
			<-slots
			return nil
		}
		active[conn] = struct{}{}
		mu.Unlock()
		go func(c *pipeConn) {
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
	return nil
}
