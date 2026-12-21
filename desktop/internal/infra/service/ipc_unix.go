//go:build !windows

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
)

func dialIPC(ctx context.Context) (io.ReadWriteCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", socketPath())
	if err != nil {
		return nil, errors.Join(ErrUnavailable, err)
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
	defer func() {
		_ = listener.Close()
		_ = os.Remove(path)
	}()
	if err := os.Chmod(path, 0o666); err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		_ = listener.Close()
	}()
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		go func() {
			defer conn.Close()
			handle(conn)
		}()
	}
}
