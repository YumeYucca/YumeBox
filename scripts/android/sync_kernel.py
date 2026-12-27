#!/usr/bin/env python3
"""Synchronize the selected kernel channel checkout from kernel/channels.json."""

from __future__ import annotations

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import time

from native.channels import load_channels


def run(command: list[str], cwd: Path | None = None) -> None:
    subprocess.run(command, cwd=cwd, check=True)


def remove_readonly(func, path: str, _exc_info) -> None:
    """Clear Windows' read-only bit and retry the failed removal."""
    os.chmod(path, stat.S_IWRITE)
    func(path)


def update_kernel_properties(
    path: Path,
    repo_url: str,
    branch: str,
    source_dir: str,
    build_tags: str,
    suffix: str | None = None,
) -> None:
    lines = path.read_text(encoding="utf-8").splitlines() if path.exists() else []
    current = {}
    for line in lines:
        key, separator, value = line.partition("=")
        if separator:
            current[key] = value
    resolved_suffix = current.get("external.mihomo.suffix", "") if suffix is None else suffix
    values = {
        "external.mihomo.repo": repo_url,
        "external.mihomo.branch": branch,
        "external.mihomo.dir": source_dir,
        "external.mihomo.suffix": resolved_suffix,
    }
    if build_tags:
        values["golang.buildTags"] = build_tags
    seen: set[str] = set()
    updated: list[str] = []
    for line in lines:
        key = line.split("=", 1)[0] if "=" in line else ""
        if key in values:
            updated.append(f"{key}={values[key]}")
            seen.add(key)
        else:
            updated.append(line)
    updated.extend(f"{key}={values[key]}" for key in values if key not in seen)
    temporary = path.with_name(f"{path.name}.tmp.{os.getpid()}")
    temporary.write_text("\n".join(updated) + "\n", encoding="utf-8")
    temporary.replace(path)
    print(f"Updated kernel.properties -> repo={repo_url} branch={branch} dir={source_dir}")


def sync_repo(project_root: Path, repo_url: str, branch: str, relative_dir: str, revision: str | None = None) -> Path:
    target_dir = project_root / relative_dir
    staging_dir = target_dir.with_name(f"{target_dir.name}.sync.{os.getpid()}")
    if staging_dir.exists():
        shutil.rmtree(staging_dir, onerror=remove_readonly)
    print(f"Cloning {repo_url} (branch {branch}) -> {staging_dir}")
    target_dir.parent.mkdir(parents=True, exist_ok=True)
    try:
        if revision is None:
            run(["git", "clone", "--depth=1", "--branch", branch, "--single-branch", repo_url, str(staging_dir)])
        else:
            run(["git", "init", "--quiet", str(staging_dir)])
            run(["git", "remote", "add", "origin", repo_url], staging_dir)
            run(["git", "fetch", "--depth=1", "origin", revision], staging_dir)
            run(["git", "checkout", "--detach", "--quiet", revision], staging_dir)
    except BaseException:
        shutil.rmtree(staging_dir, onerror=remove_readonly)
        raise
    if target_dir.exists():
        print(f"Replacing existing directory {target_dir}")
        shutil.rmtree(target_dir, onerror=remove_readonly)
    # Windows can deny a directory rename while a freshly cloned file is open.
    retries = 5
    for attempt in range(retries + 1):
        try:
            staging_dir.replace(target_dir)
            break
        except PermissionError as exc:
            if getattr(exc, "winerror", None) != 5 or attempt == retries or target_dir.exists():
                raise
            time.sleep(0.1 * 2**attempt)
    return target_dir


def run_tidy(path: Path) -> None:
    if not (path / "go.mod").is_file():
        print(f"Skipping tidy for {path} (no go.mod found)")
        return
    if shutil.which("go") is None:
        print(f"Warning: 'go' not found on PATH; skipping go mod tidy in {path}")
        return
    print(f"Running go mod tidy in {path}", flush=True)
    for delay in (0, 2, 4):
        if delay:
            print(f"HTTP/2 stream failed, retrying go mod tidy in {delay}s", file=sys.stderr)
            time.sleep(delay)
        result = subprocess.run(["go", "mod", "tidy"], cwd=path, stderr=subprocess.PIPE)
        sys.stderr.buffer.write(result.stderr)
        if result.returncode == 0 or not re.search(rb"stream error: stream ID \d+; INTERNAL_ERROR", result.stderr):
            break
    result.check_returncode()


def main() -> int:
    project_root = Path(__file__).resolve().parents[2] / "android"
    channels = load_channels(project_root)
    parser = argparse.ArgumentParser(description="Synchronize the selected kernel source")
    parser.add_argument("channel", help=f"Channel id from kernel/channels.json ({', '.join(channels)})")
    parser.add_argument("--bundled", action="store_true", help="use the shared packaged Mihomo Alpha baseline")
    args = parser.parse_args()
    channel = channels.get(args.channel.lower())
    if channel is None:
        parser.error(f"Unknown channel '{args.channel}'. Available: {', '.join(channels)}")
    if args.bundled and args.channel.lower() != "alpha":
        parser.error("--bundled requires the alpha channel")
    lock = json.loads((project_root.parent / "override/mihomo.json").read_text(encoding="utf-8")) if args.bundled else None
    runtime = channel.get("runtime", "mihomo")
    source_dir = channel.get("sourceDir") or f"kernel/sources/{runtime}"
    repo_url = channel["repository"]
    branch = channel["ref"]
    synced_dir = sync_repo(project_root, repo_url, branch, source_dir, lock["revision"] if lock else None)
    if runtime == "mihomo":
        update_kernel_properties(
            project_root / "kernel.properties",
            repo_url,
            branch,
            source_dir,
            channel.get("buildTags", ""),
            suffix=channel.get("suffix") or None,
        )
        run_tidy(synced_dir)
        adapter = project_root / "kernel/adapters/mihomo"
        module = "go.yaml.in/yaml/v3"
        if lock:
            run(["go", "mod", "edit", f"-require={module}@{lock['yamlVersion']}"], adapter)
        run_tidy(adapter)
        if lock:
            selected = subprocess.check_output(["go", "list", "-mod=readonly", "-m", module], cwd=adapter,
                                               text=True).strip()
            if selected != f"{module} {lock['yamlVersion']}":
                raise RuntimeError(f"Unexpected bundled Mihomo YAML module: {selected}")
            run(["go", "run", "./internal/genschema", "-check", str(synced_dir / "config/config.go")],
                project_root.parent / "override/yaml")
    print(f"Done: selected {channel['id']} ({runtime}) -> {source_dir}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
