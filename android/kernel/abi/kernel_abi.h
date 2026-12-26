/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 */

/*
 * Shell ABI v3: the contract between the PIE shell (libmihomo.so / libpreview.so) and a
 * kernel adapter cdylib. The shell owns process-level setup (arguments, CHANNEL handoff,
 * TUN fd, protect/owner RPC); the adapter owns everything kernel-specific.
 *
 * The wire constants below are also mirrored in CoreProcess.kt (app side) and implemented
 * by the shell. Keep them in sync with that file.
 */

#ifndef YUMEBOX_KERNEL_ABI_H
#define YUMEBOX_KERNEL_ABI_H

#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#define KERNEL_ABI_VERSION 3

/* Channel RPC framing shared with CoreProcess.kt. */
#define KERNEL_CHANNEL_SETUP_CHUNK 32768U /* app-side write chunk */
#define KERNEL_CHANNEL_RPC_HEADER 5U      /* [4B request id][1B op] */
#define KERNEL_RPC_OP_PROTECT 0x01U
#define KERNEL_RPC_OP_OWNER_QUERY 0x02U
#define KERNEL_RPC_STATUS_FAILED 0x00U
#define KERNEL_RPC_STATUS_OK 0x01U
#define KERNEL_RPC_MAX_REPLY 4096U
#define KERNEL_OWNER_PACKAGE_CAPACITY 256U

/* Kernel capability bits (index capabilities are string names, see KernelManager). */
#define KERNEL_CAP_EBPF (1U << 0)
#define KERNEL_CAP_PREVIEW (1U << 1)
#define KERNEL_CAP_CONFIG_TEST (1U << 2)
#define KERNEL_CAP_UID_RULES (1U << 3)
#define KERNEL_CAP_UNIX_CONTROLLER (1U << 4)
#define KERNEL_CAP_HTTP_CONTROLLER (1U << 5)
#define KERNEL_CAP_CONFIG_PASSTHROUGH (1U << 6)
#define KERNEL_CAP_PROFILE_POLICY (1U << 7)

#define KERNEL_CONFIG_PASSTHROUGH_FLAG "--config-passthrough"

typedef struct KernelDescriptor {
    uint32_t abi_version;
    uint32_t size;
    const char *runtime; /* "mihomo", "concord", ... */
    const char *version;
    uint32_t capabilities;
} KernelDescriptor;

typedef struct KernelHost {
    uint32_t size;
    /* Startup context; valid for the duration of kernel_run. */
    const char *home;
    const char *controller_sock;
    const char *gateway;
    const char *dns;
    const char *stack;       /* Reserved ABI v3 slot; stack selection belongs to the profile. */
    const char *mode;        /* "vpn" | "tun" | "ebpf" | "preview" | "test" */
    const char *config_path; /* --config argument, NULL when none */
    int32_t sdk;
    const uint8_t *config; /* Clash YAML; shell owns it */
    size_t config_len;
    /* Pre-opened TUN fd in vpn mode, -1 otherwise. Ownership transfers to the adapter
     * when kernel_run is entered in vpn mode: the adapter must close it on every exit
     * path, either by adopting it into its device or directly when startup fails. */
    int32_t tun_fd;
    /* Host callbacks; callable from any adapter thread. */
    bool (*protect)(void *ctx, int32_t fd);
    /* Returns uid >= 0 on success (package copied to NUL-terminated buffer), -1 on failure. */
    int32_t (*resolve_owner)(void *ctx, int32_t protocol,
                             const uint8_t *src_ip, size_t src_len, uint16_t src_port,
                             const uint8_t *dst_ip, size_t dst_len, uint16_t dst_port,
                             char *package, size_t package_capacity);
    void (*log)(void *ctx, int32_t level, const char *message);
    void (*fatal)(void *ctx, const char *message);
    void *ctx;
    /* Extended v3 fields; present when size >= sizeof(KernelHost). */
    const char *controller_http;
    const char *controller_secret;
} KernelHost;

/* Exported by the kernel adapter cdylib:
 *
 *   const KernelDescriptor *kernel_descriptor(void);
 *   int32_t kernel_run(const KernelHost *host, int32_t argc, char **argv);
 *
 * kernel_run blocks until the kernel stops. Adapters must not fork a child kernel.
 */

#endif /* YUMEBOX_KERNEL_ABI_H */
