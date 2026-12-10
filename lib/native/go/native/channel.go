package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
)

// The client half of the launcher socketpair: config + TUN fd inbound at startup, then multiplexed
// socket owner and VpnService.protect RPCs for the rest of the session. The other half is CoreProcess.kt.
const (
	setupBufSize      = 64 * 1024 // >= the launcher's write chunk (CHUNK)
	ownerReplyBufSize = 4096      // == the launcher's reply buffer (OWNER_QUERY_BUFFER_SIZE)

	opProtect    byte = 0x01
	opOwnerQuery byte = 0x02

	statusFailed byte = 0x00
	statusOk     byte = 0x01
)

// readSetup drains the config; the launcher terminates it with the TUN fd via SCM_RIGHTS.
func readSetup(channelFd int) ([]byte, int, error) {
	payload := make([]byte, 0, setupBufSize)
	buf := make([]byte, setupBufSize)
	oob := make([]byte, syscall.CmsgSpace(4)) // room for exactly one descriptor
	for {
		n, oobn, flags, _, err := syscall.Recvmsg(channelFd, buf, oob, 0)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return nil, -1, err
		}
		fd := parseRightsFd(oob[:oobn])
		// SEQPACKET discards what does not fit; MSG_CTRUNC means the TUN fd itself is gone.
		if flags&(syscall.MSG_TRUNC|syscall.MSG_CTRUNC) != 0 {
			if fd >= 0 {
				_ = syscall.Close(fd)
			}
			return nil, -1, fmt.Errorf("setup datagram truncated (flags=%#x, %d of %d bytes)", flags, n, len(buf))
		}
		if fd >= 0 {
			return payload, fd, nil
		}
		if n == 0 {
			// The fd only arrives last, so EOF first means the handoff broke; treating that as
			// success produced a core with no tun and a default config.
			return nil, -1, fmt.Errorf("channel closed after %d config bytes, before the tun fd arrived", len(payload))
		}
		payload = append(payload, buf[:n]...)
	}
}

// readPreviewSetup receives only the compiled config. Unlike the VPN setup it deliberately has no
// SCM_RIGHTS handling and EOF terminates the handoff, so preview can never acquire a TUN or retain
// a launcher RPC channel.
func readPreviewSetup(channelFd int) ([]byte, error) {
	payload := make([]byte, 0, setupBufSize)
	buf := make([]byte, setupBufSize)
	for {
		n, _, flags, _, err := syscall.Recvmsg(channelFd, buf, nil, 0)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return nil, err
		}
		if flags&(syscall.MSG_TRUNC|syscall.MSG_CTRUNC) != 0 {
			return nil, fmt.Errorf("preview setup datagram truncated (flags=%#x, %d of %d bytes)", flags, n, len(buf))
		}
		if n == 0 {
			return payload, nil
		}
		payload = append(payload, buf[:n]...)
	}
}

type launcherRPC struct {
	fd      int
	nextID  atomic.Uint32
	writeMu sync.Mutex
	mu      sync.Mutex
	broken  bool
	pending map[uint32]chan []byte
	done    chan struct{}
	logOnce sync.Once
}

func newLauncherRPC(fd int) *launcherRPC {
	if fd < 0 {
		return nil
	}
	rpc := &launcherRPC{
		fd:      fd,
		pending: make(map[uint32]chan []byte),
		done:    make(chan struct{}),
	}
	go rpc.readLoop()
	return rpc
}

func (rpc *launcherRPC) readLoop() {
	buf := make([]byte, ownerReplyBufSize)
	defer func() {
		rpc.mu.Lock()
		rpc.broken = true
		for id, ch := range rpc.pending {
			delete(rpc.pending, id)
			close(ch)
		}
		rpc.mu.Unlock()
		close(rpc.done)
	}()

	for {
		n, _, flags, _, err := syscall.Recvmsg(rpc.fd, buf, nil, 0)
		if err == syscall.EINTR {
			continue
		}
		if err != nil || n <= 0 {
			return
		}
		if n < 4 {
			continue
		}
		reqID := binary.BigEndian.Uint32(buf[:4])
		var payload []byte
		if flags&(syscall.MSG_TRUNC|syscall.MSG_CTRUNC) == 0 && n >= 5 {
			payload = append([]byte(nil), buf[4:n]...)
		}

		rpc.mu.Lock()
		ch, ok := rpc.pending[reqID]
		if ok {
			delete(rpc.pending, reqID)
		}
		rpc.mu.Unlock()

		if ok {
			if payload != nil {
				ch <- payload
			}
			close(ch)
		}
	}
}

