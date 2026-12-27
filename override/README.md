# Shared override compiler

`rust/` runs the ordered YAML and JavaScript override chain. `yaml/` is the Go YAML adapter used by Android JNI, the relocatable desktop tools and the WASI probe. The installed Mihomo core decodes the resulting runtime document, supplies defaults and validates it before activation.

The packaged Alpha revision and selected YAML dependency are recorded in [mihomo.json](mihomo.json). The YAML adapter projects fields from that revision's `RawConfig` without injecting defaults. It retains source order, including the two DNS policy maps. Provider file naming on Android is a host setting. The desktop host applies its network fields after the override chain.

Android streams the exact launch bytes to the active Mihomo's `--test` entry before replacing the previous process. The validation path also accepts decrypted profiles in memory and suppresses their parser diagnostics.

Desktop packages stage the four Android built-ins from the Android asset directory. In Desktop, import YAML or JavaScript from the override library and open **Profile overrides** from a profile's menu to attach, enable and order entries. The existing global YAML override runs first, followed by the profile's enabled entries. Import checks syntax with the shared compiler, and profile application validates the resulting document with the selected Mihomo binary.

## Local validation

```sh
cargo test --manifest-path override/rust/Cargo.toml --locked
cd override/yaml && go test -mod=readonly ./...
```

Build the native CLI with Cargo and move `override` and `profile-yaml` together when staging it. Use the equivalent `.exe` files on Windows. The executable accepts a JSON request with a source string and ordered `{ext, content}` overrides on stdin and returns YAML on stdout. An empty chain preserves the original bytes.

Run the live DNS and Reality scalar comparison with the bundled Alpha executable.

```sh
python override/tests/mihomo_parity.py --mihomo /path/to/mihomo-alpha -- /path/to/override apply
```

## OpenWrt Alpha

The router's packaged helper applies its default YAML override in a native Go process. It reads source bytes directly and constructs YAML string scalars without an intermediate serialization. A 20,000-rule fixture produced identical YAML before and after these changes. In three Windows runs of that helper, median elapsed time fell from 141 ms to 49 ms and median peak working set fell from 42.1 MiB to 36.7 MiB. The Linux helper produced the expected bytes in 128 MiB x86_64 OpenWrt 24.10.8 and 25.12.7 virtual machines.

The standalone WASI probe builds the same Rust engine with a size-optimized `router` profile and exposes the in-memory apply entry. The Go host uses wazero's interpreter, starts an isolated guest per request, and accepts an optional literal HTTP endpoint for the `fetch` fixture.

```sh
cargo build --manifest-path override/rust/Cargo.toml --locked --target wasm32-wasip1 --profile router --bin override
python scripts/ci/override_hosts.py build/override-hosts
python override/tests/mihomo_parity.py --mihomo /path/to/mihomo-alpha -- build/override-hosts/amd64/override-wasi --guest override/rust/target/wasm32-wasip1/router/override.wasm
```

The matrix command verifies ELF class, byte order, CPU and Go build settings. The WASI results below describe the x86_64 Alpha test environment.

The initial interpreter probe built all ten host baselines used by the 82 SDK rows. On x86_64 OpenWrt QEMU with 512 MiB RAM, the 20,000-rule fixture matched the native compiler byte for byte and used about 281–293 MiB of peak resident memory. With 256 MiB RAM, the compiler process was killed during a cold start. These results apply to the probe process and do not include a running Mihomo instance.

The router build reduced the guest from 8.28 MB to 4.55 MB. The host reclaims lowering scratch space before executing the guest and defaults to a 96 MiB Go runtime memory target, which can be overridden with `GOMEMLIMIT`. With this target, the optimized probe passed both YAML and JS fixtures on the 256 MiB x86_64 virtual machines. The 20,000-rule fixture matched the native bytes and recorded about 140–141 MiB of sampled peak resident memory.
