#!/usr/bin/env python3
"""Synchronize the selected mihomo branch and update kernel.properties."""

from __future__ import annotations

import argparse
import os
from pathlib import Path
import shutil
import stat
import subprocess


REPO_URL = "https://github.com/MetaCubeX/mihomo.git"


def run(command: list[str], cwd: Path | None = None) -> None:
    subprocess.run(command, cwd=cwd, check=True)


def remove_readonly(func, path: str, _exc_info) -> None:
    """Clear Windows' read-only bit and retry the failed removal."""
    os.chmod(path, stat.S_IWRITE)
    func(path)


def update_kernel_properties(path: Path, branch: str, suffix: str | None = None) -> None:
    lines = path.read_text(encoding="utf-8").splitlines() if path.exists() else []
    current = {}
    for line in lines:
        key, separator, value = line.partition("=")
        if separator:
            current[key] = value
    # A channel sync must not erase the user's configured suffix (e.g. -smart).
    resolved_suffix = current.get("external.mihomo.suffix", "") if suffix is None else suffix
    values = {
        "external.mihomo.repo": REPO_URL,
        "external.mihomo.branch": branch,
        "external.mihomo.suffix": resolved_suffix,
    }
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
    print(f"Updated kernel.properties -> repo={REPO_URL} branch={branch} suffix={resolved_suffix}")


def sync_repo(project_root: Path, branch: str) -> None:
    mihomo_dir = project_root / "lib/mihomo/mihomo"
    staging_dir = mihomo_dir.with_name(f"{mihomo_dir.name}.sync.{os.getpid()}")
    if staging_dir.exists():
        shutil.rmtree(staging_dir, onerror=remove_readonly)
    print(f"Cloning {REPO_URL} (branch {branch}) -> {staging_dir}")
    mihomo_dir.parent.mkdir(parents=True, exist_ok=True)
    try:
        run(["git", "clone", "--branch", branch, "--single-branch", REPO_URL, str(staging_dir)])
    except BaseException:
        # A failed clone must leave the existing checkout untouched.
        shutil.rmtree(staging_dir, onerror=remove_readonly)
        raise
    if mihomo_dir.exists():
        print(f"Replacing existing directory {mihomo_dir}")
        shutil.rmtree(mihomo_dir, onerror=remove_readonly)
    staging_dir.replace(mihomo_dir)


def run_tidy(path: Path) -> None:
    if not (path / "go.mod").is_file():
        print(f"Skipping tidy for {path} (no go.mod found)")
        return
    print(f"Running go mod tidy in {path}")
    run(["go", "mod", "tidy"], cwd=path)


def main() -> int:
    parser = argparse.ArgumentParser(description="Synchronize the mihomo kernel source")
    parser.add_argument("channel", choices=("alpha", "Alpha", "meta", "Meta"))
    args = parser.parse_args()
    project_root = Path(__file__).resolve().parents[1]
    branch = "Alpha" if args.channel.lower() == "alpha" else "Meta"
    sync_repo(project_root, branch)
    update_kernel_properties(project_root / "kernel.properties", branch)
    run_tidy(project_root / "lib/mihomo/mihomo")
    run_tidy(project_root / "lib/native/go")
    print(f"Done: selected {args.channel}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
