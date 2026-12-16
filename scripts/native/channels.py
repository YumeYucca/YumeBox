"""Helpers for reading kernel/channels.json and resolving patch layers."""

from __future__ import annotations

import json
import os
from pathlib import Path
from typing import Any


from .command import command_failure, execute_command


def load_channels(root: Path) -> dict[str, dict[str, Any]]:
    """Return channel definitions keyed by lowercase channel id."""
    channels_file = root / "kernel/channels.json"
    if not channels_file.is_file():
        return {}
    data = json.loads(channels_file.read_text(encoding="utf-8"))
    result: dict[str, dict[str, Any]] = {}
    for entry in data.get("channels", []):
        channel_id = entry.get("id")
        if isinstance(channel_id, str) and channel_id:
            result[channel_id.lower()] = entry
    return result


def find_channel(root: Path, channel_id: str | None) -> dict[str, Any] | None:
    if not channel_id:
        return None
    return load_channels(root).get(channel_id.lower())


def resolve_patch_dirs(
    root: Path,
    runtime: str,
    channel: dict[str, Any] | None = None,
) -> list[Path]:
    """Resolve ordered patch directories from env override, channel config, or runtime default."""
    env_dirs = os.environ.get("KERNEL_PATCH_DIRS", "").strip()
    if env_dirs:
        return [root / entry.strip() for entry in env_dirs.split(",") if entry.strip()]
    if channel and "patches" in channel:
        raw = channel.get("patches")
        if isinstance(raw, list):
            return [root / entry.strip() for entry in raw if isinstance(entry, str) and entry.strip()]
        if isinstance(raw, str):
            return [root / entry.strip() for entry in raw.split(",") if entry.strip()]
        return []
    if runtime == "mihomo":
        return [root / "kernel/patches/mihomo/common"]
    return [root / "kernel/patches" / runtime]


def apply_kernel_patches(
    repo_dir: Path,
    patch_dirs: list[Path],
    *,
    label: str,
    runtime: str,
) -> None:
    if not (repo_dir / ".git").exists():
        return
    patches = [
        patch
        for patch_dir in patch_dirs
        if patch_dir.is_dir()
        for patch in sorted(patch_dir.glob("*.patch"))
    ]
    if not patches:
        return
    print(f"[{label}] Applying {len(patches)} {runtime} kernel patch(es)")
    for patch in patches:
        already_applied = execute_command(
            ["git", "apply", "--reverse", "--check", "--ignore-space-change", str(patch)],
            working_dir=repo_dir,
            print_stdout=False,
            print_stderr=False,
            stderr_is_error=False,
        ).success
        if already_applied:
            print(f"[{label}]   already applied: {patch.name}")
            continue
        result = execute_command(
            ["git", "apply", "--ignore-space-change", str(patch)],
            working_dir=repo_dir,
            stdout_prefix="[patch]",
            stderr_prefix="[patch]",
            stderr_is_error=False,
        )
        if not result.success:
            raise RuntimeError(
                f"Failed to apply kernel patch {patch.name}: {command_failure(result)}"
            )
        print(f"[{label}]   applied: {patch.name}")
