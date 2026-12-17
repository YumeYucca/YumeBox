"""Mihomo Go shared-core builder."""

from __future__ import annotations

import os
from pathlib import Path
import shutil
from typing import Any

from .channels import apply_kernel_patches, resolve_patch_dirs
from .command import command_failure, execute_command
from .config import NdkTools, ProjectConfig, configured_abis
from .version import (
    DEFAULT_KERNEL_DIRECTORIES,
    CoreVersionStamp,
    resolve_core_version_stamp,
    write_core_version_stamp,
)


class GoCoreBuilder:
    ABI_TO_GO_ARCH = {"arm64-v8a": "arm64"}
    OUTPUT_LIBRARY_NAME = "libmihomocore.so"
    ANDROID_PACKED_RELOCATIONS_LDFLAG = "-extldflags=-Wl,--pack-dyn-relocs=android"

    def __init__(
        self,
        config: ProjectConfig,
        ndk_tools: NdkTools,
        *,
        channel: dict[str, Any] | None = None,
        patch_dirs: list[Path] | None = None,
    ):
        self.config = config
        self.ndk_tools = ndk_tools
        self.channel = channel
        self.root = config.project_root
        self.source_dir = self.root / "kernel/adapters/mihomo"
        self.output_dir = self.root / "build/native/go-core"
        self.app_jni_root = self.root / "jniLibs"
        source_override = os.environ.get("KERNEL_SOURCE_DIR", "").strip()
        self.mihomo_dir = self.root / (
            source_override
            or (channel.get("sourceDir") if channel else "")
            or config.get_string("external.mihomo.dir", DEFAULT_KERNEL_DIRECTORIES["mihomo"])
        )
        self.patch_dirs = (
            patch_dirs if patch_dirs is not None else resolve_patch_dirs(self.root, "mihomo", channel)
        )
        if os.environ.get("GOLANG_BUILDTAGS"):
            self.build_tags = config.get_csv("golang.buildTags", "cmfa")
        elif channel and channel.get("buildTags"):
            self.build_tags = [tag.strip() for tag in str(channel["buildTags"]).split(",") if tag.strip()]
        else:
            self.build_tags = config.get_csv("golang.buildTags", "cmfa")
        self.build_flags = config.get_csv("golang.buildFlags", "-trimpath")
        self.package_name = config.get_string("golang.packageName", "cfa/native")
        self.core_version_stamp: CoreVersionStamp | None = None

    def build_all(self) -> None:
        if not self.source_dir.exists():
            raise RuntimeError(f"[GoCore] Source directory not found: {self.source_dir}")
        self.apply_kernel_patches()
        if "with_ebpf" in self.build_tags and not (self.mihomo_dir / "listener/sing_ebpf").is_dir():
            raise RuntimeError(
                "[GoCore] Build tag with_ebpf requires "
                f"{self.mihomo_dir / 'listener/sing_ebpf'}, which the selected kernel source does not provide"
            )
        branch_override = (
            self.channel.get("name") or self.channel.get("id")
            if self.channel and not os.environ.get("EXTERNAL_MIHOMO_BRANCH")
            else None
        )
        self.core_version_stamp = resolve_core_version_stamp(
            self.config,
            self.root,
            source_dir=self.mihomo_dir,
            branch_override=branch_override,
        )
        abis = configured_abis(self.config)
        write_core_version_stamp(self.core_version_stamp, abis, self.root)
        print(f"[GoCore] Building shared core ({self.OUTPUT_LIBRARY_NAME}) for ABIs: {', '.join(abis)}")
        for abi in abis:
            self.build_for_abi(abi)

    def apply_kernel_patches(self) -> None:
        apply_kernel_patches(self.mihomo_dir, self.patch_dirs, label="GoCore", runtime="mihomo")

    def build_for_abi(self, abi: str) -> None:
        arch = self.ABI_TO_GO_ARCH.get(abi)
        if not arch:
            raise RuntimeError(f"[GoCore] Unsupported ABI: {abi}")
        print(f"[building] Building for {abi} (Go shared core, arch: {arch})...")
        output_file = self.output_dir / abi / self.OUTPUT_LIBRARY_NAME
        output_file.parent.mkdir(parents=True, exist_ok=True)
        flags = self.merge_core_ldflags(self.build_flags, self.core_version_stamp)
        command = ["go", "build", "-buildmode", "c-shared"]
        default_source = (self.root / "kernel/sources/mihomo").resolve()
        if self.mihomo_dir.resolve() != default_source:
            modfile = output_file.parent / "adapter.mod"
            source_mod = (self.source_dir / "go.mod").read_text(encoding="utf-8")
            target_path = self.mihomo_dir.resolve().as_posix()
            lines = [
                f"replace github.com/metacubex/mihomo => {target_path}"
                if line.strip().startswith("replace github.com/metacubex/mihomo =>")
                else line
                for line in source_mod.splitlines()
            ]
            modfile.write_text("\n".join(lines) + "\n", encoding="utf-8")
            source_sum = self.source_dir / "go.sum"
            if source_sum.is_file():
                shutil.copy2(source_sum, output_file.parent / "adapter.sum")
            command.extend(["-modfile", str(modfile), "-mod=mod"])
        command.extend(flags)
        if self.build_tags:
            command.extend(["-tags", ",".join(self.build_tags)])
        command.extend(["-o", str(output_file), self.package_name])
        result = execute_command(
            command,
            working_dir=self.source_dir,
            environment={
                "CGO_ENABLED": "1",
                "GOOS": "android",
                "GOARCH": arch,
                "CC": str(self.ndk_tools.get_clang_path(abi)),
                "GOCACHE": str(self.root / "build/go-cache"),
            },
            stdout_prefix=f"[building][{abi}]",
            stderr_prefix=f"[building][{abi}]",
            stderr_is_error=False,
        )
        if not result.success or not output_file.is_file():
            raise RuntimeError(f"[GoCore] Failed to build {abi}: {command_failure(result)}")
        self.stage_artifact(output_file, abi)

    def stage_artifact(self, source: Path, abi: str) -> Path:
        """Write the built core to its channel-scoped output and the jniLibs bundle."""
        channel_id = (self.channel or {}).get("id")
        if channel_id:
            kernel_root = self.root / "build/native/kernels" / channel_id
            kernel_lib = kernel_root / abi / self.OUTPUT_LIBRARY_NAME
            kernel_lib.parent.mkdir(parents=True, exist_ok=True)
            kernel_lib.write_bytes(source.read_bytes())
            kernel_root.joinpath("kernel.properties").write_text(
                f"kernel.channel={channel_id}\n"
                f"kernel.runtime=mihomo\n"
                f"kernel.library={self.OUTPUT_LIBRARY_NAME}\n",
                encoding="utf-8",
            )
            if self.core_version_stamp is not None:
                kernel_root.joinpath("core-version.properties").write_text(
                    self.core_version_stamp.to_properties_text(), encoding="utf-8"
                )
        destination = self.app_jni_root / abi / self.OUTPUT_LIBRARY_NAME
        destination.parent.mkdir(parents=True, exist_ok=True)
        destination.write_bytes(source.read_bytes())
        print(f"[GoCore] Staged core for channel={channel_id or 'default'}: {destination}")
        return destination

    @classmethod
    def merge_core_ldflags(cls, base_flags: list[str], stamp: CoreVersionStamp | None) -> list[str]:
        additions = [cls.ANDROID_PACKED_RELOCATIONS_LDFLAG]
        if stamp and stamp.commit != "unknown":
            additions.extend([
                f"-X github.com/metacubex/mihomo/constant.Version={stamp.display_version.lower()}",
                f"-X github.com/metacubex/mihomo/constant.BuildTime={stamp.build_time}",
            ])
        inject = " ".join(additions)
        flags = list(base_flags)
        try:
            index = flags.index("-ldflags")
        except ValueError:
            flags.extend(["-ldflags", f"-s -w {inject}"])
        else:
            if index + 1 < len(flags):
                flags[index + 1] = f"{flags[index + 1].strip()} {inject}"
            else:
                flags.insert(index + 1, f"-s -w {inject}")
        return flags
