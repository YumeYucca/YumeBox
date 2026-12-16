"""Command-line orchestration for native builds."""

from __future__ import annotations

import argparse
from pathlib import Path
import shutil

from .adapter_core import RustCoreBuilder
from .channels import find_channel
from .cmake_builder import compat_builder, loader_builder, shell_builder
from .command import command_exists
from .config import NdkTools, ProjectConfig, SystemDetector
from .geo import ResourceDownloader
from .go_core import GoCoreBuilder
from .rust_builder import RustBuilder


MESSAGE = r"""
__   __                             ____
\ \ / /  _   _   _ __ ___     ___  | __ )    ___   __  __
 \ V /  | | | | | '_ ` _ \   / _ \ |  _ \   / _ \  \ \/ /
  | |   | |_| | | | | | | | |  __/ | |_) | | (_) |  >  <
  |_|    \__,_| |_| |_| |_|  \___| |____/   \___/  /_/\_\
""".strip()


def parser() -> argparse.ArgumentParser:
    result = argparse.ArgumentParser(description="YumeBox Native Build Tool")
    result.add_argument("--core", action="store_true", help="Build the selected kernel core shared library")
    result.add_argument("--go", action="store_true", help="Compatibility alias of --core")
    result.add_argument("--coreexe", action="store_true", help="Compatibility alias of --core")
    result.add_argument("--shell", action="store_true", help="Build only the mihomo PIE shells")
    result.add_argument("--rust", action="store_true", help="Build Rust config compiler")
    result.add_argument("--loader", action="store_true", help="Build the C/liblzma native payload extractor")
    result.add_argument("--compat", action="store_true", help="Build the out-of-process core bridge")
    result.add_argument("--geo", action="store_true", help="Download and compress Geo databases")
    result.add_argument("--channel", default=None, help="Channel id from kernel/channels.json (alpha, meta, smart, ebpf, concord, clash-rs, meow-rs)")
    result.add_argument("--runtime", default=None, help="Kernel runtime adapter to build (mihomo, concord, clash-rs, meow-rs)")
    result.add_argument("--clean", action="store_true", help="Clean build outputs")
    result.add_argument("--all", action="store_true", help="Build everything")
    return result


def clean_build_outputs(root: Path) -> None:
    print("[Clean] Removing build outputs...")
    for relative in ("build/native", "build/generated"):
        shutil.rmtree(root / relative, ignore_errors=True)
    for name in ("geoip.metadb.xz", "geosite.dat.xz", "ASN.mmdb.xz"):
        (root / "app/assets" / name).unlink(missing_ok=True)
    for abi in ("arm64-v8a",):
        for name in ("libmihomo.so", "libpreview.so", "libmihomocore.so", "liboverride.so", "libloader.so", "libcompat.so", "core-version.properties"):
            (root / "jniLibs" / abi / name).unlink(missing_ok=True)
    (root / "build/generated/core-version.properties").unlink(missing_ok=True)
    print("[Clean] Done")


def main(argv: list[str] | None = None) -> int:
    args = parser().parse_args(argv)
    root = Path(__file__).resolve().parents[2]
    if args.clean:
        clean_build_outputs(root)
        return 0

    print(MESSAGE)
    print("=== YumeBox Native Build Tool ===")
    print(f"OS: {SystemDetector.os_name()}, Host: {SystemDetector.host_tag()}")
    config = ProjectConfig(root)
    explicit = any((args.core, args.go, args.coreexe, args.shell, args.rust, args.loader, args.compat, args.geo, args.all))
    build_core = not explicit or args.all or args.core or args.go or args.coreexe
    build_shell = build_core or args.all or args.shell
    build_rust = not explicit or args.all or args.rust
    build_loader = not explicit or args.all or args.loader
    build_compat = not explicit or args.all or args.compat
    download_geo = not explicit or args.all or args.geo
    needs_ndk = build_core or build_shell or build_rust or build_loader or build_compat
    ndk_tools = NdkTools(config) if needs_ndk else None
    if ndk_tools:
        print(f"NDK: {ndk_tools.ndk_dir}")
    print(f"Go: {'OK' if command_exists('go') else 'NOT FOUND'}")
    print(f"Rust: {'OK' if command_exists('cargo') else 'NOT FOUND'}")
    print("XZ: Python standard library lzma")

    channel = find_channel(root, args.channel)
    if args.channel and channel is None:
        print(f"[Core] Unknown channel '{args.channel}' in kernel/channels.json")
        return 1
    if channel is not None:
        runtime = channel["runtime"]
        if args.runtime is not None and args.runtime != runtime:
            print(f"[Core] Channel '{args.channel}' uses runtime '{runtime}', not '{args.runtime}'")
            return 1
    else:
        runtime = args.runtime or "mihomo"

    if build_core:
        try:
            if runtime == "mihomo":
                GoCoreBuilder(config, ndk_tools, channel=channel).build_all()
            else:
                RustCoreBuilder(config, ndk_tools, runtime, channel=channel).build_all()
        except RuntimeError as error:
            print(error)
            return 1
    if build_shell:
        shell_builder(config, ndk_tools).build_all()
    if build_rust:
        RustBuilder(config, ndk_tools).build_all()
    if build_loader:
        loader_builder(config, ndk_tools).build_all()
    if build_compat:
        compat_builder(config, ndk_tools).build_all()
    if download_geo:
        failed = ResourceDownloader(config).download_geo_files()
        if failed:
            print(f"[Geo] Missing required databases: {', '.join(failed)}")
            return 1
    print("=== Build Complete ===")
    return 0
