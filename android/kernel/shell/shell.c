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
 * Generic PIE core shell (Shell ABI v3). It owns process-level setup: argument parsing,
 * CHANNEL config + TUN fd handoff, the protect/owner-query RPC answered from the app,
 * logging and fatal diagnostics. Kernel adapters export kernel_descriptor() /
 * kernel_run() (see kernel/abi/kernel_abi.h).
 *
 * Legacy MihomoMain cores can validate files, but cannot run a profile without
 * the adapter's explicit profile-policy capability.
 */

#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <pthread.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/types.h>
#include <time.h>
#include <unistd.h>

#include "kernel_abi.h"

#define CORE_LIBRARY_OPTION "--core-library"
#define LEGACY_ENTRY_SYMBOL "MihomoMain"
#define CHANNEL_ENV_PREFIX "CHANNEL="
#define SHELL_SETUP_BUFFER (64U * 1024U)
#define RPC_TIMEOUT_SECONDS 30

extern char **environ;

typedef int (*mihomo_main_fn)(int argc, char **argv, char *channel);
typedef const KernelDescriptor *(*kernel_descriptor_fn)(void);
typedef int32_t (*kernel_run_fn)(const KernelHost *host, int32_t argc, char **argv);

typedef struct RpcWaiter {
    uint32_t request_id;
    uint8_t *reply;
    size_t reply_capacity;
    ssize_t reply_len;
    bool done;
    pthread_mutex_t lock;
    pthread_cond_t cond;
    struct RpcWaiter *next;
} RpcWaiter;

typedef struct ShellContext {
    const char *runtime;
    int channel_fd;
    bool vpn_rpc;
    bool rpc_started;
    bool rpc_broken;
    pthread_t rpc_thread;
    pthread_mutex_t write_lock;
    pthread_mutex_t table_lock;
    uint32_t next_request_id;
    RpcWaiter *waiters;
} ShellContext;

static char *find_channel(void) {
    char *channel = NULL;
    const size_t prefix_length = sizeof(CHANNEL_ENV_PREFIX) - 1U;
    for (char **entry = environ; entry != NULL && *entry != NULL; ++entry) {
        if (strncmp(*entry, CHANNEL_ENV_PREFIX, prefix_length) == 0) {
            channel = *entry + prefix_length;
        }
    }
    return channel;
}

static int fail(const char *message, const char *detail) {
    if (detail == NULL || detail[0] == '\0') {
        fprintf(stderr, "kernel shell: %s\n", message);
    } else {
        fprintf(stderr, "kernel shell: %s: %s\n", message, detail);
    }
    return 127;
}

static int fail_runtime(const char *runtime, const char *format, ...) {
    char message[512];
    va_list args;
    va_start(args, format);
    vsnprintf(message, sizeof(message), format, args);
    va_end(args);
    fprintf(stderr, "kernel: %s: %s\n", runtime != NULL ? runtime : "shell", message);
    return 127;
}

static bool resolve_symbol(void *library, const char *name, void **out, const char **err_out) {
    dlerror();
    void *symbol = dlsym(library, name);
    const char *error = dlerror();
    if (error != NULL || symbol == NULL) {
        if (err_out != NULL) {
            *err_out = error != NULL ? error : "symbol is NULL";
        }
        return false;
    }
    *out = symbol;
    return true;
}

// ---- CHANNEL setup readers ----

static bool append_bytes(uint8_t **buffer, size_t *length, size_t *capacity,
                         const void *data, size_t size) {
    if (size > SIZE_MAX - *length) {
        errno = ENOMEM;
        return false;
    }
    size_t needed = *length + size;
    if (needed > *capacity) {
        size_t next = *capacity > 0 ? *capacity : SHELL_SETUP_BUFFER;
        while (next < needed) {
            if (next > SIZE_MAX / 2) {
                errno = ENOMEM;
                return false;
            }
            next *= 2;
        }
        uint8_t *resized = realloc(*buffer, next);
        if (resized == NULL) {
            errno = ENOMEM;
            return false;
        }
        *buffer = resized;
        *capacity = next;
    }
    memcpy(*buffer + *length, data, size);
    *length = needed;
    return true;
}

