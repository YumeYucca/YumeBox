// Command override-wasi runs the shared compiler in wazero's interpreter.
// It owns the guest's I/O capabilities and does not publish the result.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"yumebox/profileyaml"
)

const (
	maxGuestIO         = 32 << 20
	maxFetchIO         = 2 << 20
	maxWasmBytes       = 24 << 20
	routerMemoryTarget = 96 << 20
)

type hostIO struct {
	result []byte
	allow  netip.AddrPort
}

func (h *hostIO) call(ctx context.Context, module api.Module, mode, ptr, length uint32) uint64 {
	var result []byte
	var err error
	input, ok := module.Memory().Read(ptr, length)
	switch {
	case length > maxGuestIO || !ok:
		err = errors.New("override host input exceeds its memory or size limit")
	case mode < 4:
		result, err = profileyaml.Convert(input, [...]string{"profile", "override", "parse", "marshal"}[mode])
	case mode == 4:
		result, err = h.fetch(ctx, input)
	case mode == 5:
		result, err = profileyaml.Convert(input, "host")
	default:
		err = errors.New("unknown override host operation")
	}
	if len(result) > maxGuestIO {
		err = errors.New("override host output exceeds its size limit")
	}
	h.result = result
	if err != nil {
		h.result = []byte(err.Error())
		return 1<<32 | uint64(len(h.result))
	}
	return uint64(len(h.result))
}

func (h *hostIO) take(_ context.Context, module api.Module, ptr, length uint32) uint32 {
	result := h.result
	h.result = nil
	if int(length) != len(result) || !module.Memory().Write(ptr, result) {
		return 1
	}
	return 0
}

func (h *hostIO) fetch(ctx context.Context, input []byte) ([]byte, error) {
	var request struct {
		Host    string
		Port    uint16
		Request string
	}
	if len(input) > maxFetchIO {
		return nil, errors.New("fetch request exceeds host limit")
	}
	if err := json.Unmarshal(input, &request); err != nil {
		return nil, err
	}
	address, err := netip.ParseAddr(request.Host)
	if err != nil || !h.allow.IsValid() || netip.AddrPortFrom(address, request.Port) != h.allow {
		return nil, errors.New("fetch endpoint is not permitted by the override host")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(request.Host, strconv.Itoa(int(request.Port))))
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	if _, err := io.WriteString(conn, request.Request); err != nil {
		return nil, err
	}
	return readBounded(conn, maxFetchIO)
}

type cappedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, errors.New("override guest output exceeds its size limit")
	}
	return b.Buffer.Write(p)
}

func readBounded(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = errors.New("override host input exceeds its size limit")
	}
	return data, err
}

func compile(ctx context.Context, wasm, request []byte, allow netip.AddrPort) ([]byte, error) {
	cfg := wazero.NewRuntimeConfigInterpreter().WithCloseOnContextDone(true).WithMemoryLimitPages(2048)
	rt := wazero.NewRuntimeWithConfig(ctx, cfg)
	defer rt.Close(ctx)
	if _, err := wasi_snapshot_preview1.Instantiate(ctx, rt); err != nil {
		return nil, err
	}
	bridge := &hostIO{allow: allow}
	if _, err := rt.NewHostModuleBuilder("yumebox_override_v1").
		NewFunctionBuilder().WithFunc(bridge.call).Export("host_io").
		NewFunctionBuilder().WithFunc(bridge.take).Export("host_take").Instantiate(ctx); err != nil {
		return nil, err
	}
	module, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		return nil, err
	}
	// Reclaim interpreter lowering scratch space before YAML projection uses
	// the host heap. The compiled module stays live for this request.
	debug.FreeOSMemory()
	stdout := cappedBuffer{limit: maxGuestIO}
	stderr := cappedBuffer{limit: 1 << 20}
	config := wazero.NewModuleConfig().
		WithArgs("override", "apply").
		WithStdin(bytes.NewReader(request)).
		WithStdout(&stdout).
		WithStderr(&stderr).
		WithRandSource(rand.Reader).
		WithSysWalltime().WithSysNanotime().WithSysNanosleep()
	if _, err := rt.InstantiateModule(ctx, module, config); err != nil {
		return nil, fmt.Errorf("override guest: %w\n%s", err, stderr.Bytes())
	}
	if _, err := os.Stderr.Write(stderr.Bytes()); err != nil {
		return nil, err
	}
	return stdout.Bytes(), nil
}

func run() error {
	guest := flag.String("guest", "", "path to the wasm32-wasip1 compiler")
	fetch := flag.String("allow-fetch", "", "optional single literal IP:port for script fetch")
	flag.Parse()
	var allow netip.AddrPort
	if *fetch != "" {
		address, err := netip.ParseAddrPort(*fetch)
		if err != nil {
			return err
		}
		allow = address
	}
	file, err := os.Open(*guest)
	if err != nil {
		return err
	}
	defer file.Close()
	wasm, err := readBounded(file, maxWasmBytes)
	if err != nil {
		return err
	}
	request, err := readBounded(os.Stdin, maxGuestIO)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := compile(ctx, wasm, request, allow)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(out)
	return err
}

func main() {
	// Give the Go allocator a router-sized target while honoring an explicit
	// GOMEMLIMIT selected by the host.
	if _, configured := os.LookupEnv("GOMEMLIMIT"); !configured {
		debug.SetMemoryLimit(routerMemoryTarget)
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
