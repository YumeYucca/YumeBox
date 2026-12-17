"""Rust kernel adapter builder (shell ABI v3)."""

from __future__ import annotations

from pathlib import Path
import os
import shutil
from typing import Any

from .channels import apply_kernel_patches, resolve_patch_dirs
from .command import command_failure, execute_command
from .config import NdkTools, ProjectConfig, SystemDetector, configured_abis
from .version import (
    DEFAULT_KERNEL_DIRECTORIES,
    CoreVersionStamp,
    resolve_core_version_stamp,
    write_core_version_stamp,
)


class RustCoreBuilder:
    """Builds kernel/adapters/<runtime> against the fetched upstream kernel tree."""

    OUTPUT_LIBRARY_NAME = "libmihomocore.so"

    def __init__(
        self,
        config: ProjectConfig,
        ndk_tools: NdkTools,
        runtime: str,
        *,
        channel: dict[str, Any] | None = None,
        patch_dirs: list[Path] | None = None,
    ):
        self.config = config
        self.ndk_tools = ndk_tools
        self.runtime = runtime
        self.channel = channel
        self.root = config.project_root
        self.adapter_dir = self.root / "kernel/adapters" / runtime
        source_override = os.environ.get("KERNEL_SOURCE_DIR", "").strip()
        self.kernel_dir = self.root / (
            source_override
            or (channel.get("sourceDir") if channel else "")
            or config.get_string(
                f"external.{runtime}.dir",
                DEFAULT_KERNEL_DIRECTORIES.get(runtime, f"kernel/sources/{runtime}"),
            )
        )
        self.patch_dirs = (
            patch_dirs if patch_dirs is not None else resolve_patch_dirs(self.root, runtime, channel)
        )
        self.target_dir = self.root / "build/native/adapters" / runtime
        self.app_jni_root = self.root / "jniLibs"
        self.core_version_stamp: CoreVersionStamp | None = None

    def ensure_available(self) -> None:
        manifest = self.adapter_dir / "Cargo.toml"
        if not manifest.is_file():
            raise RuntimeError(
                f"[Core] Kernel runtime '{self.runtime}' is not available: missing {manifest}"
            )
        if not (self.kernel_dir / "Cargo.toml").is_file():
            raise RuntimeError(
                f"[Core] Kernel source for '{self.runtime}' is not available: "
                f"missing {self.kernel_dir / 'Cargo.toml'}"
            )

    def build_all(self) -> None:
        self.ensure_available()
        self.apply_kernel_patches()
        self.sync_cargo_lock()
        branch_override = (
            self.channel.get("name") or self.channel.get("id")
            if self.channel and not os.environ.get(f"EXTERNAL_{self.runtime.upper().replace('-', '_')}_BRANCH")
            else None
        )
        stamp = resolve_core_version_stamp(
            self.config,
            self.root,
            runtime=self.runtime,
            source_dir=self.kernel_dir,
            branch_override=branch_override,
        )
        abis = configured_abis(self.config)
        write_core_version_stamp(stamp, abis, self.root, label="Core")
        self.core_version_stamp = stamp
        print(
            f"[Core] Building {self.runtime} adapter ({self.OUTPUT_LIBRARY_NAME}) "
            f"for ABIs: {', '.join(abis)}"
        )
        for abi in abis:
            self.build_for_abi(abi)

    def apply_kernel_patches(self) -> None:
        apply_kernel_patches(self.kernel_dir, self.patch_dirs, label="Core", runtime=self.runtime)

    def sync_cargo_lock(self) -> None:
        upstream_lock = self.kernel_dir / "Cargo.lock"
        if upstream_lock.is_file():
            shutil.copy2(upstream_lock, self.adapter_dir / "Cargo.lock")
            print(f"[Core] Synced Cargo.lock from {upstream_lock}")

    def build_env(self, abi: str) -> dict[str, str]:
        if abi != "arm64-v8a":
            raise RuntimeError(f"[Core] Unsupported ABI: {abi}")
        api = self.ndk_tools.get_min_android_api()
        target_triple = f"aarch64-linux-android{api}"
        sysroot = self.ndk_tools.get_sysroot_path().as_posix()
        ar = self.ndk_tools.get_ar_path()
        ranlib = self.ndk_tools.get_ranlib_path()
        real_clang = self.ndk_tools.get_real_clang_path()
        real_cxx = self.ndk_tools.get_real_cxx_path()
        ndk_dir = str(self.ndk_tools.ndk_dir)

        shared_rustflags = (
            "-C link-arg=-Wl,-z,max-page-size=16384 "
            "-C link-arg=-Wl,-soname,libmihomocore.so "
            "-C link-arg=-Wl,--no-undefined "
            "-C link-arg=-lc++abi "
            "-C link-arg=-Wl,--exclude-libs,libc++_static.a "
            "-C link-arg=-Wl,--exclude-libs,libc++abi.a"
        )
        if SystemDetector.os_name() == "windows":
            cc = str(real_clang)
            cxx = str(real_cxx)
            linker = str(real_clang)
            target_flags = f"--target={target_triple} --sysroot={sysroot}"
            rustflags = f"-C link-arg=--target={target_triple} {shared_rustflags}"
        else:
            clang_wrapper = self.ndk_tools.get_clang_path(abi)
            cxx_wrapper = self.ndk_tools.get_cxx_path(abi)
            cc = str(clang_wrapper)
            cxx = str(cxx_wrapper)
            linker = str(clang_wrapper)
            target_flags = None
            rustflags = shared_rustflags

        env: dict[str, str] = {
            "ANDROID_NDK_HOME": ndk_dir,
            "ANDROID_NDK_ROOT": ndk_dir,
            "NDK_HOME": ndk_dir,
            "AR_aarch64_linux_android": str(ar),
            "RANLIB_aarch64_linux_android": str(ranlib),
            "BORING_BSSL_RUST_CPPLIB_aarch64_linux_android": "c++_static",
            "CXXSTDLIB_aarch64_linux_android": "c++_static",
            "CLANG_PATH": str(real_clang),
            "BINDGEN_EXTRA_CLANG_ARGS_aarch64_linux_android": (
                f"--target={target_triple} --sysroot={sysroot}"
            ),
            "CARGO_TARGET_AARCH64_LINUX_ANDROID_LINKER": linker,
            "CARGO_TARGET_DIR": str(self.target_dir),
            "RUSTFLAGS": rustflags,
        }
        # boring-sys forwards target-specific CC/CXX to CMake alongside the Android
        # toolchain file; the two compiler paths fight over CMakeCache. Plain CC/CXX
        # still reaches target build scripts through cc-rs, while host build
        # dependencies ignore it.
        if SystemDetector.os_name() == "windows":
            env["CC_aarch64_linux_android"] = cc
            env["CXX_aarch64_linux_android"] = cxx
        else:
            env["CC"] = cc
            env["CXX"] = cxx
        if target_flags is not None:
            env["CFLAGS_aarch64_linux_android"] = target_flags
            env["CXXFLAGS_aarch64_linux_android"] = target_flags
        libclang_dir = self.ndk_tools.get_libclang_dir()
        if libclang_dir is not None:
            env["LIBCLANG_PATH"] = str(libclang_dir)

        tool_dirs: list[str] = [str(self.ndk_tools.toolchain_bin_dir)]
        try:
            cmake = self.ndk_tools.get_cmake_path()
            tool_dirs.append(str(cmake.parent))
        except RuntimeError:
            pass
        try:
            ninja = self.ndk_tools.get_ninja_path()
            tool_dirs.append(str(ninja.parent))
            env["CMAKE_MAKE_PROGRAM"] = str(ninja)
            env["CMAKE_GENERATOR"] = "Ninja"
        except RuntimeError:
            pass
        existing_path = os.environ.get("PATH", "")
        env["PATH"] = os.pathsep.join(
            [*dict.fromkeys(tool_dirs), *( [existing_path] if existing_path else [] )]
        )
        return env

    def build_for_abi(self, abi: str) -> None:
        if abi != "arm64-v8a":
            raise RuntimeError(f"[Core] Unsupported ABI: {abi}")
        print(f"[building] Building for {abi} ({self.runtime} adapter)...")
        env = self.build_env(abi)
        result = execute_command(
            [
                "cargo",
                "build",
                "--release",
                "--lib",
                "--target",
                "aarch64-linux-android",
            ],
            working_dir=self.adapter_dir,
            environment=env,
            stdout_prefix=f"[building][{abi}]",
            stderr_prefix=f"[building][{abi}]",
            stderr_is_error=False,
        )
        source_lib = self.target_dir / "aarch64-linux-android/release" / self.OUTPUT_LIBRARY_NAME
        if not result.success:
            raise RuntimeError(
                f"[Core] Failed to build {self.runtime} for {abi}: {command_failure(result)}"
            )
        if not source_lib.is_file():
            raise RuntimeError(f"[Core] Output library not found: {source_lib}")
        channel_id = (self.channel or {}).get("id")
        if channel_id:
            kernel_root = self.root / "build/native/kernels" / channel_id
            kernel_lib = kernel_root / abi / self.OUTPUT_LIBRARY_NAME
            kernel_lib.parent.mkdir(parents=True, exist_ok=True)
            kernel_lib.write_bytes(source_lib.read_bytes())
            kernel_root.joinpath("kernel.properties").write_text(
                f"kernel.channel={channel_id}\n"
                f"kernel.runtime={self.runtime}\n"
                f"kernel.library={self.OUTPUT_LIBRARY_NAME}\n",
                encoding="utf-8",
            )
            if self.core_version_stamp is not None:
                kernel_root.joinpath("core-version.properties").write_text(
                    self.core_version_stamp.to_properties_text(), encoding="utf-8"
                )
        destination = self.app_jni_root / abi / self.OUTPUT_LIBRARY_NAME
        destination.parent.mkdir(parents=True, exist_ok=True)
        destination.write_bytes(source_lib.read_bytes())
        print(f"[Core] Staged core for channel={channel_id or self.runtime}: {destination}")
