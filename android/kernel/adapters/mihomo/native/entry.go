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

// Package main is built as libmihomocore.so (a Shell ABI v3 kernel adapter).
// The PIE shell owns arguments, the CHANNEL config/TUN handoff and the
// protect/owner RPC; this adapter parses the compiled config, installs mihomo's
// hooks and runs the core.
package main

/*
#cgo CFLAGS: -I${SRCDIR}/../../../abi
#include <stdint.h>
#include <stddef.h>
#include <stdbool.h>
#include <stdlib.h>
#include "kernel_abi.h"

static KernelDescriptor kernel_descriptor_storage;

static bool kernel_host_valid_size(const KernelHost *host) {
    return host != NULL && host->size >= (uint32_t)offsetof(KernelHost, controller_http);
}

static bool kernel_host_has_http_controller(const KernelHost *host) {
    return host != NULL && host->size >= (uint32_t)sizeof(KernelHost);
}

static const KernelDescriptor *kernel_init_descriptor(
    const char *runtime, const char *version, uint32_t extra_capabilities) {
    kernel_descriptor_storage.abi_version = KERNEL_ABI_VERSION;
    kernel_descriptor_storage.size = (uint32_t)sizeof(KernelDescriptor);
    kernel_descriptor_storage.runtime = runtime;
    kernel_descriptor_storage.version = version;
    kernel_descriptor_storage.capabilities =
        KERNEL_CAP_PREVIEW | KERNEL_CAP_CONFIG_TEST | KERNEL_CAP_UID_RULES |
        KERNEL_CAP_UNIX_CONTROLLER | KERNEL_CAP_HTTP_CONTROLLER |
        KERNEL_CAP_CONFIG_PASSTHROUGH | KERNEL_CAP_PROFILE_POLICY |
        extra_capabilities;
    return &kernel_descriptor_storage;
}

static bool kernel_host_has_protect(const KernelHost *host) {
    return host != NULL && host->protect != NULL;
}

static bool kernel_host_has_resolve_owner(const KernelHost *host) {
    return host != NULL && host->resolve_owner != NULL;
}

static bool kernel_host_protect(const KernelHost *host, int32_t fd) {
    return host != NULL && host->protect != NULL && host->protect(host->ctx, fd);
}

static int32_t kernel_host_resolve_owner(const KernelHost *host, int32_t protocol,
    const uint8_t *src_ip, size_t src_len, uint16_t src_port,
    const uint8_t *dst_ip, size_t dst_len, uint16_t dst_port,
    char *package, size_t package_capacity) {
    if (host == NULL || host->resolve_owner == NULL) {
        return -1;
    }
    return host->resolve_owner(host->ctx, protocol, src_ip, src_len, src_port,
        dst_ip, dst_len, dst_port, package, package_capacity);
}

static void kernel_host_fatal(const KernelHost *host, const char *message) {
    if (host != NULL && host->fatal != NULL) {
        host->fatal(host->ctx, message);
    }
}
*/
import "C"

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/metacubex/mihomo/constant"
)

type options struct {
	home              string
	controller        string
	controllerHttp    string
	controllerSecret  string
	gateway           string
	dns               string
	mode              string
	configPath        string
	managedTun        string
	sdk               int
	tunFd             int
	test              bool
	configPassthrough bool
	hasManagedTun     bool
}

// hostBindings adapts the C host callbacks into Go closures shared with hooks.go.
type hostBindings struct {
	protect      func(fd int) error
	resolveOwner func(protocol int, srcIP []byte, srcPort uint16, dstIP []byte, dstPort uint16) (int, string)
}

var (
	descriptorOnce    sync.Once
	descriptorRuntime *C.char
	descriptorVersion *C.char
	descriptorPtr     *C.KernelDescriptor
)

//export kernel_descriptor
func kernel_descriptor() *C.KernelDescriptor {
	descriptorOnce.Do(func() {
		descriptorRuntime = C.CString("mihomo")
		descriptorVersion = C.CString(constant.Version)
		descriptorPtr = C.kernel_init_descriptor(
			descriptorRuntime,
			descriptorVersion,
			C.uint32_t(descriptorExtraCapabilities),
		)
	})
	return descriptorPtr
}

//export kernel_run
func kernel_run(host *C.KernelHost, argc C.int32_t, argv **C.char) C.int32_t {
	if host == nil {
		fmt.Fprintln(os.Stderr, "kernel: mihomo: missing host ABI")
		return 127
	}
	if !C.kernel_host_valid_size(host) {
		reportFatal(host, "host ABI buffer is smaller than expected")
		return 127
	}

	opts := optionsFromHost(host)
	opts.readArgs(unsafe.Slice(argv, int(argc)))
	rawConfig := hostConfig(host)

	// SetHomeDir must precede config.Parse: geo paths resolve through constant.Path.
	if opts.home != "" {
		cleanHome := filepath.Clean(opts.home)
		constant.SetHomeDir(cleanHome)
	}

	if opts.test {
		if err := testConfig(opts, rawConfig); err != nil {
			reportFatal(host, err.Error())
			return 1
		}
		return 0
	}
	if err := run(opts, hostBindingsFromHost(host), rawConfig); err != nil {
		reportFatal(host, err.Error())
		return 1
	}
	return 0
}

