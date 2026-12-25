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
	closeEv       windows.Handle
	closed        bool
	readDeadline  time.Time
	writeDeadline time.Time
}

func newPipeConn(handle windows.Handle) (*pipeConn, error) {
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return nil, err
	}
	return &pipeConn{handle: handle, closeEv: ev}, nil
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

func (c *pipeConn) beginIO(write bool) (windows.Handle, windows.Handle, time.Time, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return 0, 0, time.Time{}, os.ErrClosed
	}
	c.wg.Add(1)
	if write {
		return c.handle, c.closeEv, c.writeDeadline, nil
	}
	return c.handle, c.closeEv, c.readDeadline, nil
}

func cancelAndDrain(h windows.Handle, ov *windows.Overlapped) {
	_ = windows.CancelIoEx(h, ov)
	var n uint32
	_ = windows.GetOverlappedResult(h, ov, &n, true)
}

func waitOverlapped(h windows.Handle, ov *windows.Overlapped, closeEv windows.Handle, deadline time.Time) (uint32, error) {
	waitMs := uint32(windows.INFINITE)
	if !deadline.IsZero() {
		rem := time.Until(deadline)
		if rem <= 0 {
			cancelAndDrain(h, ov)
			return 0, os.ErrDeadlineExceeded
		}
		waitMs = max(1, uint32(rem.Milliseconds()))
	}
	handles := [2]windows.Handle{ov.HEvent, closeEv}
	event, err := windows.WaitForMultipleObjects(handles[:], false, waitMs)
	if err != nil {
		cancelAndDrain(h, ov)
		return 0, err
	}
	switch event {
	case uint32(windows.WAIT_OBJECT_0):
		var n uint32
		err = windows.GetOverlappedResult(h, ov, &n, false)
		return n, err
	case uint32(windows.WAIT_OBJECT_0) + 1:
		cancelAndDrain(h, ov)
		return 0, os.ErrClosed
	case uint32(windows.WAIT_TIMEOUT):
		cancelAndDrain(h, ov)
		return 0, os.ErrDeadlineExceeded
	default:
		cancelAndDrain(h, ov)
		return 0, errors.New("pipe wait failed")
	}
}

func (c *pipeConn) Read(p []byte) (int, error) {
	h, closeEv, deadline, err := c.beginIO(false)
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
		n, err = waitOverlapped(h, &ov, closeEv, deadline)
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
	h, closeEv, deadline, err := c.beginIO(true)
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
			n, err = waitOverlapped(h, &ov, closeEv, deadline)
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
	h, closeEv := c.handle, c.closeEv
	_ = windows.SetEvent(closeEv)
	_ = windows.CancelIoEx(h, nil)
	c.mu.Unlock()
	// Wait for all in-flight overlapped I/O to drain before closing handles,
	// preventing both Close/Read deadlocks and Windows handle-reuse races.
	c.wg.Wait()
	_ = windows.CloseHandle(closeEv)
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
		conn, err := newPipeConn(handle)
		if err != nil {
			windows.CloseHandle(handle)
			return nil, err
		}
		return conn, nil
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

func acceptPipe(ctx context.Context, pipe windows.Handle, stopEv windows.Handle) error {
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
	handles := [2]windows.Handle{ev, stopEv}
	event, err := windows.WaitForMultipleObjects(handles[:], false, windows.INFINITE)
	if err != nil {
		cancelAndDrain(pipe, &ov)
		return err
	}
	if event == uint32(windows.WAIT_OBJECT_0) {
		var n uint32
		if err := windows.GetOverlappedResult(pipe, &ov, &n, false); err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
			return err
		}
		return nil
	}
	cancelAndDrain(pipe, &ov)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return os.ErrClosed
}

func serveIPC(ctx context.Context, handle func(io.ReadWriteCloser)) error {
	stopEv, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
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
	watcherDone := make(chan struct{})
	watchStop := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			_ = windows.SetEvent(stopEv)
			closeActive()
		case <-watchStop:
		}
	}()
	defer func() {
		close(watchStop)
		<-watcherDone
		closeActive()
		_ = windows.CloseHandle(stopEv)
	}()
	slots := make(chan struct{}, maxConcurrentIPC)
	for ctx.Err() == nil {
		pipe, err := listenPipe()
		if err != nil {
			return err
		}
		if err := acceptPipe(ctx, pipe, stopEv); err != nil {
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
		conn, err := newPipeConn(pipe)
		if err != nil {
			_ = windows.CloseHandle(pipe)
			<-slots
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