static int parse_rights_fd(const struct msghdr *message) {
    int fd = -1;
    for (struct cmsghdr *header = CMSG_FIRSTHDR(message); header != NULL;
         header = CMSG_NXTHDR((struct msghdr *)message, header)) {
        if (header->cmsg_level != SOL_SOCKET || header->cmsg_type != SCM_RIGHTS) {
            continue;
        }
        size_t payload = header->cmsg_len >= CMSG_LEN(0) ? header->cmsg_len - CMSG_LEN(0) : 0;
        size_t count = payload / sizeof(int);
        for (size_t index = 0; index < count; ++index) {
            int received = -1;
            memcpy(&received, CMSG_DATA(header) + index * sizeof(int), sizeof(int));
            if (fd < 0 && received >= 0) {
                fd = received;
            } else if (received >= 0) {
                close(received);
            }
        }
    }
    return fd;
}

// Reads the vpn setup: config datagrams until one arrives carrying the TUN fd. Mirrors
// channel.go::readSetup: the bytes of the fd-carrying datagram are not part of the config.
static bool read_vpn_setup(int fd, uint8_t **config, size_t *config_len, int *tun_fd) {
    uint8_t buffer[SHELL_SETUP_BUFFER];
    union {
        struct cmsghdr header;
        uint8_t bytes[CMSG_SPACE(sizeof(int) * 4)];
    } control;
    *config = NULL;
    *config_len = 0;
    *tun_fd = -1;
    size_t capacity = 0;

    for (;;) {
        struct iovec vector = {.iov_base = buffer, .iov_len = sizeof(buffer)};
        struct msghdr message;
        memset(&message, 0, sizeof(message));
        memset(&control, 0, sizeof(control));
        message.msg_iov = &vector;
        message.msg_iovlen = 1;
        message.msg_control = control.bytes;
        message.msg_controllen = sizeof(control.bytes);

        ssize_t count = recvmsg(fd, &message, MSG_CMSG_CLOEXEC);
        if (count < 0) {
            if (errno == EINTR) {
                continue;
            }
            free(*config);
            *config = NULL;
            *config_len = 0;
            return false;
        }
        int received_fd = parse_rights_fd(&message);
        if ((message.msg_flags & (MSG_TRUNC | MSG_CTRUNC)) != 0) {
            if (received_fd >= 0) {
                close(received_fd);
            }
            free(*config);
            *config = NULL;
            *config_len = 0;
            return false;
        }
        if (received_fd >= 0) {
            *tun_fd = received_fd;
            return true;
        }
        if (count == 0) {
            free(*config);
            *config = NULL;
            *config_len = 0;
            return false;
        }
        if (!append_bytes(config, config_len, &capacity, buffer, (size_t)count)) {
            free(*config);
            *config = NULL;
            *config_len = 0;
            return false;
        }
    }
}

static bool read_preview_setup(int fd, uint8_t **config, size_t *config_len) {
    uint8_t buffer[SHELL_SETUP_BUFFER];
    *config = NULL;
    *config_len = 0;
    size_t capacity = 0;

    for (;;) {
        ssize_t count = recv(fd, buffer, sizeof(buffer), 0);
        if (count < 0) {
            if (errno == EINTR) {
                continue;
            }
            free(*config);
            *config = NULL;
            *config_len = 0;
            return false;
        }
        if (count == 0) {
            return true;
        }
        if (!append_bytes(config, config_len, &capacity, buffer, (size_t)count)) {
            free(*config);
            *config = NULL;
            *config_len = 0;
            return false;
        }
    }
}

static bool read_config_file(const char *path, uint8_t **config, size_t *config_len) {
    *config = NULL;
    *config_len = 0;
    int fd = open(path, O_RDONLY | O_CLOEXEC);
    if (fd < 0) {
        return false;
    }
    uint8_t buffer[SHELL_SETUP_BUFFER];
    size_t capacity = 0;
    bool ok = true;
    int saved_errno = 0;
    for (;;) {
        ssize_t count = read(fd, buffer, sizeof(buffer));
        if (count < 0) {
            if (errno == EINTR) {
                continue;
            }
            saved_errno = errno;
            ok = false;
            break;
        }
        if (count == 0) {
            break;
        }
        if (!append_bytes(config, config_len, &capacity, buffer, (size_t)count)) {
            saved_errno = errno;
            ok = false;
            break;
        }
    }
    close(fd);
    if (!ok) {
        free(*config);
        *config = NULL;
        *config_len = 0;
        errno = saved_errno;
    }
    return ok;
}

// ---- Launcher RPC (vpn mode) ----

static void put_u32_be(uint8_t *buffer, uint32_t value) {
    buffer[0] = (uint8_t)(value >> 24);
    buffer[1] = (uint8_t)(value >> 16);
    buffer[2] = (uint8_t)(value >> 8);
    buffer[3] = (uint8_t)value;
}

