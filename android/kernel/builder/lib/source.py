"""Source acquisition, template checks, and artifact commands."""

from __future__ import annotations

import argparse
from collections.abc import Sequence
import json
import os
from pathlib import Path
import re
import shutil
import stat
import struct

from .common import (
    ABI,
    DEFAULT_CONFIG,
    HEX_COMMIT,
    RUNTIMES,
    authenticated_url,
    command,
    default_source_dir,
    error,
    read_json,
    read_properties,
    write_json,
)


def detect_upstream(args: argparse.Namespace) -> None:
    rows = command(
        ["git", "ls-remote", authenticated_url(args.repository, args.token), args.ref],
        capture=True,
    ).splitlines()
    if not rows:
        error(f"Unable to resolve upstream ref: {args.repository} {args.ref}")
    commit = rows[0].split()[0]
    if not re.fullmatch(r"[0-9a-f]{40}", commit):
        error(f"Invalid upstream commit: {commit}")
    write_json(
        Path(args.output),
        {
            "id": args.channel_id,
            "repository": args.repository,
            "ref": args.ref,
            "commit": commit,
        },
    )


def verify_native_source(args: argparse.Namespace) -> None:
    root = Path(args.root)
    runtime = getattr(args, "runtime", "mihomo") or "mihomo"
    if runtime not in RUNTIMES:
        error(f"Unsupported kernel runtime: {runtime}")
    required = [
        "../scripts/android/native-build.py",
        "../scripts/android/native/cli.py",
        "kernel/abi/kernel_abi.h",
        "kernel/shell/CMakeLists.txt",
        "kernel/shell/shell.c",
        "kernel/channels.json",
        "kernel.properties",
    ]
    if runtime == "mihomo":
        required.extend(
            (
                "kernel/adapters/mihomo/native/entry.go",
                "kernel/adapters/mihomo/go.mod",
            )
        )
    else:
        required.extend(
            (
                f"kernel/adapters/{runtime}/Cargo.toml",
                f"kernel/adapters/{runtime}/src/lib.rs",
            )
        )
    for relative in required:
        if not (root / relative).is_file():
            error(f"Missing native source contract file: {root / relative}")


def configure_template(args: argparse.Namespace) -> None:
    Path(args.root, "local.properties").write_text(
        f"sdk.dir={args.sdk}\nndk.dir={args.sdk}/ndk/{args.ndk}\n",
        encoding="utf-8",
    )


def kernel_source_dir(args: argparse.Namespace) -> Path:
    runtime = getattr(args, "runtime", "mihomo") or "mihomo"
    if runtime not in RUNTIMES:
        error(f"Unsupported kernel runtime: {runtime}")
    source_dir = getattr(args, "source_dir", "") or default_source_dir(runtime)
    if source_dir.startswith("/") or ".." in Path(source_dir).parts:
        error(f"Invalid kernel source directory: {source_dir}")
    return Path(source_dir)


def _remove_readonly(func, path: str, _exc_info) -> None:
    os.chmod(path, stat.S_IWRITE)
    func(path)


def fetch_source(args: argparse.Namespace) -> None:
    target = Path(args.root, kernel_source_dir(args))
    expected = read_json(Path(args.expected)).get("commit", "")
    if not HEX_COMMIT.fullmatch(expected):
        error(f"Invalid expected kernel commit: {expected}")
    if target.exists():
        try:
            shutil.rmtree(target, onerror=_remove_readonly)
        except OSError as exc:
            error(f"Unable to remove existing source tree {target}: {exc}")
    target.mkdir(parents=True)
    command(["git", "-C", str(target), "init", "--quiet"])
    command(
        [
            "git",
            "-C",
            str(target),
            "remote",
            "add",
            "origin",
            authenticated_url(args.repository, args.token),
        ]
    )
    command(["git", "-C", str(target), "fetch", "--depth=1", "origin", expected])
    command(["git", "-C", str(target), "checkout", "--detach", "--quiet", "FETCH_HEAD"])
    actual = command(["git", "-C", str(target), "rev-parse", "HEAD"], capture=True)
    if actual != expected:
        error(f"Kernel commit mismatch: {expected} != {actual}")
    command(["git", "-C", str(target), "remote", "set-url", "origin", args.repository])


def apply_patches(args: argparse.Namespace) -> None:
    target = Path(args.target)
    target.mkdir(parents=True, exist_ok=True)
    for raw_source in args.source.split(","):
        if not raw_source.strip():
            continue
        source = Path(raw_source)
        if not source.is_dir():
            error(f"Missing patch directory: {source}")
        for entry in source.iterdir():
            destination = target / entry.name
            if entry.is_dir():
                shutil.copytree(entry, destination, dirs_exist_ok=True)
            else:
                shutil.copy2(entry, destination)


def resolve_go_dependencies(args: argparse.Namespace) -> None:
    if (getattr(args, "runtime", "mihomo") or "mihomo") != "mihomo":
        return
    module_dir = Path(args.root, "kernel/adapters/mihomo")
    try:
        graph = json.loads(command(["go", "mod", "edit", "-json"], module_dir, capture=True))
    except (OSError, RuntimeError, ValueError) as exc:
        error(f"Unable to inspect Go dependencies: {exc}")
    drops = [
        f"-droprequire={requirement['Path']}"
        for requirement in graph.get("Require", [])
        if requirement.get("Indirect")
    ]
    if drops:
        command(["go", "mod", "edit", *drops], module_dir)
    command(["go", "mod", "tidy"], module_dir)


