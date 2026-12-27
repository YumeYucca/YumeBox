# Shared override compiler

`rust/` runs the ordered YAML and JavaScript override chain. `yaml/` is the Go YAML adapter used by Android JNI, the relocatable desktop tools and the WASI probe. The installed Mihomo core decodes the resulting runtime document, supplies defaults and validates it before activation.

The packaged Alpha revision and selected YAML dependency are recorded in [mihomo.json](mihomo.json). The YAML adapter projects fields from that revision's `RawConfig` without injecting defaults. It retains source order, including the two DNS policy maps. Provider file naming on Android is a host setting. The desktop host applies its network fields after the default YAML override.

Android streams the exact launch bytes to the active Mihomo's `--test` entry before replacing the previous process. The validation path also accepts decrypted profiles in memory and suppresses their parser diagnostics.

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

## OpenWrt WASI probe

Build the same Rust engine for `wasm32-wasip1` and build the Go host with cgo disabled. The probe uses wazero's interpreter, has an isolated guest per request, and takes an optional literal HTTP endpoint for the `fetch` fixture.

```sh
cargo build --manifest-path override/rust/Cargo.toml --locked --target wasm32-wasip1 --release --bin override
python scripts/ci/override_hosts.py build/override-hosts
python override/tests/mihomo_parity.py --mihomo /path/to/mihomo-alpha -- /path/to/override-wasi --guest /path/to/override.wasm
```

The matrix command verifies ELF class, byte order, CPU and Go build settings. Router rollout requires checking actual execution, flash and peak memory on the supported baselines and validating the SDK packages and configuration activation transaction.

The initial interpreter probe built all ten host baselines used by the 82 SDK rows. On x86_64 OpenWrt QEMU with 512 MiB RAM, the 20,000-rule fixture matched the native compiler byte for byte and used about 281–293 MiB of peak resident memory. With 256 MiB RAM, the compiler process was killed during a cold start. These results apply to the probe process and do not include a running Mihomo instance.