static uint32_t read_u32_be(const uint8_t *buffer) {
    return ((uint32_t)buffer[0] << 24) | ((uint32_t)buffer[1] << 16) |
           ((uint32_t)buffer[2] << 8) | (uint32_t)buffer[3];
}

static void put_u16_be(uint8_t *buffer, uint16_t value) {
    buffer[0] = (uint8_t)(value >> 8);
    buffer[1] = (uint8_t)value;
}

static bool send_rpc_request(int fd, const uint8_t *request, size_t length, int attached_fd) {
    struct iovec vector = {.iov_base = (void *)request, .iov_len = length};
    union {
        struct cmsghdr header;
        uint8_t bytes[CMSG_SPACE(sizeof(int))];
    } control;
    struct msghdr message;
    memset(&message, 0, sizeof(message));
    message.msg_iov = &vector;
    message.msg_iovlen = 1;
    if (attached_fd >= 0) {
        memset(&control, 0, sizeof(control));
        message.msg_control = control.bytes;
        message.msg_controllen = sizeof(control.bytes);
        struct cmsghdr *header = CMSG_FIRSTHDR(&message);
        header->cmsg_level = SOL_SOCKET;
        header->cmsg_type = SCM_RIGHTS;
        header->cmsg_len = CMSG_LEN(sizeof(int));
        memcpy(CMSG_DATA(header), &attached_fd, sizeof(int));
    }
    for (;;) {
        ssize_t sent = sendmsg(fd, &message, MSG_NOSIGNAL);
        if (sent < 0 && errno == EINTR) {
            continue;
        }
        return sent == (ssize_t)length;
    }
}

static void *rpc_reader_main(void *opaque) {
    ShellContext *context = opaque;
    uint8_t reply[KERNEL_RPC_MAX_REPLY];
    for (;;) {
        ssize_t count = recv(context->channel_fd, reply, sizeof(reply), 0);
        if (count < 0) {
            if (errno == EINTR) {
                continue;
            }
            break;
        }
        if (count == 0) {
            break;
        }
        if ((size_t)count < (size_t)KERNEL_CHANNEL_RPC_HEADER) {
            continue;
        }
        uint32_t request_id = read_u32_be(reply);
        pthread_mutex_lock(&context->table_lock);
        RpcWaiter **link = &context->waiters;
        RpcWaiter *matched = NULL;
        while (*link != NULL) {
            if ((*link)->request_id == request_id) {
                matched = *link;
                *link = matched->next;
                matched->next = NULL;
                break;
            }
            link = &(*link)->next;
        }
        pthread_mutex_unlock(&context->table_lock);
        if (matched != NULL) {
            pthread_mutex_lock(&matched->lock);
            if ((size_t)count <= matched->reply_capacity) {
                memcpy(matched->reply, reply, (size_t)count);
                matched->reply_len = count;
            } else {
                matched->reply_len = -1;
            }
            matched->done = true;
            pthread_cond_signal(&matched->cond);
            pthread_mutex_unlock(&matched->lock);
        }
    }

    pthread_mutex_lock(&context->table_lock);
    context->rpc_broken = true;
    RpcWaiter *pending = context->waiters;
    context->waiters = NULL;
    while (pending != NULL) {
        RpcWaiter *next = pending->next;
        pending->next = NULL;
        pthread_mutex_lock(&pending->lock);
        pending->reply_len = -1;
        pending->done = true;
        pthread_cond_signal(&pending->cond);
        pthread_mutex_unlock(&pending->lock);
        pending = next;
    }
    pthread_mutex_unlock(&context->table_lock);
    return NULL;
}

