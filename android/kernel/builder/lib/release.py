"""Release indexing, compression, manifest generation, and verification."""

from __future__ import annotations

import argparse
from datetime import datetime, timedelta, timezone
import hashlib
import json
import lzma
from pathlib import Path
import re
import shutil
from typing import Any
import zipfile

from .common import (
    ABI,
    DEFAULT_CONFIG,
    RUNTIMES,
    error,
    read_json,
    read_properties,
    release_version,
    streams_equal,
    write_json,
    write_outputs,
)

CST = timezone(timedelta(hours=8), "CST")
DOWNLOAD_STATS_ASSET = "kernel-download-stats.json"


def format_release_timestamp(value: str) -> str:
    try:
        parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
    except ValueError:
        return value
    if parsed.tzinfo is None:
        parsed = parsed.replace(tzinfo=timezone.utc)
    return parsed.astimezone(CST).strftime("%a %b %d %H:%M:%S %Z %Y")


def load_previous_asset_downloads(path: str) -> dict[str, int]:
    if not path:
        return {}
    candidate = Path(path)
    if not candidate.is_file():
        return {}
    data = read_json(candidate)
    assets = data.get("assets", [])
    if not isinstance(assets, list):
        return {}
    counts: dict[str, int] = {}
    for asset in assets:
        if not isinstance(asset, dict):
            continue
        name = asset.get("name")
        count = asset.get("download_count")
        if isinstance(name, str) and isinstance(count, int) and count >= 0:
            counts[name] = count
    return counts


def load_previous_download_stats(path: str) -> dict[str, Any]:
    if not path:
        return {}
    candidate = Path(path)
    if not candidate.is_file():
        return {}
    data = read_json(candidate)
    if not isinstance(data, dict) or data.get("schemaVersion") != 1 or not isinstance(data.get("kernels"), dict):
        error(f"Unsupported download stats file: {candidate}")
    return data


def merge_download_stats(
    previous: dict[str, Any],
    entries: list[dict[str, Any]],
    previous_asset_counts: dict[str, int],
    *,
    release_tag: str,
    generated_at: str,
    kind: str,
) -> dict[str, Any]:
    previous_kernels = previous.get("kernels", {})
    kernels: dict[str, dict[str, Any]] = {}
    total = 0
    for entry in entries:
        channel_id = entry["id"]
        asset = entry["asset"] if kind == "official" else "kernel-plugin.zip"
        prior = previous_kernels.get(channel_id, {})
        prior_downloads = prior.get("downloads", 0) if isinstance(prior, dict) else 0
        if not isinstance(prior_downloads, int) or prior_downloads < 0:
            prior_downloads = 0
        downloads = prior_downloads + previous_asset_counts.get(asset, 0)
        kernels[channel_id] = {"asset": asset, "downloads": downloads}
        total += downloads
    return {
        "schemaVersion": 1,
        "releaseTag": release_tag,
        "updatedAt": generated_at,
        "buildGeneratedAt": generated_at,
        "totalDownloads": total,
        "kernels": kernels,
    }


