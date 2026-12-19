// SPDX-License-Identifier: AGPL-3.0-only
// Package main owns one temporary, nonpersistent Linux TUN. It never receives
// a path, application configuration, or executable from the GUI. The inherited
// socket is the lifetime of the route lease.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const device = "yume0"
const table = "20246"
const priority = "12046"

func main() {
	if err := serve(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func ip(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/ip", args...)
	cmd.Env = []string{"LC_ALL=C", "PATH=/usr/bin:/bin"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ip: %w: %s", err, out)
	}
	return strings.TrimSpace(string(out)), nil
}
func serve() (result error) {
	if os.Geteuid() != 0 || len(os.Args) != 1 {
		return errors.New("requires polkit authorization")
	}
	peer, err := unix.GetsockoptUcred(0, unix.SOL_SOCKET, unix.SO_PEERCRED)
	if err != nil {
		return err
	}
	uid := strconv.FormatUint(uint64(peer.Uid), 10)
	if uid != os.Getenv("PKEXEC_UID") {
		return errors.New("unexpected caller")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt, syscall.SIGHUP)
	defer cancel()
	var options [4]byte
	if err := os.Stdin.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil && !errors.Is(err, os.ErrNoDeadline) {
		return err
	}
	if _, err := io.ReadFull(os.Stdin, options[:]); err != nil {
		return err
	}
	_ = os.Stdin.SetReadDeadline(time.Time{})
	mtu := int(options[2])<<8 | int(options[3])
	if options[0] != 1 || options[1] > 1 || mtu < 1280 || mtu > 9000 {
		return errors.New("invalid TUN options")
	}
	dual := options[1] == 1
	request := make(chan byte, 1)
	go func() {
		defer cancel()
		var data [1]byte
		if _, err := io.ReadFull(os.Stdin, data[:]); err != nil || data[0] != 'A' {
			return
		}
		request <- data[0]
		_, _ = os.Stdin.Read(data[:])
	}()
	fd, err := unix.Open("/dev/net/tun", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	ifr, err := unix.NewIfreq(device)
	if err != nil {
		return err
	}
	ifr.SetUint16(unix.IFF_TUN | unix.IFF_NO_PI | unix.IFF_TUN_EXCL)
	if err = unix.IoctlIfreq(fd, unix.TUNSETIFF, ifr); err != nil {
		return err
	}
	if _, err = ip("addr", "add", "198.18.0.1/30", "dev", device); err != nil {
		return err
	}
	if dual {
		if _, err = ip("-6", "addr", "add", "fdfe:dcba:9876::1/126", "dev", device, "nodad"); err != nil {
			return err
		}
	}
	if _, err = ip("link", "set", "dev", device, "mtu", strconv.Itoa(mtu), "up"); err != nil {
		return err
	}
	if err = unix.Sendmsg(0, []byte{'F'}, unix.UnixRights(fd), nil, unix.MSG_NOSIGNAL); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(45 * time.Second):
		return errors.New("activation timeout")
	case <-request:
	}
	return withRoutes("-4", uid, func() error {
		if dual {
			return withRoutes("-6", uid, func() error { return active(ctx) })
		}
		return active(ctx)
	})
}
func withRoutes(family, uid string, run func() error) (result error) {
	rules, err := ip(family, "rule", "show")
	if err != nil {
		return err
	}
	for _, rule := range strings.Split(rules, "\n") {
		if strings.HasPrefix(rule, priority+":") || strings.Contains(rule, "lookup "+table) {
			return errors.New("routing policy already in use")
		}
	}
	routes, err := ip(family, "route", "show", "table", "all")
	if err != nil {
		return err
	}
	if strings.Contains(routes, "table "+table+" ") {
		return errors.New("routing table already in use")
	}
	if _, err = ip(family, "route", "add", "default", "dev", device, "table", table); err != nil {
		return err
	}
	defer func() {
		_, err := ip(family, "route", "del", "default", "dev", device, "table", table)
		result = errors.Join(result, err)
	}()
	rule := []string{"priority", priority, "uidrange", uid + "-" + uid, "lookup", table}
	if _, err = ip(append([]string{family, "rule", "add"}, rule...)...); err != nil {
		return err
	}
	defer func() {
		_, err := ip(append([]string{family, "rule", "del"}, rule...)...)
		result = errors.Join(result, err)
	}()

	return run()
}
func active(ctx context.Context) error {
	if _, err := os.Stdin.Write([]byte{'R'}); err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}