static ssize_t rpc_call(ShellContext *context, uint8_t *request, size_t request_len, int attached_fd,
                        uint8_t *reply, size_t reply_capacity) {
    RpcWaiter waiter;
    waiter.request_id = 0;
    waiter.reply = reply;
    waiter.reply_capacity = reply_capacity;
    waiter.reply_len = -1;
    waiter.done = false;
    waiter.next = NULL;
    pthread_mutex_init(&waiter.lock, NULL);
    pthread_condattr_t cond_attr;
    bool has_cond_attr = pthread_condattr_init(&cond_attr) == 0;
    clockid_t clock_id = CLOCK_REALTIME;
    if (has_cond_attr && pthread_condattr_setclock(&cond_attr, CLOCK_MONOTONIC) == 0) {
        clock_id = CLOCK_MONOTONIC;
    }
    pthread_cond_init(&waiter.cond, has_cond_attr ? &cond_attr : NULL);
    if (has_cond_attr) {
        pthread_condattr_destroy(&cond_attr);
    }

    pthread_mutex_lock(&context->table_lock);
    if (context->rpc_broken) {
        pthread_mutex_unlock(&context->table_lock);
        pthread_cond_destroy(&waiter.cond);
        pthread_mutex_destroy(&waiter.lock);
        return -1;
    }
    uint32_t request_id = ++context->next_request_id;
    if (request_id == 0) {
        request_id = ++context->next_request_id;
    }
    put_u32_be(request, request_id);
    waiter.request_id = request_id;
    waiter.next = context->waiters;
    context->waiters = &waiter;
    pthread_mutex_unlock(&context->table_lock);

    pthread_mutex_lock(&context->write_lock);
    bool sent = send_rpc_request(context->channel_fd, request, request_len, attached_fd);
    pthread_mutex_unlock(&context->write_lock);

    if (!sent) {
        // Claim the waiter under table_lock exactly as the reader does: if the reader
        // already matched it, that reply is in flight and must be waited for before
        // the stack waiter is destroyed.
        pthread_mutex_lock(&context->table_lock);
        RpcWaiter **link = &context->waiters;
        bool claimed = false;
        while (*link != NULL) {
            if (*link == &waiter) {
                *link = waiter.next;
                waiter.next = NULL;
                claimed = true;
                break;
            }
            link = &(*link)->next;
        }
        pthread_mutex_unlock(&context->table_lock);
        if (claimed) {
            pthread_cond_destroy(&waiter.cond);
            pthread_mutex_destroy(&waiter.lock);
            return -1;
        }
        // The reader owns the waiter now; wait for it to finish and signal.
        pthread_mutex_lock(&waiter.lock);
        while (!waiter.done) {
            pthread_cond_wait(&waiter.cond, &waiter.lock);
        }
        pthread_mutex_unlock(&waiter.lock);
        pthread_cond_destroy(&waiter.cond);
        pthread_mutex_destroy(&waiter.lock);
        return -1;
    }

    struct timespec deadline;
    memset(&deadline, 0, sizeof(deadline));
    if (clock_gettime(clock_id, &deadline) != 0) {
        deadline.tv_sec = time(NULL);
        if (deadline.tv_sec < 0) {
            deadline.tv_sec = 0;
        }
        deadline.tv_nsec = 0;
    }
    deadline.tv_sec += RPC_TIMEOUT_SECONDS;

    bool timed_out = false;
    pthread_mutex_lock(&waiter.lock);
    while (!waiter.done) {
        if (!timed_out) {
            int status = pthread_cond_timedwait(&waiter.cond, &waiter.lock, &deadline);
            if (status == EINTR) {
                continue;
            }
            if (status != 0 && !waiter.done) {
                // Lock order is always table_lock -> waiter.lock; release waiter.lock
                // before claiming the timeout/error so the reader's disconnect sweep cannot
                // deadlock against this path.
                pthread_mutex_unlock(&waiter.lock);
                pthread_mutex_lock(&context->table_lock);
                RpcWaiter **link = &context->waiters;
                bool removed = false;
                while (*link != NULL) {
                    if (*link == &waiter) {
                        *link = waiter.next;
                        waiter.next = NULL;
                        removed = true;
                        break;
                    }
                    link = &(*link)->next;
                }
                pthread_mutex_unlock(&context->table_lock);
                pthread_mutex_lock(&waiter.lock);
                timed_out = true;
                if (removed) {
                    // The reader removes a waiter under table_lock before writing to it,
                    // so removal here is the only way to claim a timeout safely.
                    waiter.reply_len = -1;
                    waiter.done = true;
                }
            }
        } else {
            pthread_cond_wait(&waiter.cond, &waiter.lock);
        }
    }
    ssize_t len = waiter.reply_len;
    pthread_mutex_unlock(&waiter.lock);

    pthread_cond_destroy(&waiter.cond);
    pthread_mutex_destroy(&waiter.lock);
    return len;
}

