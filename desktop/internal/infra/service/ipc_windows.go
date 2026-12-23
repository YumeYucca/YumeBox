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
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// CreateFileW also requires FILE_READ_ATTRIBUTES when opening the pipe.
// GENERIC_WRITE would grant FILE_CREATE_PIPE_INSTANCE to interactive users.
const pipeClientAccess = windows.FILE_READ_DATA | windows.FILE_WRITE_DATA |
	windows.FILE_READ_ATTRIBUTES | windows.READ_CONTROL | windows.SYNCHRONIZE

var pipeSecurity = fmt.Sprintf("O:SYD:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;0x%x;;;IU)", pipeClientAccess)

type pipeConn struct {
	handle windows.Handle
	once   sync.Once
}

func (c *pipeConn) Read(p []byte) (int, error) {
	var n uint32
	err := windows.ReadFile(c.handle, p, &n, nil)
	if err != nil {
		if errors.Is(err, windows.ERROR_BROKEN_PIPE) || errors.Is(err, windows.ERROR_PIPE_NOT_CONNECTED) {
			return int(n), io.EOF
		}
		return int(n), err
	}
	return int(n), nil
}

func (c *pipeConn) Write(p []byte) (int, error) {
	written := 0
	for len(p) > 0 {
		var n uint32
		if err := windows.WriteFile(c.handle, p, &n, nil); err != nil {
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
	var err error
	c.once.Do(func() {
		_ = windows.CancelIoEx(c.handle, nil)
		err = windows.CloseHandle(c.handle)
	})
	return err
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
			0, nil, windows.OPEN_EXISTING, windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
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
		windows.PIPE_ACCESS_DUPLEX,
		windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT|windows.PIPE_REJECT_REMOTE_CLIENTS,
		windows.PIPE_UNLIMITED_INSTANCES,
		64*1024,
		64*1024,
		0,
		attrs,
	)
}

func serveIPC(ctx context.Context, handle func(io.ReadWriteCloser)) error {
	for ctx.Err() == nil {
		pipe, err := listenPipe()
		if err != nil {
			return err
		}
		connected := make(chan error, 1)
		go func(h windows.Handle) { connected <- windows.ConnectNamedPipe(h, nil) }(pipe)
		select {
		case <-ctx.Done():
			_ = windows.CloseHandle(pipe)
			return nil
		case err := <-connected:
			if err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
				_ = windows.CloseHandle(pipe)
				if ctx.Err() != nil {
					return nil
				}
				continue
			}
		}
		go func(h windows.Handle) {
			defer windows.CloseHandle(h)
			if ctx.Err() != nil {
				return
			}
			handle(&pipeConn{handle: h})
		}(pipe)
	}
	return nil
}
