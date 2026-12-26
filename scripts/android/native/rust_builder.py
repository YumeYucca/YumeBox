"""Rust Android shared-library builder."""

from __future__ import annotations

import os

from .command import command_failure, execute_command
from .config import NdkTools, ProjectConfig, configured_abis


class RustBuilder:
    def __init__(self, config: ProjectConfig, ndk_tools: NdkTools):
        self.config = config
        self.ndk_tools = ndk_tools
        self.root = config.project_root
        self.source_dir = self.root / "lib/native/rust"
        self.output_dir = self.root / "build/native/rust"

    def build_all(self) -> None:
        cargo_file = self.source_dir / "Cargo.toml"
        if not cargo_file.is_file():
            raise RuntimeError(f"[Rust] Source directory not ready: missing {cargo_file}")
        abis = configured_abis(self.config)
        print(f"[Rust] Building Android shared library from {self.source_dir}")
        print("[Rust] Host CLI/ELF is not built by this script")
        print(f"[Rust] NDK: {self.ndk_tools.ndk_dir}")
        print(f"[Rust] Building for ABIs: {', '.join(abis)}")
        for abi in abis:
            self.build_for_abi(abi)

    def build_for_abi(self, abi: str) -> None:
        print(f"[building] Building for {abi} (Rust)...")
        # Mihomo's common/yaml is a thin wrapper around go.yaml.in/yaml/v3. Keep this
        # library independent of the selected kernel (including non-Go kernels).
        yaml_dir = self.root / "build/native/yaml" / abi
        yaml_dir.mkdir(parents=True, exist_ok=True)
        yaml_library = yaml_dir / "libprofileyaml.so"
        result = execute_command(
            [
                "go", "build", "-trimpath", "-mod=readonly", "-buildmode=c-shared",
                # A kernel shell may dlclose liboverride; Go's runtime threads must remain mapped.
                "-ldflags", "-s -w -extldflags=-Wl,-soname,libprofileyaml.so,-z,nodelete",
                "-o", str(yaml_library), "./cmd/yaml",
            ],
            working_dir=self.root / "lib/native/yaml",
            environment={
                "CGO_ENABLED": "1",
                "GOOS": "android",
                "GOARCH": "arm64",
                "CC": str(self.ndk_tools.get_clang_path(abi)),
                "GOCACHE": str(self.root / "build/go-cache"),
            },
            stderr_is_error=False,
        )
        if not result.success:
            raise RuntimeError(f"[YAML] Failed to build {abi}: {command_failure(result)}")
        ndk_dir = str(self.ndk_tools.ndk_dir)
        # Honor the caller-selected toolchain. CI's fixed nightly date is defined in
        # reusable-build-native-abi.yml and updated only after Boa Android validation.
        # Hardcoding "nightly" here silently re-installed an unpinned toolchain that
        # lacked the aarch64-linux-android target and rust-src, failing with E0463
        # ("can't find crate for core").
        toolchain = os.environ.get("RUSTUP_TOOLCHAIN", "nightly")
        result = execute_command(
            [
                "cargo", "ndk", "-t", abi, "-o", str(self.output_dir), "build", "--release", "--lib",
            ],
            working_dir=self.source_dir,
            environment={
                "RUSTUP_TOOLCHAIN": toolchain,
                "PROFILE_YAML_LIB_DIR": str(yaml_dir),
                "RUSTFLAGS": "-Cpanic=unwind -C link-arg=-Wl,-soname,liboverride.so",
                "ANDROID_NDK_HOME": ndk_dir,
                "ANDROID_NDK_ROOT": ndk_dir,
                "NDK_HOME": ndk_dir,
            },
            stdout_prefix=f"[building][{abi}]",
            stderr_prefix=f"[building][{abi}]",
            stderr_is_error=False,
        )
        source_lib = self.output_dir / abi / "liboverride.so"
        if not result.success:
            raise RuntimeError(f"[building] Failed to build {abi} (Rust): {command_failure(result)}")
        if not source_lib.is_file():
            raise RuntimeError(f"[building] Output library not found: {source_lib}")
        destination = self.root / "jniLibs" / abi / "liboverride.so"
        destination.parent.mkdir(parents=True, exist_ok=True)
        destination.write_bytes(source_lib.read_bytes())
        destination.with_name(yaml_library.name).write_bytes(yaml_library.read_bytes())
        print(f"[Rust] Copied to {destination}")