static bool callback_protect(void *opaque, int32_t fd) {
    ShellContext *context = opaque;
    if (!context->vpn_rpc || context->channel_fd < 0 || fd < 0) {
        return false;
    }
    uint8_t request[KERNEL_CHANNEL_RPC_HEADER];
    memset(request, 0, sizeof(request));
    request[4] = KERNEL_RPC_OP_PROTECT;
    uint8_t reply[KERNEL_RPC_MAX_REPLY];
    ssize_t count = rpc_call(context, request, sizeof(request), fd, reply, sizeof(reply));
    return count >= (ssize_t)KERNEL_CHANNEL_RPC_HEADER && reply[4] == KERNEL_RPC_STATUS_OK;
}

static int32_t callback_resolve_owner(void *opaque, int32_t protocol,
                                      const uint8_t *src_ip, size_t src_len, uint16_t src_port,
                                      const uint8_t *dst_ip, size_t dst_len, uint16_t dst_port,
                                      char *package, size_t package_capacity) {
    if (package != NULL && package_capacity > 0) {
        package[0] = '\0';
    }
    ShellContext *context = opaque;
    if (!context->vpn_rpc || context->channel_fd < 0 || src_ip == NULL || dst_ip == NULL) {
        return -1;
    }
    if (protocol != 6 && protocol != 17) {
        return -1;
    }
    if (src_len != dst_len || (src_len != 4 && src_len != 16) || src_port == 0 || dst_port == 0) {
        return -1;
    }
    uint8_t request[44];
    memset(request, 0, sizeof(request));

    size_t offset = 4;
    request[offset++] = KERNEL_RPC_OP_OWNER_QUERY;
    request[offset++] = (uint8_t)protocol;

    request[offset++] = (uint8_t)src_len;
    memcpy(request + offset, src_ip, src_len);
    offset += src_len;
    put_u16_be(request + offset, src_port);
    offset += 2;
    request[offset++] = (uint8_t)dst_len;
    memcpy(request + offset, dst_ip, dst_len);
    offset += dst_len;
    put_u16_be(request + offset, dst_port);
    offset += 2;

    int32_t uid = -1;
    uint8_t reply[KERNEL_RPC_MAX_REPLY];
    ssize_t count = rpc_call(context, request, offset, -1, reply, sizeof(reply));
    if (count >= 9 && reply[4] == KERNEL_RPC_STATUS_OK) {
        uid = (int32_t)read_u32_be(reply + 5);
        if (package != NULL && package_capacity > 0) {
            size_t available = (size_t)count - 9;
            size_t copy = available < package_capacity - 1 ? available : package_capacity - 1;
            memcpy(package, reply + 9, copy);
            package[copy] = '\0';
        }
    } else if (package != NULL && package_capacity > 0) {
        package[0] = '\0';
    }
    return uid;
}

static void callback_log(void *opaque, int32_t level, const char *message) {
    (void)opaque;
    (void)level;
    if (message != NULL) {
        fprintf(stderr, "%s\n", message);
        fflush(stderr);
    }
}

static void callback_fatal(void *opaque, const char *message) {
    ShellContext *context = opaque;
    fprintf(stderr, "kernel: %s: %s\n", context->runtime != NULL ? context->runtime : "kernel",
            message != NULL ? message : "fatal error");
    fflush(stderr);
}

// ---- Argument parsing ----

typedef struct ShellArgs {
    const char *home;
    const char *controller;
    const char *controller_http;
    const char *controller_secret;
    const char *gateway;
    const char *dns;
    const char *host_library;
    const char *profile_dir;
    const char *managed_tun;
    const char *mode;
    const char *config_path;
    int32_t sdk;
    bool test;
    bool config_passthrough;
} ShellArgs;

static bool take_value(int argc, char **argv, int *index, const char **out) {
    if (*index + 1 >= argc) {
        return false;
    }
    *out = argv[++(*index)];
    return true;
}

static bool parse_value(int argc, char **argv, int *index, const char *flag, const char **out) {
    if (strcmp(argv[*index], flag) != 0) {
        return false;
    }
    if (!take_value(argc, argv, index, out)) {
        return false;
    }
    return true;
}