def record_metadata(args: argparse.Namespace) -> None:
    root = Path(args.root)
    source_dir = root / kernel_source_dir(args)
    runtime = getattr(args, "runtime", "mihomo") or "mihomo"
    source_commit = command(["git", "-C", str(source_dir), "rev-parse", "HEAD"], capture=True)
    expected = read_json(Path(args.expected))["commit"]
    if source_commit != expected:
        error(f"Kernel commit mismatch: {source_commit} != {expected}")
    template_commit = command(["git", "rev-parse", "HEAD"], root, capture=True)
    write_json(
        root / "jniLibs" / args.abi / "source.json",
        {
            "repository": args.repository,
            "ref": args.ref,
            "commit": source_commit,
            "templateCommit": template_commit,
            "runtime": runtime,
        },
    )


def copy_artifact(args: argparse.Namespace) -> None:
    source = Path(args.source)
    target = Path(args.target)
    target.mkdir(parents=True, exist_ok=True)
    for name in ("libmihomocore.so", "core-version.properties", "source.json"):
        path = source / name
        if not path.is_file():
            error(f"Missing artifact file: {path}")
        shutil.copy2(path, target / name)


def stage_verified_artifact(args: argparse.Namespace) -> None:
    root = Path(args.root)
    candidates = []
    for core in root.rglob("libmihomocore.so"):
        parts = core.parts
        if any(parts[index : index + 2] == (args.channel, args.abi) for index in range(len(parts) - 1)):
            candidates.append(core.parent)
    if len(candidates) != 1:
        error(f"Expected one core for {args.channel}, found {len(candidates)}")
    copy_artifact(argparse.Namespace(source=str(candidates[0]), target=args.target))


def valid_arm64_core(
    path: Path,
    required_symbols: str | Sequence[str] = "MihomoMain",
) -> bool:
    expected = {required_symbols} if isinstance(required_symbols, str) else set(required_symbols)
    if not expected:
        return True
    data = path.read_bytes()
    if len(data) < 64 or data[:6] != b"\x7fELF\x02\x01":
        return False
    file_type, machine = struct.unpack_from("<HH", data, 16)
    if file_type != 3 or machine != 183:
        return False
    section_offset = struct.unpack_from("<Q", data, 40)[0]
    section_size, section_count = struct.unpack_from("<HH", data, 58)
    if not section_offset or not section_size or not section_count:
        return False
    sections: list[tuple[int, int, int, int, int]] = []
    for index in range(section_count):
        offset = section_offset + index * section_size
        if offset + 64 > len(data):
            return False
        section_type = struct.unpack_from("<I", data, offset + 4)[0]
        data_offset, data_size = struct.unpack_from("<QQ", data, offset + 24)
        link = struct.unpack_from("<I", data, offset + 40)[0]
        entry_size = struct.unpack_from("<Q", data, offset + 56)[0]
        sections.append((section_type, data_offset, data_size, link, entry_size))
    found: set[str] = set()
    for section_type, data_offset, data_size, link, entry_size in sections:
        if section_type not in (2, 11) or entry_size < 8 or link >= len(sections):
            continue
        _, strings_offset, strings_size, _, _ = sections[link]
        strings = data[strings_offset : strings_offset + strings_size]
        for index in range(data_size // entry_size):
            symbol_offset = data_offset + index * entry_size
            if symbol_offset + 8 > len(data):
                continue
            name_offset = struct.unpack_from("<I", data, symbol_offset)[0]
            st_shndx = struct.unpack_from("<H", data, symbol_offset + 6)[0]
            if st_shndx == 0:
                continue
            name_end = strings.find(b"\0", name_offset)
            if name_end >= 0:
                name = strings[name_offset:name_end].decode("ascii", errors="ignore")
                if name in expected:
                    found.add(name)
                    if found == expected:
                        return True
    return False


def verify_core(args: argparse.Namespace) -> None:
    root = Path(args.root)
    cores = list(root.rglob("libmihomocore.so"))
    if len(cores) != 1:
        error(f"Expected one core under {root}, found {len(cores)}")
    core = cores[0]
    config_path = Path(getattr(args, "config", "") or DEFAULT_CONFIG)
    shell_abi = read_json(config_path).get("shellAbi", 3)
    required_symbols: tuple[str, ...] | str = (
        ("kernel_run", "kernel_descriptor") if shell_abi >= 3 else "MihomoMain"
    )
    if args.abi != ABI or not valid_arm64_core(core, required_symbols):
        error(f"Invalid Android ARM64 core: {core}")
    source_files = list(root.rglob("source.json"))
    if len(source_files) != 1:
        error(f"Expected one source.json under {root}, found {len(source_files)}")
    source = read_json(source_files[0])
    requested_runtime = getattr(args, "runtime", "") or ""
    if requested_runtime and source.get("runtime", "mihomo") != requested_runtime:
        error(
            f"Runtime mismatch in {source_files[0]}: "
            f"{source.get('runtime', 'mihomo')} != {requested_runtime}"
        )
    for key in ("commit", "templateCommit"):
        if not re.fullmatch(r"[0-9a-f]{40}", source.get(key, "")):
            error(f"Invalid {key} in {source_files[0]}")
    core_commit = read_properties(core.parent / "core-version.properties").get("core.commit", "")
    if not re.fullmatch(r"[0-9a-f]{7,40}", core_commit) or not source["commit"].startswith(core_commit):
        error(f"Core version does not match the source commit: {core}")
    print(f"Verified {core} ({args.abi})")
