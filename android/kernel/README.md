# YumeBox Kernel Workspace

Central workspace for all supported proxy kernel runtimes, adapters, patches, and release packaging tooling.

## Directory Layout

- `channels.json`: Registry of all official channels (`alpha`, `meta`, `smart`, `ebpf`, `concord`, `clash-rs`, `meow-rs`), their upstream repos/refs, runtimes, Go build tags, capabilities, source directories, and patch layers.
- `manifest.schema.json`: JSON Schema for `kernel-index.json` (schemaVersion 4).
- `abi/`: Shell ABI v3 C header (`kernel_abi.h`) shared by the PIE shell and all adapters.
- `shell/`: Generic PIE launcher (`libmihomo.so` / `libpreview.so`). Running a profile requires a Shell ABI v3 kernel with `KERNEL_CAP_PROFILE_POLICY`; older kernels can only validate files. Update downloaded kernels alongside the app.
- `adapters/`: First-party runtime adapters producing `libmihomocore.so`:
  - `mihomo/`: Go CGO adapter (`cfa/native`).
  - `kernel-abi/`: Shared Rust ABI bindings.
  - `concord/`, `clash-rs/`, `meow-rs/`: Rust kernel adapters.
- `patches/`: Patch sets grouped by runtime and channel (`patches/README.md`).
- `sources/`: Ignored upstream checkouts (`mihomo`, `concord`, `clash-rs`, `meow-rs`), synced via `../scripts/android/sync_kernel.py` or `kernel/builder/kernel_builder.py fetch-source`.
- `builder/`: Release packaging & CI orchestration CLI (`kernel_builder.py`) consumed both locally and by `YumeYucca/Kernel-Builder`.
- `tests/`: Unit tests for `kernel/builder/` (`python -m unittest discover -s kernel/tests -v`).

## Common Commands

Use JDK 26 for Gradle builds of the Android app and API. Run these commands from `android/`.

```powershell
# Sync a kernel channel checkout into kernel/sources/<runtime>
python ../scripts/android/sync_kernel.py alpha
python ../scripts/android/sync_kernel.py meta
python ../scripts/android/sync_kernel.py concord

# Build a specific channel or runtime (--channel / --runtime is required; no implicit default)
python ../scripts/android/native-build.py --core --channel alpha
python ../scripts/android/native-build.py --core --channel ebpf
python ../scripts/android/native-build.py --core --channel concord

# Full build for one channel (all native libs + Geo)
python ../scripts/android/native-build.py --all --channel alpha

# Build only non-core components; --rust links the Go YAML parser into liboverride.so (Go 1.27 and the NDK).
python ../scripts/android/native-build.py --shell --rust --compat --loader --geo

# Clean build outputs
python ../scripts/android/native-build.py --clean

# Run kernel builder unit tests
python -m unittest discover -s kernel/tests -v
```

## Native build layout

- The app and override compiler use `go.yaml.in/yaml/v3`, the same library [Mihomo calls](https://github.com/MetaCubeX/mihomo/blob/Alpha/common/yaml/yaml.go). The app binds provider paths and isolates previews before handoff. Never load a second Go runtime into the kernel process: on Android arm64 both runtimes use the same thread-local slot. Keep `lib/native/yaml/go.mod` aligned with the version selected by `go list -m go.yaml.in/yaml/v3` in `kernel/adapters/mihomo`. The [kernel's typed config decoder](https://github.com/MetaCubeX/mihomo/blob/Alpha/config/config.go) still owns defaults and runtime validation.
- After updating Mihomo sources, run `go generate ./...` in `lib/native/yaml` to refresh the checked-in `RawConfig` field types. The standalone compiler build does not need a kernel checkout. Generic YAML (including JS helpers) does not use these field types.
- `../scripts/android/native-build.py` is the local entry point; `--channel <id>` selects a channel from `kernel/channels.json`, `--runtime <name>` selects an adapter by runtime (`mihomo`, `concord`, `clash-rs`, `meow-rs`). They are mutually exclusive, and a build that includes `--core` / `--all` / no component flags fails if neither is given.
- Each channel's built core is staged to `jniLibs/arm64-v8a/libmihomocore.so` (the fixed runtime file name the app loads) and archived separately under `build/native/kernels/<channel id>/` with `arm64-v8a/libmihomocore.so`, `kernel.properties` (`kernel.channel`, `kernel.runtime`, `kernel.library`) and `core-version.properties`. Nothing is implicitly selected among multiple built kernels; the last written core wins unless you replace `jniLibs/arm64-v8a/libmihomocore.so` from the desired archive before packaging.
- `python ../scripts/android/sync_kernel.py <channel>` also requires an explicit channel id.
- APK packaging selects a kernel with `-Pkernel.channel=<id>` on `packageDebug` / `packageRelease`, e.g. `./gradlew.bat packageRelease -Pkernel.channel=ebpf`. It takes the core library and `core-version.properties` from `build/native/kernels/<id>/`. Omit the flag to use `jniLibs/arm64-v8a`.
- Every APK includes GeoIP, GeoSite and ASN data. If you built only the native libraries, run `python ../scripts/android/native-build.py --geo` before packaging. The full build prepares these files automatically.