static void parse_shell_args(int argc, char **argv, ShellArgs *args, bool *invalid) {
    memset(args, 0, sizeof(*args));
    args->mode = "vpn";
    *invalid = false;
    for (int index = 1; index < argc; ++index) {
        const char *value = NULL;
        const char *arg = argv[index];
        if (parse_value(argc, argv, &index, "--home", &value)) {
            args->home = value;
        } else if (parse_value(argc, argv, &index, "--controller", &value)) {
            args->controller = value;
        } else if (parse_value(argc, argv, &index, "--controller-http", &value)) {
            args->controller_http = value;
        } else if (parse_value(argc, argv, &index, "--controller-secret", &value)) {
            args->controller_secret = value;
        } else if (parse_value(argc, argv, &index, "--gateway", &value)) {
            args->gateway = value;
        } else if (parse_value(argc, argv, &index, "--dns", &value)) {
            args->dns = value;
        } else if (parse_value(argc, argv, &index, "--host-library", &value)) {
            args->host_library = value;
        } else if (parse_value(argc, argv, &index, "--profile-dir", &value)) {
            args->profile_dir = value;
        } else if (parse_value(argc, argv, &index, "--managed-tun", &value)) {
            args->managed_tun = value;
        } else if (parse_value(argc, argv, &index, "--mode", &value)) {
            args->mode = value;
        } else if (parse_value(argc, argv, &index, "--config", &value)) {
            args->config_path = value;
        } else if (parse_value(argc, argv, &index, "--sdk", &value)) {
            args->sdk = (int32_t)strtol(value, NULL, 10);
        } else if (strcmp(arg, "--test") == 0) {
            args->test = true;
        } else if (strcmp(arg, KERNEL_CONFIG_PASSTHROUGH_FLAG) == 0) {
            args->config_passthrough = true;
        } else if (strcmp(arg, "--home") == 0 || strcmp(arg, "--controller") == 0 ||
                   strcmp(arg, "--controller-http") == 0 || strcmp(arg, "--controller-secret") == 0 ||
                   strcmp(arg, "--gateway") == 0 || strcmp(arg, "--dns") == 0 ||
                   strcmp(arg, "--host-library") == 0 || strcmp(arg, "--profile-dir") == 0 ||
                   strcmp(arg, "--managed-tun") == 0 || strcmp(arg, "--mode") == 0 ||
                   strcmp(arg, "--config") == 0 || strcmp(arg, "--sdk") == 0) {
            *invalid = true;
            return;
        }
    }
}

static int parse_channel_fd(const char *raw, int *out) {
    if (raw == NULL || raw[0] == '\0') {
        return -1;
    }
    char *end = NULL;
    long value = strtol(raw, &end, 10);
    if (end == raw || *end != '\0' || value < 0 || value > INT32_MAX) {
        return -1;
    }
    *out = (int)value;
    return 0;
}

/* Only the isolated preview and profiles with providers need this library. Never run
 * scripts here: the incoming document is already complete, including any JS output. */
static bool bind_host_config(const ShellArgs *args, uint8_t **config, size_t *length) {
    bool preview = strcmp(args->mode, "preview") == 0;
    if (!args->host_library && !args->profile_dir) {
        return !preview;
    }
    if (!args->host_library || !args->profile_dir || args->config_passthrough) {
        return false;
    }
    void *library = dlopen(args->host_library, RTLD_NOW | RTLD_LOCAL);
    if (!library) {
        return false;
    }
    void *prepare_symbol = NULL, *release_symbol = NULL;
    if (!resolve_symbol(library, "override_prepare_host", &prepare_symbol, NULL) ||
        !resolve_symbol(library, "override_free_string", &release_symbol, NULL)) {
        dlclose(library);
        return false;
    }
    char *(*prepare)(const uint8_t *, size_t, const char *, bool);
    void (*release)(char *);
    memcpy(&prepare, &prepare_symbol, sizeof(prepare));
    memcpy(&release, &release_symbol, sizeof(release));
    char *bound = prepare(*config, *length, args->profile_dir, preview);
    if (!bound) {
        dlclose(library);
        return false;
    }
    free(*config);
    *config = (uint8_t *)strdup(bound);
    release(bound);
    dlclose(library);
    if (!*config) {
        return false;
    }
    *length = strlen((char *)*config);
    return true;
}