func (opts *options) readArgs(argv []*C.char) {
	for i := 1; i < len(argv); i++ {
		flag := hostString(argv[i])
		switch flag {
		case C.KERNEL_CONFIG_PASSTHROUGH_FLAG:
			opts.configPassthrough = true
		case "--home", "--controller", "--controller-http", "--controller-secret",
			"--gateway", "--dns", "--mode", "--config", "--sdk", "--managed-tun", "--host-library", "--profile-dir":
			i++
			if i >= len(argv) {
				return // the shell validates the arguments before calling us
			}
			if flag == "--managed-tun" {
				opts.managedTun = hostString(argv[i])
				opts.hasManagedTun = true
			}
		}
	}
}

func hostString(value *C.char) string {
	if value == nil {
		return ""
	}
	return C.GoString(value)
}

func hostConfig(host *C.KernelHost) []byte {
	if host.config == nil || host.config_len == 0 {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(host.config), C.int(host.config_len))
}

func optionsFromHost(host *C.KernelHost) options {
	opts := options{
		home:       hostString(host.home),
		controller: hostString(host.controller_sock),
		gateway:    hostString(host.gateway),
		dns:        hostString(host.dns),
		mode:       hostString(host.mode),
		configPath: hostString(host.config_path),
		sdk:        int(host.sdk),
		tunFd:      int(host.tun_fd),
		test:       hostString(host.mode) == "test",
	}
	if C.kernel_host_has_http_controller(host) {
		opts.controllerHttp = hostString(host.controller_http)
		opts.controllerSecret = hostString(host.controller_secret)
	}
	return opts
}

func hostBindingsFromHost(host *C.KernelHost) hostBindings {
	// KERNEL_OWNER_PACKAGE_CAPACITY in kernel_abi.h.
	const ownerPackageCapacity = 256
	bindings := hostBindings{}
	if C.kernel_host_has_protect(host) {
		bindings.protect = func(fd int) error {
			if C.kernel_host_protect(host, C.int32_t(fd)) {
				return nil
			}
			return fmt.Errorf("VpnService rejected socket")
		}
	}
	if C.kernel_host_has_resolve_owner(host) {
		bindings.resolveOwner = func(protocol int, srcIP []byte, srcPort uint16, dstIP []byte, dstPort uint16) (int, string) {
			var src [16]C.uint8_t
			var dst [16]C.uint8_t
			for index := range srcIP {
				src[index] = C.uint8_t(srcIP[index])
			}
			for index := range dstIP {
				dst[index] = C.uint8_t(dstIP[index])
			}
			var pkg [ownerPackageCapacity]byte
			uid := C.kernel_host_resolve_owner(
				host,
				C.int32_t(protocol),
				&src[0], C.size_t(len(srcIP)), C.uint16_t(srcPort),
				&dst[0], C.size_t(len(dstIP)), C.uint16_t(dstPort),
				(*C.char)(unsafe.Pointer(&pkg[0])), C.size_t(len(pkg)),
			)
			if uid < 0 {
				return -1, ""
			}
			return int(uid), C.GoString((*C.char)(unsafe.Pointer(&pkg[0])))
		}
	}
	return bindings
}

// main is intentionally empty: -buildmode=c-shared initializes the Go runtime at dlopen time,
// then the PIE shell enters through kernel_run.
func main() {}

// testConfig implements --test: parse only. Wording and exit codes are a contract with
// ProfileConfigTester.kt.
func testConfig(opts options, rawConfig []byte) error {
	if opts.configPath == "" {
		return fmt.Errorf("--test requires --config")
	}
	if opts.home == "" {
		// Without a home the geo databases resolve to a cwd path where nothing exists, and a
		// valid config is reported as failing.
		return fmt.Errorf("--test requires --home")
	}
	if _, err := parseConfigForTest(rawConfig); err != nil {
		return fmt.Errorf("configuration file %s test failed: %v", opts.configPath, err)
	}

	fmt.Fprintln(os.Stdout, "configuration file", opts.configPath, "test is successful")
	return nil
}

func reportFatal(host *C.KernelHost, message string) {
	if host != nil {
		cMessage := C.CString(message)
		C.kernel_host_fatal(host, cMessage)
		C.free(unsafe.Pointer(cMessage))
	} else {
		fmt.Fprintf(os.Stderr, "kernel: mihomo: %s\n", message)
	}
}
