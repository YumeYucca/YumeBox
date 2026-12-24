"""Command-line orchestration for native builds."""

from __future__ import annotations

import argparse
from pathlib import Path
import shutil
import sys

from .adapter_core import RustCoreBuilder
from .channels import load_channels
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
    available = ", ".join(sorted(load_channels(Path(__file__).resolve().parents[2]))) or "none"
    result.add_argument(
        "--channel",
        default=None,
        help=f"Channel id from kernel/channels.json ({available}); required for --core (no implicit default)",
    )
    result.add_argument(
        "--runtime",
        default=None,
        help="Standalone kernel runtime adapter to build (mihomo, concord, clash-rs, meow-rs); mutually exclusive with --channel",
    )
    result.add_argument("--clean", action="store_true", help="Clean build outputs")
    result.add_argument("--all", action="store_true", help="Build everything (requires --channel or --runtime)")
    return result


def clean_build_outputs(root: Path) -> None:
    print("[Clean] Removing build outputs...")
    for relative in ("build/native", "build/generated"):
        shutil.rmtree(root / relative, ignore_errors=True)
    for name in ("geoip.metadb.xz", "geosite.dat.xz", "ASN.mmdb.xz"):
        (root / "app/assets" / name).unlink(missing_ok=True)
    for abi in ("arm64-v8a",):
        for name in ("libpreview.so", "libmihomocore.so", "liboverride.so", "libloader.so", "libcompat.so", "core-version.properties", "kernel.properties"):
            (root / "jniLibs" / abi / name).unlink(missing_ok=True)
    (root / "build/generated/core-version.properties").unlink(missing_ok=True)
    print("[Clean] Done")


def resolve_kernel(root: Path, channel_id: str | None, runtime_name: str | None) -> tuple[dict | None, str | None, str]:
    channels = load_channels(root)
    if channel_id is not None and runtime_name is not None:
        print("[Core] --channel and --runtime are mutually exclusive")
        return None, None, "usage"
    if channel_id is not None:
        channel = channels.get(channel_id.lower())
        if channel is None:
            available = ", ".join(sorted(channels)) or "(none)"
            print(f"[Core] Unknown channel '{channel_id}' in kernel/channels.json. Available: {available}")
            return None, None, "error"
        return channel, str(channel["runtime"]), "ok"
    if runtime_name is not None:
        runtime = runtime_name.lower()
        for entry in channels.values():
            if entry.get("runtime") == runtime:
                return entry, runtime, "ok"
        available = ", ".join(sorted({str(entry.get("runtime")) for entry in channels.values()})) or "(none)"
        print(f"[Core] Unknown runtime '{runtime_name}'. Available: {available}")
        return None, None, "error"
    return None, None, "missing"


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

    channel, runtime, state = resolve_kernel(root, args.channel, args.runtime)
    if state in {"error", "usage"}:
        return 1
    if state == "missing" and build_core:
        channels = ", ".join(sorted(load_channels(root))) or "(none)"
        print(
            "[Core] No kernel selected. Pass --channel <id> or --runtime <name> "
            f"(available channels: {channels}); there is no implicit default."
        )
        return 2
    if channel is not None:
        print(f"[Core] Selected {'channel ' + args.channel if args.channel else 'runtime ' + (runtime or '')}: runtime={runtime}")

    needs_ndk = build_core or build_shell or build_rust or build_loader or build_compat
    ndk_tools = NdkTools(config) if needs_ndk else None
    if ndk_tools:
        print(f"NDK: {ndk_tools.ndk_dir}")
    print(f"Go: {'OK' if command_exists('go') else 'NOT FOUND'}")
    print(f"Rust: {'OK' if command_exists('cargo') else 'NOT FOUND'}")
    print("XZ: Python standard library lzma")

    try:
        if build_core and runtime == "mihomo":
            GoCoreBuilder(config, ndk_tools, channel=channel).build_all()
        if build_shell:
            shell_builder(config, ndk_tools).build_all()
        if build_rust:
            RustBuilder(config, ndk_tools).build_all()
        if build_loader:
            loader_builder(config, ndk_tools).build_all()
        if build_compat:
            compat_builder(config, ndk_tools).build_all()
        if build_core and runtime != "mihomo":
            RustCoreBuilder(config, ndk_tools, runtime, channel=channel).build_all()
        if download_geo:
            failed = ResourceDownloader(config).download_geo_files()
            if failed:
                print(f"[Geo] Missing required databases: {', '.join(failed)}")
                return 1
    except (RuntimeError, ValueError) as error:
        print(error, file=sys.stderr)
        return 1
    print("=== Build Complete ===")
    return 0
