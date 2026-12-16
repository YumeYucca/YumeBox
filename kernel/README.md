# YumeBox Kernel Workspace

Central workspace for all supported proxy kernel runtimes, adapters, patches, and release packaging tooling.

## Directory Layout

- `channels.json`: Registry of all official (`alpha`, `meta`, `smart`, `ebpf`) and optional (`concord`, `clash-rs`, `meow-rs`) channels, their upstream repos/refs, runtimes, Go build tags, capabilities, source directories, and patch layers.
- `manifest.schema.json`: JSON Schema for `kernel-index.json` (schemaVersion 4).
- `abi/`: Shell ABI v3 C header (`kernel_abi.h`) shared by the PIE shell and all adapters.
- `shell/`: Generic PIE launcher (`libmihomo.so` / `libpreview.so`) supporting Shell ABI v3 and legacy `MihomoMain`.
- `adapters/`: First-party runtime adapters producing `libmihomocore.so`:
  - `mihomo/`: Go CGO adapter (`cfa/native`).
  - `kernel-abi/`: Shared Rust ABI bindings.
  - `concord/`, `clash-rs/`, `meow-rs/`: Rust kernel adapters.
- `patches/`: Patch sets grouped by runtime and channel (`patches/README.md`).
- `sources/`: Ignored upstream checkouts (`mihomo`, `concord`, `clash-rs`, `meow-rs`), synced via `scripts/sync_kernel.py` or `kernel/builder/kernel_builder.py fetch-source`.
- `builder/`: Release packaging & CI orchestration CLI (`kernel_builder.py`) consumed both locally and by `YumeYucca/Kernel-Builder`.
- `tests/`: Unit tests for `kernel/builder/` (`python -m unittest discover -s kernel/tests -v`).

## Common Commands

```powershell
# Sync a kernel channel checkout into kernel/sources/<runtime>
python scripts/sync_kernel.py alpha
python scripts/sync_kernel.py meta
python scripts/sync_kernel.py concord

# Build a specific channel or runtime
python scripts/native-build.py --core --channel alpha
python scripts/native-build.py --core --channel ebpf
python scripts/native-build.py --core --channel concord

# Run kernel builder unit tests
python -m unittest discover -s kernel/tests -v
```
