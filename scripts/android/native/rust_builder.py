"""Rust Android shared-library builder."""

from __future__ import annotations

import os
from pathlib import Path
import shutil

from .command import command_failure, execute_command
from .config import NdkTools, ProjectConfig, configured_abis


class RustBuilder:
    def __init__(self, config: ProjectConfig, ndk_tools: NdkTools):
        self.config = config
        self.ndk_tools = ndk_tools
        self.root = config.project_root
        self.source_dir = self.root.parent / "override/rust"
        self.target_dir = Path(os.environ.get("CARGO_TARGET_DIR") or self.source_dir / "target").resolve()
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
        ndk_dir = str(self.ndk_tools.ndk_dir)
        # Honor the caller-selected toolchain. CI's fixed nightly date is defined in
        # reusable-build-native-abi.yml and updated only after Boa Android validation.
        # Hardcoding "nightly" here silently re-installed an unpinned toolchain that
        # lacked the aarch64-linux-android target and rust-src, failing with E0463
        # ("can't find crate for core").
        toolchain = os.environ.get("RUSTUP_TOOLCHAIN", "nightly")
        result = execute_command(
            [
                "cargo", "ndk", "-t", abi, "rustc", "--release", "--locked", "--lib",
                "--crate-type", "staticlib", "--target-dir", str(self.target_dir),
            ],
            working_dir=self.source_dir,
            environment={
                "RUSTUP_TOOLCHAIN": toolchain,
                "RUSTFLAGS": "-Cpanic=unwind",
                "ANDROID_NDK_HOME": ndk_dir,
                "ANDROID_NDK_ROOT": ndk_dir,
                "NDK_HOME": ndk_dir,
            },
            stdout_prefix=f"[building][{abi}]",
            stderr_prefix=f"[building][{abi}]",
            stderr_is_error=False,
        )
        if not result.success:
            raise RuntimeError(f"[building] Failed to build {abi} (Rust): {command_failure(result)}")

        # Android supports Go c-shared but not c-archive. Let Go do the final link
        # and retain Rust's JNI entry points, which have no callers in the Go code.
        archive = self.target_dir / "aarch64-linux-android/release/liboverride.a"
        exports = self.source_dir / "override.map"
        link_flags = (
            "-Wl,-soname,liboverride.so,-z,nodelete,-z,defs,--gc-sections "
            f'-Wl,--whole-archive "{archive.as_posix()}" -Wl,--no-whole-archive '
            f'"-Wl,--version-script={exports.as_posix()}" -lm -llog -ldl'
        )
        source_lib = self.output_dir / abi / "liboverride.so"
        source_lib.parent.mkdir(parents=True, exist_ok=True)
        # Go's build cache does not track changes to the external Rust archive.
        source_lib.unlink(missing_ok=True)
        result = execute_command(
            [
                "go", "build", "-trimpath", "-mod=readonly", "-buildmode=c-shared",
                "-ldflags", f"-s -w '-extldflags={link_flags}'",
                "-o", str(source_lib), "./cmd/yaml",
            ],
            working_dir=self.source_dir.parent / "yaml",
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
            raise RuntimeError(f"[Rust] Failed to link liboverride.so: {command_failure(result)}")
        destination = self.root / "jniLibs" / abi / "liboverride.so"
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source_lib, destination)
        destination.with_name("libprofileyaml.so").unlink(missing_ok=True)
        print(f"[Rust] Copied to {destination}")