static int run_v3(const char *library_path, const KernelDescriptor *descriptor,
                  kernel_run_fn run, int argc, char **argv) {
    (void)library_path;
    const char *runtime = descriptor->runtime != NULL ? descriptor->runtime : "kernel";
    ShellArgs args;
    bool invalid = false;
    parse_shell_args(argc, argv, &args, &invalid);
    if (invalid) {
        return fail_runtime(runtime, "malformed argument");
    }
    const char *mode = args.test ? "test" : args.mode;
    const char *controller_sock = args.controller;
    const char *controller_http = args.controller_http;
    const char *controller_secret = args.controller_secret;
    bool declares_unix = (descriptor->capabilities & KERNEL_CAP_UNIX_CONTROLLER) != 0;
    bool declares_http = (descriptor->capabilities & KERNEL_CAP_HTTP_CONTROLLER) != 0;
    /* Legacy v3 kernels built before dual-channel capability bits only supported Unix IPC. */
    bool supports_unix = declares_unix || !declares_http;
    bool supports_http = declares_http;
    if (controller_sock != NULL && controller_sock[0] != '\0' && supports_unix) {
        // A v3 kernel may expose both transports. Unix IPC remains the in-process path while
        // loopback HTTP keeps local browser dashboards usable. Older kernels still use IPC only.
        if (controller_http == NULL || controller_http[0] == '\0' || !supports_http) {
            controller_http = NULL;
            controller_secret = NULL;
        }
    } else if (controller_http != NULL && controller_http[0] != '\0' && supports_http) {
        controller_sock = NULL;
    } else if (controller_sock != NULL && controller_sock[0] != '\0') {
        return fail_runtime(runtime, "kernel lacks Unix IPC support and no HTTP fallback was provided");
    } else if (controller_http != NULL && controller_http[0] != '\0') {
        return fail_runtime(runtime, "kernel lacks HTTP controller support (update kernel or switch to IPC mode)");
    }

    int channel_fd = -1;
    if (strcmp(mode, "vpn") == 0 || strcmp(mode, "preview") == 0) {
        if (parse_channel_fd(find_channel(), &channel_fd) != 0) {
            return fail_runtime(runtime, "missing or malformed CHANNEL environment for mode %s", mode);
        }
    }

    uint8_t *config = NULL;
    size_t config_len = 0;
    int tun_fd = -1;
    bool ok = false;
    if (strcmp(mode, "vpn") == 0) {
        ok = read_vpn_setup(channel_fd, &config, &config_len, &tun_fd);
        if (!ok) {
            if (channel_fd >= 0) {
                close(channel_fd);
            }
            return fail_runtime(runtime, "read setup from channel failed");
        }
    } else if (strcmp(mode, "preview") == 0) {
        ok = read_preview_setup(channel_fd, &config, &config_len);
        close(channel_fd);
        channel_fd = -1;
        if (!ok) {
            return fail_runtime(runtime, "read preview setup from channel failed");
        }
    } else if (strcmp(mode, "tun") == 0 || strcmp(mode, "ebpf") == 0 ||
               strcmp(mode, "test") == 0) {
        if (args.config_path == NULL || args.config_path[0] == '\0') {
            return fail_runtime(runtime, "mode %s requires --config", mode);
        }
        ok = read_config_file(args.config_path, &config, &config_len);
        if (!ok) {
            return fail_runtime(runtime, "read config %s failed: %s", args.config_path, strerror(errno));
        }
    } else {
        return fail_runtime(runtime, "unsupported run mode %s", mode);
    }

    const char *policy_error = NULL;
    if (strcmp(mode, "test") != 0 && !(descriptor->capabilities & KERNEL_CAP_PROFILE_POLICY)) {
        policy_error = "update the kernel to use profile-owned configuration";
    } else if (args.config_passthrough && !(descriptor->capabilities & KERNEL_CAP_CONFIG_PASSTHROUGH)) {
        policy_error = "update the kernel to use config passthrough";
    } else if (args.managed_tun && (args.config_passthrough || strcmp(mode, "tun") != 0)) {
        policy_error = "managed TUN requires non-passthrough Root Tun mode";
    } else if (config_len == 0) {
        policy_error = "empty configuration";
    } else if (!args.test && !bind_host_config(&args, &config, &config_len)) {
        policy_error = "failed to isolate preview or bind provider paths";
    }
    if (policy_error) {
        free(config);
        if (tun_fd >= 0) {
            close(tun_fd);
        }
        if (channel_fd >= 0) {
            close(channel_fd);
        }
        return fail_runtime(runtime, "%s", policy_error);
    }

    ShellContext context;
    memset(&context, 0, sizeof(context));
    context.runtime = runtime;
    context.channel_fd = channel_fd;
    context.vpn_rpc = strcmp(mode, "vpn") == 0 && channel_fd >= 0;
    pthread_mutex_init(&context.write_lock, NULL);
    pthread_mutex_init(&context.table_lock, NULL);
    if (context.vpn_rpc) {
        if (pthread_create(&context.rpc_thread, NULL, rpc_reader_main, &context) == 0) {
            context.rpc_started = true;
        } else {
            pthread_mutex_destroy(&context.write_lock);
            pthread_mutex_destroy(&context.table_lock);
            free(config);
            if (tun_fd >= 0) {
                close(tun_fd);
            }
            if (channel_fd >= 0) {
                close(channel_fd);
            }
            return fail_runtime(runtime, "failed to start VPN RPC thread");
        }
    }

    KernelHost host;
    memset(&host, 0, sizeof(host));
    host.size = (uint32_t)sizeof(host);
    host.home = args.home;
    host.controller_sock = controller_sock;
    host.gateway = args.gateway;
    host.dns = args.dns;
    host.mode = mode;
    host.config_path = args.config_path;
    host.sdk = args.sdk;
    host.config = config;
    host.config_len = config_len;
    host.tun_fd = tun_fd;
    host.protect = context.vpn_rpc ? callback_protect : NULL;
    host.resolve_owner = context.vpn_rpc ? callback_resolve_owner : NULL;
    host.log = callback_log;
    host.fatal = callback_fatal;
    host.ctx = &context;
    host.controller_http = controller_http;
    host.controller_secret = controller_secret;

    int32_t result = run(&host, argc, argv);
    if (context.vpn_rpc && context.rpc_started) {
        shutdown(context.channel_fd, SHUT_RDWR);
        pthread_join(context.rpc_thread, NULL);
    }
    pthread_mutex_destroy(&context.write_lock);
    pthread_mutex_destroy(&context.table_lock);
    free(config);
    if (channel_fd >= 0) {
        close(channel_fd);
    }
    return (int)result;
}