def render_release_notes(manifest: dict[str, Any], stats: dict[str, Any] | None = None) -> str:
    entries = manifest.get("kernels", [])
    release = manifest.get("release", {})
    kind = release.get("kind", "official")
    generated_at = manifest.get("generatedAt", "")
    refs = list(dict.fromkeys(entry.get("sourceRef", "") for entry in entries if entry.get("sourceRef")))
    lines = [f"Release created at {format_release_timestamp(generated_at)}"]
    if kind == "official":
        branches = ", ".join(refs) if refs else "upstream"
        lines.append(f"Synchronize {branches} branch code updates, keeping only the latest version")
    else:
        entry = entries[0] if entries else {}
        lines.append(f"Custom kernel build for {entry.get('name', entry.get('id', 'unknown'))}")
    lines.extend(["", "⚠️ Nightly builds may be unstable. Use with caution.", ""])
    lines.append(f"Kernels ({len(entries)}):" if kind == "official" else "Kernel:")
    lines.extend(
        [
            "",
            "| Kernel | Runtime | Branch | Version | Commit | Size | Downloads |",
            "| --- | --- | --- | --- | --- | --- | --- |",
        ]
    )
    total = 0
    stats_kernels = stats.get("kernels", {}) if isinstance(stats, dict) else {}
    for entry in entries:
        channel_id = entry.get("id", "")
        downloads = 0
        item = stats_kernels.get(channel_id, {}) if isinstance(stats_kernels, dict) else {}
        if isinstance(item, dict):
            value = item.get("downloads", 0)
            if isinstance(value, int) and value >= 0:
                downloads = value
        total += downloads
        size = entry.get("sizeBytes")
        size_text = f"{size / (1024 * 1024):.2f} MB" if isinstance(size, int) and size > 0 else "-"
        commit = entry.get("commit", "")
        short_commit = commit[:8] if isinstance(commit, str) else ""
        lines.append(
            f"| {entry.get('name', channel_id)} (`{channel_id}`) | "
            f"`{entry.get('runtime', 'mihomo')}` | `{entry.get('sourceRef', '')}` | "
            f"`{entry.get('version', '')}` | `{short_commit}` | {size_text} | {downloads} |"
        )
    if total == 0 and isinstance(stats, dict):
        value = stats.get("totalDownloads", 0)
        if isinstance(value, int) and value >= 0:
            total = value
    lines.extend(["", f"**Total downloads:** {total}"])
    if kind == "official":
        lines.extend(["", "_Download counts are cumulative across rolling updates of this release._"])
    manifest_url = release.get("manifestUrl")
    if manifest_url:
        lines.extend(["", f"Manifest: [`kernel-index.json`]({manifest_url})"])
    return "\n".join(lines) + "\n"


def index_cores(root: Path, abi: str) -> dict[str, Path]:
    """Index verified cores once instead of recursively scanning per channel."""
    indexed: dict[str, Path] = {}
    for path in root.rglob("libmihomocore.so"):
        parts = path.parts
        for index in range(len(parts) - 1):
            if parts[index + 1] != abi:
                continue
            channel = parts[index]
            if channel in indexed:
                error(f"Expected one verified core for {channel}, found multiple")
            indexed[channel] = path
            break
    return indexed


def compress_core(source: Path, target: Path, preset: int) -> tuple[str, int]:
    """Compress a core and checksum the final archive without loading it."""
    with (
        source.open("rb") as source_file,
        lzma.open(target, "wb", format=lzma.FORMAT_XZ, preset=preset) as compressed,
    ):
        while chunk := source_file.read(1024 * 1024):
            compressed.write(chunk)
    with target.open("rb") as compressed_file:
        digest = hashlib.file_digest(compressed_file, "sha256").hexdigest()
    return digest, target.stat().st_size


