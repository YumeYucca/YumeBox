# Kernel Patches

Patches are layered per runtime and channel as configured in `kernel/channels.json`:

- `go-stdlib/`: Patches applied to the Go toolchain (`GOROOT`) during CI builds (e.g. `disable_pidfd_on_android.patch`).
- `mihomo/common/`: Shared patches applied to all `mihomo` channels (`alpha`, `meta`, `smart`, `ebpf`).
- `mihomo/alpha/`, `mihomo/meta/`, `mihomo/ebpf/`: Channel-specific overrides for `mihomo` channels when needed.
- `mihomo/smart/`: Patches specific to the `smart` mihomo fork.
- `concord/`, `clash-rs/`, `meow-rs/`: Runtime-specific patches for the Rust kernels.

Each directory's `*.patch` files are applied in sorted order with `git apply`. Keep patches small and idempotent against `git apply --reverse --check`.