// request sends a reqID-tagged datagram and waits for its matching reply without holding the write
// lock, allowing protect() and owner queries to run concurrently across both processes.
func (rpc *launcherRPC) request(reqID uint32, request []byte, attachedFd int) ([]byte, error) {
	ch := make(chan []byte, 1)

	rpc.mu.Lock()
	if rpc.broken {
		rpc.mu.Unlock()
		return nil, fmt.Errorf("launcher RPC channel is closed")
	}
	rpc.pending[reqID] = ch
	rpc.mu.Unlock()

	rpc.writeMu.Lock()
	err := sendRequest(rpc.fd, request, attachedFd)
	rpc.writeMu.Unlock()
	if err != nil {
		rpc.mu.Lock()
		delete(rpc.pending, reqID)
		rpc.mu.Unlock()
		return nil, err
	}

	select {
	case reply, ok := <-ch:
		if !ok {
			return nil, fmt.Errorf("launcher RPC channel closed")
		}
		return reply, nil
	case <-rpc.done:
		return nil, fmt.Errorf("launcher RPC channel closed")
	}
}

// socketOwnerQuery asks the launcher which app owns a connection using a compact binary frame:
// [4B reqId][1B op=0x02][1B proto][1B srcLen][srcIP][2B srcPort][1B dstLen][dstIP][2B dstPort].
func socketOwnerQuery(rpc *launcherRPC) ownerQuery {
	if rpc == nil {
		return nil
	}

	report := func(err error) {
		rpc.logOnce.Do(func() {
			fmt.Fprintf(os.Stderr, "socket-owner RPC failed (err=%v); per-app owner lookup disabled\n", err)
		})
	}

	return func(protocol int, source, target net.Addr) (int, string) {
		srcIP, srcPort, ok := extractIPPort(source)
		if !ok {
			return -1, ""
		}
		dstIP, dstPort, ok := extractIPPort(target)
		if !ok || len(srcIP) != len(dstIP) {
			return -1, ""
		}

		reqID := rpc.nextID.Add(1)
		// Max size: 4 (reqId) + 1 (op) + 1 (proto) + 1 + 16 + 2 + 1 + 16 + 2 = 44 bytes
		var stackBuf [44]byte
		buf := stackBuf[:0]
		buf = binary.BigEndian.AppendUint32(buf, reqID)
		buf = append(buf, opOwnerQuery, byte(protocol))
		buf = append(buf, byte(len(srcIP)))
		buf = append(buf, srcIP...)
		buf = binary.BigEndian.AppendUint16(buf, srcPort)
		buf = append(buf, byte(len(dstIP)))
		buf = append(buf, dstIP...)
		buf = binary.BigEndian.AppendUint16(buf, dstPort)

		reply, err := rpc.request(reqID, buf, -1)
		if err != nil {
			report(err)
			return -1, ""
		}
		return decodeSocketOwner(reply)
	}
}

// protect asks VpnService to exempt one core socket from the TUN before it connects.
func (rpc *launcherRPC) protect(fd int) error {
	if rpc == nil {
		return fmt.Errorf("VpnService launcher is unavailable")
	}
	reqID := rpc.nextID.Add(1)
	var req [5]byte
	binary.BigEndian.PutUint32(req[:4], reqID)
	req[4] = opProtect

	reply, err := rpc.request(reqID, req[:], fd)
	if err != nil {
		return err
	}
	if len(reply) < 1 || reply[0] != statusOk {
		return fmt.Errorf("VpnService rejected socket")
	}
	return nil
}

// sendRequest retries the interrupted case the way the receive path does: a datagram send is
// all-or-nothing, so EINTR means nothing left the socket and the RPC is still aligned.
func sendRequest(fd int, request []byte, attachedFd int) error {
	var oob []byte
	if attachedFd >= 0 {
		oob = syscall.UnixRights(attachedFd)
	}
	for {
		if err := syscall.Sendmsg(fd, request, oob, nil, 0); err != syscall.EINTR {
			return err
		}
	}
}

func extractIPPort(addr net.Addr) ([]byte, uint16, bool) {
	var ip net.IP
	var port int
	switch v := addr.(type) {
	case *net.TCPAddr:
		if v == nil || v.IP == nil {
			return nil, 0, false
		}
		ip, port = v.IP, v.Port
	case *net.UDPAddr:
		if v == nil || v.IP == nil {
			return nil, 0, false
		}
		ip, port = v.IP, v.Port
	default:
		return nil, 0, false
	}
	if port <= 0 || port > 65535 {
		return nil, 0, false
	}
	if ip4 := ip.To4(); ip4 != nil {
		return ip4, uint16(port), true
	}
	if ip16 := ip.To16(); ip16 != nil {
		return ip16, uint16(port), true
	}
	return nil, 0, false
}

func decodeSocketOwner(reply []byte) (int, string) {
	if len(reply) < 5 || reply[0] != statusOk {
		return -1, ""
	}
	uid := int(int32(binary.BigEndian.Uint32(reply[1:5])))
	return uid, string(reply[5:])
}

func parseRightsFd(oob []byte) int {
	if len(oob) == 0 {
		return -1
	}
	messages, err := syscall.ParseSocketControlMessage(oob)
	if err != nil {
		return -1
	}
	for i := range messages {
		if fds, err := syscall.ParseUnixRights(&messages[i]); err == nil && len(fds) > 0 {
			return fds[0]
		}
	}
	return -1
}
