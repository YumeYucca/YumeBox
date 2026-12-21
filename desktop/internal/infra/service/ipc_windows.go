//go:build windows

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"io"
	"unsafe"

	"golang.org/x/sys/windows"
)

const pipeSecurity = "D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GRGW;;;IU)"

type pipeConn struct{ handle windows.Handle }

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

func (c *pipeConn) Close() error { return windows.CloseHandle(c.handle) }

func dialIPC(ctx context.Context) (io.ReadWriteCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString(socketPath())
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(
		name,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		0,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
	if err != nil {
		return nil, errors.Join(ErrUnavailable, err)
	}
	return &pipeConn{handle: handle}, nil
}

func listenPipe() (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(socketPath())
	if err != nil {
		return 0, err
	}
	var attrs *windows.SecurityAttributes
	if sd, sdErr := windows.SecurityDescriptorFromString(pipeSecurity); sdErr == nil {
		attrs = &windows.SecurityAttributes{
			Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
			SecurityDescriptor: sd,
		}
	}
	return windows.CreateNamedPipe(
		name,
		windows.PIPE_ACCESS_DUPLEX,
		windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT,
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