def _verify_kernel_assets(directory: Path, kernels: list[dict[str, Any]], schema_version: int, kind: str) -> None:
    for kernel in kernels:
        runtime = kernel.get("runtime", "mihomo")
        if runtime not in RUNTIMES:
            error(f"Unsupported runtime for {kernel.get('id')}: {runtime}")
        if schema_version >= 4 and not isinstance(kernel.get("runtime"), str):
            error(f"Missing runtime for {kernel.get('id')}")
        commit = kernel.get("commit", "")
        if not re.fullmatch(r"[0-9a-f]{40}", commit):
            error(f"Invalid commit for {kernel.get('id')}")
        if kind == "official" and kernel.get("version") != f"{kernel['id']}-{commit[:8]}":
            error(f"Invalid version for {kernel.get('id')}: {kernel.get('version')}")
        if (
            not kernel.get("name")
            or kernel.get("abi") != ABI
            or kernel.get("asset") != f"kernel-{kernel['id']}.so.xz"
            or kernel.get("compression") != "xz"
            or not str(kernel.get("downloadUrl", "")).startswith("https://")
            or not re.fullmatch(r"[0-9a-f]{64}", kernel.get("sha256", ""))
            or not isinstance(kernel.get("sizeBytes"), int)
            or kernel["sizeBytes"] <= 0
            or not kernel.get("sourceRepository")
            or not kernel.get("sourceRef")
            or not isinstance(kernel.get("capabilities"), list)
            or any(
                not isinstance(capability, str) or not re.fullmatch(r"[a-z0-9][a-z0-9-]*", capability)
                for capability in kernel.get("capabilities", [])
            )
        ):
            error(f"Invalid release metadata for {kernel.get('id')}")
        for key in ("sourceCommit", "templateCommit"):
            if not re.fullmatch(r"[0-9a-f]{40}", kernel.get(key, "")):
                error(f"Invalid {key} for {kernel.get('id')}")
        asset = directory / kernel["asset"]
        if not asset.is_file():
            error(f"Missing or unexpected asset: {asset}")
        with asset.open("rb") as asset_file:
            digest = hashlib.file_digest(asset_file, "sha256").hexdigest()
        if digest != kernel.get("sha256") or asset.stat().st_size != kernel.get("sizeBytes"):
            error(f"Checksum or size mismatch: {asset}")
        with lzma.open(asset, "rb") as compressed:
            compressed.read(1)


def verify_release_directory(directory: Path) -> None:
    manifest = read_json(directory / "kernel-index.json")
    release = manifest.get("release", {})
    kind = release.get("kind", "official")
    schema_version = manifest.get("schemaVersion")
    if (
        schema_version not in {3, 4}
        or manifest.get("abi") != ABI
        or kind not in {"official", "custom"}
    ):
        error("Unsupported kernel index schema, ABI, or release kind")
    kernels = manifest.get("kernels", [])
    ids = [kernel.get("id") for kernel in kernels]
    if not ids or len(ids) != len(set(ids)):
        error("Release kernel ids must be unique and non-empty")
    if kind == "custom" and len(ids) != 1:
        error("Custom releases must contain exactly one kernel")
    if manifest.get("defaultKernel") not in ids:
        error("Invalid default kernel")
    _verify_kernel_assets(directory, kernels, schema_version, kind)
    if kind == "custom":
        expected_assets = {f"kernel-{channel}.so.xz" for channel in ids}
        plugin = release.get("plugin", {})
        plugin_path = directory / plugin.get("asset", "")
        if plugin.get("asset") != "kernel-plugin.zip" or not plugin_path.is_file():
            error("Custom release must contain kernel-plugin.zip")
        try:
            with zipfile.ZipFile(plugin_path) as archive:
                if set(archive.namelist()) != {"kernel-index.json", *expected_assets}:
                    error("Custom plugin contains unexpected files")
                if json.loads(archive.read("kernel-index.json")) != manifest:
                    error("Custom plugin manifest does not match release manifest")
                for asset_name in expected_assets:
                    with (
                        archive.open(asset_name, "r") as archived,
                        (directory / asset_name).open("rb") as local,
                    ):
                        if not streams_equal(archived, local):
                            error(f"Custom plugin asset mismatch: {asset_name}")
        except (OSError, zipfile.BadZipFile, KeyError, json.JSONDecodeError) as exc:
            error(f"Invalid custom plugin: {exc}")
    print(f"Verified release assets in {directory}")


def _previous_kernels(index: Path, release_tag: str) -> dict[str, dict[str, Any]]:
    if not index.is_file():
        return {}
    try:
        manifest = read_json(index)
    except RuntimeError as exc:
        print(f"::warning::Cannot reuse previous kernel index: {exc}")
        return {}
    release = manifest.get("release", {})
    if (
        manifest.get("schemaVersion") != 4
        or not isinstance(release, dict)
        or release.get("kind") != "official"
        or release.get("tag") != release_tag
        or not isinstance(manifest.get("kernels"), list)
    ):
        return {}
    return {
        entry["id"]: entry
        for entry in manifest["kernels"]
        if isinstance(entry, dict) and isinstance(entry.get("id"), str)
    }