int main(int argc, char **argv) {
    int option_index = -1;
    for (int index = 1; index < argc; ++index) {
        if (strcmp(argv[index], CORE_LIBRARY_OPTION) == 0) {
            option_index = index;
            break;
        }
    }
    if (option_index < 0 || option_index + 1 >= argc) {
        return fail("missing " CORE_LIBRARY_OPTION, NULL);
    }

    const char *library_path = argv[option_index + 1];
    for (int index = option_index; index + 2 <= argc; ++index) {
        argv[index] = argv[index + 2];
    }
    argc -= 2;
    argv[argc] = NULL;

    void *library = dlopen(library_path, RTLD_NOW | RTLD_LOCAL);
    if (library == NULL) {
        return fail("load core library", dlerror());
    }

    void *descriptor_symbol = NULL;
    void *run_symbol = NULL;
    if (resolve_symbol(library, "kernel_descriptor", &descriptor_symbol, NULL) &&
        resolve_symbol(library, "kernel_run", &run_symbol, NULL)) {
        kernel_descriptor_fn descriptor_fn = NULL;
        kernel_run_fn run = NULL;
        memcpy(&descriptor_fn, &descriptor_symbol, sizeof(descriptor_fn));
        memcpy(&run, &run_symbol, sizeof(run));
        const KernelDescriptor *descriptor = descriptor_fn();
        if (descriptor == NULL || descriptor->abi_version != KERNEL_ABI_VERSION ||
            descriptor->size < sizeof(KernelDescriptor)) {
            return fail("incompatible kernel ABI", "expected v3 descriptor");
        }
        return run_v3(library_path, descriptor, run, argc, argv);
    }

    // Older kernels may still validate a document, but cannot guarantee profile-owned policy.
    ShellArgs legacy;
    bool invalid = false;
    parse_shell_args(argc, argv, &legacy, &invalid);
    if (invalid || (!legacy.test && strcmp(legacy.mode, "test") != 0)) {
        return fail("update the kernel to use profile-owned configuration", NULL);
    }
    int legacy_argc = 0;
    for (int index = 0; index < argc; ++index) {
        if (strcmp(argv[index], KERNEL_CONFIG_PASSTHROUGH_FLAG) == 0) {
            return fail("config passthrough", "update the kernel to use config passthrough");
        }
        if ((strcmp(argv[index], "--controller-http") == 0 ||
             strcmp(argv[index], "--controller-secret") == 0) &&
            index + 1 < argc) {
            ++index;
            continue;
        }
        argv[legacy_argc++] = argv[index];
    }
    argv[legacy_argc] = NULL;
    void *entry_symbol = NULL;
    const char *symbol_error = NULL;
    if (!resolve_symbol(library, LEGACY_ENTRY_SYMBOL, &entry_symbol, &symbol_error)) {
        return fail("resolve " LEGACY_ENTRY_SYMBOL " or kernel_run", symbol_error);
    }
    mihomo_main_fn entry = NULL;
    memcpy(&entry, &entry_symbol, sizeof(entry));
    return entry(legacy_argc, argv, find_channel());
}
