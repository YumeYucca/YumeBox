// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"golang.org/x/sys/unix"
)

// Only the administrator-installed helper may be presented for elevation.
func TunAvailable(assets string) bool {
	if assets != "/opt/yumebox-desktop" || os.Geteuid() == 0 {
		return false
	}
	for _, path := range []string{"/opt", assets, filepath.Join(assets, "yumebox-service"), "/usr/bin/pkexec", "/usr/bin/ip"} {
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0022 != 0 || info.Mode().Perm()&0111 == 0 || info.Sys().(*syscall.Stat_t).Uid != 0 {
			return false
		}
	}
	_, err := os.Stat("/dev/net/tun")
	return err == nil
}
func OpenTun(ctx context.Context, assets string, opts storage.TunnelSettings) (Tunnel, error) {
	if !TunAvailable(assets) {
		return nil, errors.New("请使用已安装的 Linux 系统包并确认 polkit、iproute2 和 TUN 可用")
	}
	return launchService(ctx, exec.Command("/usr/bin/pkexec", filepath.Join(assets, "yumebox-service")), opts)
}

type tunnel struct {
	conn   *net.UnixConn
	file   *os.File
	done   chan struct{}
	result error
}

func launchService(ctx context.Context, cmd *exec.Cmd, opts storage.TunnelSettings) (Tunnel, error) {
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	child := os.NewFile(uintptr(pair[1]), "service")
	defer child.Close()
	parent := os.NewFile(uintptr(pair[0]), "desktop")
	conn, err := net.FileConn(parent)
	parent.Close()
	if err != nil {
		return nil, err
	}
	t := &tunnel{conn: conn.(*net.UnixConn), done: make(chan struct{})}
	cmd.Stdin = child
	if err = cmd.Start(); err != nil {
		conn.Close()
		return nil, err
	}
	child.Close()
	go func() { t.result = cmd.Wait(); close(t.done) }()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	options := []byte{1, 0, byte(opts.MTU >> 8), byte(opts.MTU)}
	if opts.IPv6 {
		options[1] = 1
	}
	if _, err := conn.Write(options); err != nil {
		t.Close()
		return nil, err
	}
	var data [1]byte
	oob := make([]byte, unix.CmsgSpace(4))
	n, size, _, _, err := t.conn.ReadMsgUnix(data[:], oob)
	if err != nil || n != 1 || data[0] != 'F' {
		t.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("TUN 授权已取消或设备创建失败")
	}
	headers, err := unix.ParseSocketControlMessage(oob[:size])
	if err != nil || len(headers) != 1 {
		t.Close()
		return nil, errors.New("TUN 描述符缺失")
	}
	fds, err := unix.ParseUnixRights(&headers[0])
	if err != nil || len(fds) != 1 {
		for _, fd := range fds {
			unix.Close(fd)
		}
		t.Close()
		return nil, errors.New("TUN 描述符无效")
	}
	t.file = os.NewFile(uintptr(fds[0]), "yume0")
	return t, nil
}
func (t *tunnel) Attach(cmd *exec.Cmd) { cmd.ExtraFiles = []*os.File{t.file} }
func (t *tunnel) Activate(ctx context.Context, pid int) error {
	info, err := os.ReadFile(fmt.Sprintf("/proc/%d/fdinfo/3", pid))
	if err != nil || !bytes.Contains(info, []byte("yume0")) {
		return errors.New("内核未持有 TUN 设备")
	}
	stop := context.AfterFunc(ctx, func() { t.conn.Close() })
	defer stop()
	t.conn.SetDeadline(time.Now().Add(20 * time.Second))
	if _, err = t.conn.Write([]byte{'A'}); err != nil {
		return err
	}
	var reply [1]byte
	if _, err = t.conn.Read(reply[:]); err != nil || reply[0] != 'R' {
		return errors.New("无法应用 TUN 路由，请检查现有路由策略")
	}
	return nil
}
func (t *tunnel) Done() <-chan struct{} { return t.done }
func (t *tunnel) Close() error {
	t.conn.Close()
	if t.file != nil {
		t.file.Close()
	}
	select {
	case <-t.done:
		return t.result
	case <-time.After(5 * time.Second):
		return errors.New("等待 TUN 服务结束超时")
	}
}