def package_release(args: argparse.Namespace) -> None:
    root = Path(args.root)
    output = Path(args.output)
    output.mkdir(parents=True, exist_ok=True)
    config_path = Path(getattr(args, "config", "") or DEFAULT_CONFIG)
    config = read_json(config_path)
    try:
        compression_level = int(args.compression_level)
        if not 0 <= compression_level <= 9:
            error("Compression level must be between 0 and 9")
        preset = compression_level
        channels = json.loads(args.channels_json)
    except (ValueError, json.JSONDecodeError) as exc:
        error(f"Invalid release packaging input: {exc}")
    kind = args.release_mode
    if kind not in {"official", "custom"} or not isinstance(channels, list) or not channels:
        error("Invalid release packaging mode or channel matrix")
    if any(
        not isinstance(channel, dict)
        or not isinstance(channel.get("id"), str)
        or not isinstance(channel.get("name"), str)
        or not channel.get("name")
        or not isinstance(channel.get("capabilities", []), list)
        or channel.get("runtime", "mihomo") not in RUNTIMES
        for channel in channels
    ):
        error("Invalid release channel metadata")
    channel_ids = [channel["id"] for channel in channels]
    if len(channel_ids) != len(set(channel_ids)):
        error("Release channel ids must be unique")
    plugin_url = f"https://github.com/{args.release_repository}/releases/download/{args.release_tag}/kernel-plugin.zip"
    if kind == "custom" and len(channels) != 1:
        error("Custom releases must contain exactly one kernel channel")
    core_index = index_cores(root, args.abi)
    if core_index.keys().isdisjoint(channel_ids):
        error("No verified kernels to publish")
    previous_index = Path(args.previous_index) if kind == "official" and args.previous_index else None
    previous = _previous_kernels(previous_index, args.release_tag) if previous_index else {}
    retained = []
    entries = []
    for channel in channels:
        channel_id = channel["id"]
        core = core_index.get(channel_id)
        runtime = channel.get("runtime", "mihomo")
        asset_name = f"kernel-{channel_id}.so.xz"
        download_url = f"https://github.com/{args.release_repository}/releases/download/{args.release_tag}/{asset_name}"
        if core is None:
            if previous_index is None:
                error(f"Expected one verified core for {channel_id}, found none")
            entry = previous.get(channel_id)
            if (
                not entry
                or entry.get("runtime") != runtime
                or entry.get("shellAbi") != config["shellAbi"]
                or entry.get("downloadUrl") != download_url
            ):
                print(f"::warning::No compatible previous release for {channel_id}; omitting channel")
                continue
            try:
                _verify_kernel_assets(previous_index.parent, [entry], 4, "official")
            except (RuntimeError, TypeError, OSError, EOFError, lzma.LZMAError) as exc:
                print(f"::warning::Cannot reuse {channel_id}: {exc}")
                continue
            shutil.copyfile(previous_index.parent / asset_name, output / asset_name)
            entries.append(entry)
            retained.append(channel_id)
            continue
        source_dir = core.parent
        properties = read_properties(source_dir / "core-version.properties")
        source = read_json(source_dir / "source.json")
        core_commit = properties.get("core.commit", "")
        source_commit = source.get("commit", "")
        template_commit = source.get("templateCommit", "")
        version = release_version(
            channel_id,
            source_commit,
            args.version_override or properties.get("core.displayVersion", "")
            if kind == "custom"
            else "",
        )
        if not re.fullmatch(r"[0-9a-f]{7,40}", core_commit) or not version:
            error(f"Invalid core version metadata: {source_dir}")
        if not re.fullmatch(r"[0-9a-f]{40}", source_commit) or not source_commit.startswith(core_commit):
            error(f"Invalid source commit: {source_dir}")
        if not re.fullmatch(r"[0-9a-f]{40}", template_commit):
            error(f"Invalid template commit: {source_dir}")
        asset = output / asset_name
        sha256, size_bytes = compress_core(core, asset, preset)
        entries.append(
            {
                "id": channel_id,
                "name": channel["name"],
                "runtime": runtime,
                "version": version,
                "commit": source_commit,
                "abi": args.abi,
                "shellAbi": config["shellAbi"],
                "asset": asset_name,
                "downloadUrl": plugin_url if kind == "custom" else download_url,
                "sha256": sha256,
                "sizeBytes": size_bytes,
                "compression": "xz",
                "capabilities": channel.get("capabilities", []),
                "sourceRepository": source["repository"],
                "sourceRef": source["ref"],
                "sourceCommit": source_commit,
                "templateCommit": template_commit,
            }
        )
    default_kernel = config.get("defaultKernel", "alpha")
    if kind == "custom" or not any(entry["id"] == default_kernel for entry in entries):
        default_kernel = entries[0]["id"]
    manifest = {
        "schemaVersion": 4,
        "generatedAt": args.generated_at,
        "release": {
            "kind": kind,
            "tag": args.release_tag,
            "url": f"https://github.com/{args.release_repository}/releases/tag/{args.release_tag}",
            "manifestUrl": plugin_url
            if kind == "custom"
            else f"https://github.com/{args.release_repository}/releases/download/{args.release_tag}/kernel-index.json",
            **(
                {"plugin": {"asset": "kernel-plugin.zip", "downloadUrl": plugin_url}}
                if kind == "custom"
                else {}
            ),
        },
        "builder": {
            "repository": args.builder_repository,
            "workflow": args.builder_workflow,
            "runId": args.builder_run_id,
            "commit": args.builder_sha,
            "format": "kernel-plugin-v1" if kind == "custom" else "kernel-release-v1",
        },
        "defaultKernel": default_kernel,
        "abi": args.abi,
        "shellAbi": config["shellAbi"],
        "template": {"repository": args.template_repository, "ref": args.template_ref},
        "toolchain": {
            "go": args.go_version,
            "rust": getattr(args, "rust_version", "stable"),
            "ndk": args.ndk_version,
            "compression": "xz",
            "compressionLevel": compression_level,
        },
        "kernels": entries,
    }
    write_json(output / "kernel-index.json", manifest)
    release_record = {
        "schemaVersion": 1,
        "kind": kind,
        "tag": args.release_tag,
        "generatedAt": args.generated_at,
        "kernelCount": len(entries),
        "assets": [entry["asset"] for entry in entries],
        "manifest": "kernel-index.json",
    }
    write_json(output / "kernel-release.json", release_record)
    stats = merge_download_stats(
        load_previous_download_stats(getattr(args, "previous_stats", "")),
        entries,
        load_previous_asset_downloads(getattr(args, "previous_release_json", "")),
        release_tag=args.release_tag,
        generated_at=args.generated_at,
        kind=kind,
    )
    write_json(output / DOWNLOAD_STATS_ASSET, stats)
    notes = render_release_notes(manifest, stats)
    if retained:
        notes += f"\nKept previous builds: {', '.join(retained)}.\n"
    (output / "RELEASE_NOTES.md").write_text(notes, encoding="utf-8")
    if kind == "custom":
        with zipfile.ZipFile(output / "kernel-plugin.zip", "w", compression=zipfile.ZIP_STORED) as archive:
            archive.write(output / "kernel-index.json", "kernel-index.json")
            for entry in entries:
                archive.write(output / entry["asset"], entry["asset"])
    verify_release_directory(output)
    if args.github_output:
        write_outputs(Path(args.github_output), {"release_tag": args.release_tag})
    print(f"Packaged {len(entries)} kernel assets in {output}")
