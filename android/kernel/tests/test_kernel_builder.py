from __future__ import annotations

import argparse
import hashlib
import json
import lzma
import os
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

REPO_ROOT = Path(__file__).resolve().parents[2]
if str(REPO_ROOT) not in sys.path:
    sys.path.insert(0, str(REPO_ROOT))

from kernel.builder.kernel_builder import compress_core, fetch_source, release_version
from kernel.builder.lib.config import validate_config
from kernel.builder.lib.release import (
    format_release_timestamp,
    load_previous_asset_downloads,
    load_previous_download_stats,
    merge_download_stats,
    package_release,
    render_release_notes,
)
from kernel.builder.lib.source import valid_arm64_core, verify_core, verify_native_source


SAMPLE_ENV = "\n".join(
    [
        "TEMPLATE_REPOSITORY=YumeYucca/YumeBox",
        "TEMPLATE_REF=Moe",
        "ANDROID_NDK_VERSION=30.0.16248370",
        "ANDROID_MIN_SDK=33",
        "ANDROID_ABI=arm64-v8a",
        "JAVA_VERSION=25",
        "GO_VERSION=1.27",
        "GO_DOWNLOAD_BASE_URL=https://github.com/MetaCubeX/go/releases/download/build",
        "RELEASE_TAG=kernel",
        "RELEASE_NAME=kernel",
        "RELEASE_PRERELEASE=true",
        "RELEASE_MAKE_LATEST=false",
        "COMPRESSION=xz",
        "COMPRESSION_LEVEL=9",
    ]
) + "\n"


class KernelBuilderTests(unittest.TestCase):
    def test_official_version_uses_channel_and_source_commit(self) -> None:
        commit = "988295c7" + "0" * 32
        self.assertEqual(release_version("ebpf", commit), "ebpf-988295c7")

    def test_custom_version_override_is_preserved(self) -> None:
        commit = "01234567" + "0" * 32
        self.assertEqual(release_version("custom", commit, "v1.2.3"), "v1.2.3")

    def test_official_release_name_and_tag_are_fixed(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            env_path = root / ".env"
            env_path.write_text(SAMPLE_ENV, encoding="utf-8")
            output = root / "outputs"
            with patch.dict(os.environ, {"GITHUB_RUN_ID": "987654321"}, clear=False):
                validate_config(
                    argparse.Namespace(
                        env=str(env_path),
                        config=str(REPO_ROOT / "kernel/channels.json"),
                        github_output=str(output),
                    )
                )
            values = dict(
                line.rstrip("\n").split("=", 1)
                for line in output.read_text(encoding="utf-8").splitlines()
            )
            self.assertEqual(values["release_tag"], "kernel")
            self.assertEqual(values["release_name"], "Kernels Nightly")
            self.assertEqual(values["release_prerelease"], "false")
            matrix = {item["id"]: item for item in json.loads(values["matrix"])}
            self.assertEqual(
                set(matrix),
                {"alpha", "meta", "smart", "ebpf", "concord", "clash-rs", "meow-rs"},
            )
            self.assertEqual(matrix["smart"]["patches"], "kernel/patches/mihomo/common,kernel/patches/mihomo/smart")
            self.assertEqual(matrix["ebpf"]["capabilities"], ["ebpf"])
            self.assertEqual(matrix["concord"]["runtime"], "concord")
            self.assertEqual(matrix["clash-rs"]["runtime"], "clash-rs")
            self.assertEqual(matrix["meow-rs"]["runtime"], "meow-rs")

    def test_compression_is_streamed_and_reversible(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            source = root / "core.so"
            target = root / "core.so.xz"
            content = b"kernel-data-" * 100_000
            source.write_bytes(content)

            digest, size = compress_core(source, target, 6)

            self.assertEqual(digest, hashlib.sha256(target.read_bytes()).hexdigest())
            self.assertEqual(size, target.stat().st_size)
            with lzma.open(target, "rb") as compressed:
                self.assertEqual(compressed.read(), content)

    def test_fetch_source_uses_locked_commit_after_branch_moves(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            upstream = root / "upstream"
            upstream.mkdir()
            self.run_git(upstream, "init", "--quiet")
            self.run_git(upstream, "config", "user.email", "test@example.com")
            self.run_git(upstream, "config", "user.name", "Kernel Builder Test")
            source_file = upstream / "source.txt"
            source_file.write_text("first\n", encoding="utf-8")
            self.run_git(upstream, "add", "source.txt")
            self.run_git(upstream, "commit", "--quiet", "-m", "first")
            locked_commit = self.run_git(upstream, "rev-parse", "HEAD")

            source_file.write_text("second\n", encoding="utf-8")
            self.run_git(upstream, "commit", "--quiet", "-am", "second")

            lock_file = root / "upstream.json"
            lock_file.write_text(json.dumps({"commit": locked_commit}) + "\n", encoding="utf-8")
            template = root / "template"
            fetch_source(
                argparse.Namespace(
                    root=str(template),
                    repository=str(upstream),
                    ref="main",
                    token="",
                    expected=str(lock_file),
                )
            )

            fetched = self.run_git(template / "kernel/sources/mihomo", "rev-parse", "HEAD")
            self.assertEqual(fetched, locked_commit)

    def test_native_contract_tracks_runtime(self) -> None:
        for runtime in ("mihomo", "concord", "clash-rs", "meow-rs"):
            verify_native_source(argparse.Namespace(root=str(REPO_ROOT), runtime=runtime))

        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary) / "android"
            root.mkdir()
            files = [
                "../scripts/android/native-build.py",
                "../scripts/android/native/cli.py",
                "kernel/abi/kernel_abi.h",
                "kernel/shell/CMakeLists.txt",
                "kernel/shell/shell.c",
                "kernel/channels.json",
                "kernel.properties",
                "kernel/adapters/mihomo/native/entry.go",
                "kernel/adapters/mihomo/go.mod",
            ]
            for relative in files:
                path = root / relative
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text("", encoding="utf-8")
            verify_native_source(argparse.Namespace(root=str(root), runtime="mihomo"))
            with self.assertRaises(RuntimeError):
                verify_native_source(argparse.Namespace(root=str(root), runtime="concord"))
            adapter = root / "kernel/adapters/concord/Cargo.toml"
            adapter.parent.mkdir(parents=True)
            adapter.write_text("", encoding="utf-8")
            (adapter.parent / "src").mkdir()
            (adapter.parent / "src/lib.rs").write_text("", encoding="utf-8")
            verify_native_source(argparse.Namespace(root=str(root), runtime="concord"))

    def test_valid_arm64_core_checks_requested_symbol(self) -> None:
        def elf_with_symbols(*symbols: tuple[str, int]) -> bytes:
            strings = bytearray(b"\0")
            entries = bytearray(24)
            for symbol, shndx in symbols:
                name_offset = len(strings)
                strings.extend(symbol.encode() + b"\0")
                entry = bytearray(24)
                struct.pack_into("<I", entry, 0, name_offset)
                struct.pack_into("<H", entry, 6, shndx)
                entries.extend(entry)
            strtab_offset = 64
            symtab_offset = strtab_offset + len(strings)
            section_offset = symtab_offset + len(entries)
            header = bytearray(64)
            header[:6] = b"\x7fELF\x02\x01"
            struct.pack_into("<HH", header, 16, 3, 183)
            struct.pack_into("<Q", header, 40, section_offset)
            struct.pack_into("<HHH", header, 58, 64, 3, 0)
            section_table = bytearray()
            for section_type, offset, size, link, entry_size in [
                (0, 0, 0, 0, 0),
                (3, strtab_offset, len(strings), 0, 0),
                (2, symtab_offset, len(entries), 1, 24),
            ]:
                section = bytearray(64)
                struct.pack_into("<II", section, 0, 0, section_type)
                struct.pack_into("<QQ", section, 24, offset, size)
                struct.pack_into("<I", section, 40, link)
                struct.pack_into("<Q", section, 56, entry_size)
                section_table.extend(section)
            return bytes(header) + bytes(strings) + bytes(entries) + bytes(section_table)

        with tempfile.TemporaryDirectory() as temporary:
            v2 = Path(temporary) / "v2.so"
            v2.write_bytes(elf_with_symbols(("MihomoMain", 1)))
            self.assertTrue(valid_arm64_core(v2))
            self.assertFalse(valid_arm64_core(v2, "kernel_run"))

            v3_partial = Path(temporary) / "v3-partial.so"
            v3_partial.write_bytes(elf_with_symbols(("kernel_run", 1)))
            self.assertFalse(valid_arm64_core(v3_partial, ("kernel_run", "kernel_descriptor")))

            v3_undef = Path(temporary) / "v3-undef.so"
            v3_undef.write_bytes(elf_with_symbols(("kernel_run", 0), ("kernel_descriptor", 1)))
            self.assertFalse(valid_arm64_core(v3_undef, ("kernel_run", "kernel_descriptor")))

            v3 = Path(temporary) / "v3.so"
            v3.write_bytes(elf_with_symbols(("kernel_run", 1), ("kernel_descriptor", 1)))
            self.assertTrue(valid_arm64_core(v3, ("kernel_run", "kernel_descriptor")))
            self.assertFalse(valid_arm64_core(v3))

            v3.rename(Path(temporary) / "libmihomocore.so")
            source = {"commit": "a" * 40, "templateCommit": "b" * 40}
            (Path(temporary) / "source.json").write_text(json.dumps(source), encoding="utf-8")
            (Path(temporary) / "core-version.properties").write_text("core.commit=cccccccc", encoding="utf-8")
            with self.assertRaisesRegex(RuntimeError, "does not match the source commit"):
                verify_core(argparse.Namespace(root=temporary, abi="arm64-v8a"))

    def test_config_accepts_runtime_without_mihomo_build_tags(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / ".env").write_text(SAMPLE_ENV, encoding="utf-8")
            config = json.loads((REPO_ROOT / "kernel/channels.json").read_text(encoding="utf-8"))
            self.assertEqual(config["shellAbi"], 3)
            by_id = {channel["id"]: channel for channel in config["channels"]}
            for channel_id in ("alpha", "meta", "smart", "ebpf"):
                self.assertEqual(by_id[channel_id]["runtime"], "mihomo")
            self.assertEqual(by_id["concord"]["runtime"], "concord")
            self.assertEqual(by_id["clash-rs"]["runtime"], "clash-rs")
            self.assertEqual(by_id["meow-rs"]["runtime"], "meow-rs")
            alpha = by_id["alpha"]
            alpha["runtime"] = "clash-rs"
            alpha.pop("sourceDir", None)
            alpha["buildTags"] = ""
            alpha["capabilities"] = []
            alpha["patches"] = []
            kernel_dir = root / "kernel"
            kernel_dir.mkdir()
            (kernel_dir / "channels.json").write_text(json.dumps(config), encoding="utf-8")
            for directory in ("mihomo/common", "mihomo/smart", "concord", "clash-rs", "meow-rs"):
                (kernel_dir / "patches" / directory).mkdir(parents=True)
            output = root / "github-output"
            with patch.dict(
                os.environ,
                {"INPUT_RELEASE_MODE": "official", "INPUT_KERNEL_REPOSITORY": ""},
                clear=False,
            ):
                validate_config(
                    argparse.Namespace(
                        env=str(root / ".env"),
                        config=str(kernel_dir / "channels.json"),
                        github_output=str(output),
                    )
                )
            values = dict(
                line.rstrip("\n").split("=", 1)
                for line in output.read_text(encoding="utf-8").splitlines()
            )
            matrix = {item["id"]: item for item in json.loads(values["matrix"])}
            self.assertEqual(matrix["alpha"]["runtime"], "clash-rs")
            self.assertEqual(matrix["alpha"]["patches"], "")
            self.assertEqual(matrix["meta"]["patches"], "kernel/patches/mihomo/common")
            self.assertEqual(matrix["alpha"]["sourceDir"], "kernel/sources/clash-rs")
            self.assertEqual(matrix["concord"]["runtime"], "concord")
            self.assertEqual(matrix["clash-rs"]["runtime"], "clash-rs")
            self.assertEqual(matrix["meow-rs"]["runtime"], "meow-rs")
            self.assertEqual(values["rust_version"], "stable")

            alpha["runtime"] = "unknown-runtime"
            (kernel_dir / "channels.json").write_text(json.dumps(config), encoding="utf-8")
            with self.assertRaises(RuntimeError):
                validate_config(
                    argparse.Namespace(
                        env=str(root / ".env"),
                        config=str(kernel_dir / "channels.json"),
                        github_output=str(root / "github-output-2"),
                    )
                )

    def test_custom_release_selects_runtime_channel_and_override(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            (root / ".env").write_text(SAMPLE_ENV, encoding="utf-8")
            kernel_dir = root / "kernel"
            kernel_dir.mkdir()
            for directory in ("mihomo/common", "mihomo/smart", "concord", "clash-rs", "meow-rs"):
                (kernel_dir / "patches" / directory).mkdir(parents=True)
            (kernel_dir / "channels.json").write_text(
                (REPO_ROOT / "kernel/channels.json").read_text(encoding="utf-8"),
                encoding="utf-8",
            )
            environment = {
                "INPUT_RELEASE_MODE": "custom",
                "INPUT_KERNEL_REPOSITORY": "https://github.com/meow-rs/meow-rs.git",
                "INPUT_KERNEL_RUNTIME": "auto",
                "INPUT_RELEASE_TAG": "custom-tag",
            }
            output = root / "outputs-auto"
            with patch.dict(os.environ, environment, clear=False):
                validate_config(
                    argparse.Namespace(
                        env=str(root / ".env"),
                        config=str(kernel_dir / "channels.json"),
                        github_output=str(output),
                    )
                )
            values = dict(
                line.rstrip("\n").split("=", 1)
                for line in output.read_text(encoding="utf-8").splitlines()
            )
            matrix = json.loads(values["matrix"])
            self.assertEqual(len(matrix), 1)
            self.assertEqual(matrix[0]["runtime"], "meow-rs")
            self.assertEqual(matrix[0]["patches"], "kernel/patches/meow-rs")
            self.assertEqual(matrix[0]["sourceDir"], "kernel/sources/meow-rs")

            environment["INPUT_KERNEL_REPOSITORY"] = "https://github.com/example/fork.git"
            environment["INPUT_KERNEL_RUNTIME"] = "concord"
            output = root / "outputs-runtime"
            with patch.dict(os.environ, environment, clear=False):
                validate_config(
                    argparse.Namespace(
                        env=str(root / ".env"),
                        config=str(kernel_dir / "channels.json"),
                        github_output=str(output),
                    )
                )
            values = dict(
                line.rstrip("\n").split("=", 1)
                for line in output.read_text(encoding="utf-8").splitlines()
            )
            matrix = json.loads(values["matrix"])
            self.assertEqual(matrix[0]["runtime"], "concord")
            self.assertEqual(matrix[0]["patches"], "kernel/patches/concord")
            self.assertEqual(matrix[0]["sourceDir"], "kernel/sources/concord")

    def test_partial_release_keeps_only_verified_compatible_builds(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            channels = json.loads((REPO_ROOT / "kernel/channels.json").read_text(encoding="utf-8"))["channels"]
            previous = root / "previous"
            args = argparse.Namespace(
                root=root / "verified", output=previous, abi="arm64-v8a", compression_level="0",
                release_repository="YumeYucca/Kernel-Builder", release_tag="kernel", release_mode="official",
                channels_json=json.dumps(channels), previous_index="", generated_at="2026-12-26T00:00:00Z",
                builder_repository="YumeYucca/Kernel-Builder", builder_workflow="build-kernels.yml",
                builder_run_id="1", builder_sha="a" * 40, template_repository="YumeYucca/YumeBox",
                template_ref="Moe", go_version="1.27", ndk_version="29", github_output=None,
            )

            def stage(channel: dict, commit: str) -> None:
                directory = args.root / channel["id"] / args.abi
                directory.mkdir(parents=True, exist_ok=True)
                (directory / "libmihomocore.so").write_bytes(commit.encode())
                (directory / "core-version.properties").write_text(f"core.commit={commit[:8]}", encoding="utf-8")
                source = dict(repository=channel["repository"], ref=channel["ref"], commit=commit, templateCommit="a" * 40)
                (directory / "source.json").write_text(json.dumps(source), encoding="utf-8")

            for channel in channels:
                stage(channel, "b" * 40)
            package_release(args)
            args.root = root / "next"
            args.output = root / "release"
            args.previous_index = str(previous / "kernel-index.json")
            with self.assertRaisesRegex(RuntimeError, "No verified kernels"):
                package_release(args)
            self.assertFalse((args.output / "kernel-index.json").exists())

            for channel in channels[:-1]:
                stage(channel, "c" * 40)
            package_release(args)
            manifest = json.loads((args.output / "kernel-index.json").read_text(encoding="utf-8"))
            commits = {entry["id"]: entry["commit"] for entry in manifest["kernels"]}
            expected = {channel["id"]: "c" * 40 for channel in channels[:-1]}
            expected[channels[-1]["id"]] = "b" * 40
            self.assertEqual(commits, expected)
            asset = f"kernel-{channels[-1]['id']}.so.xz"
            self.assertEqual((args.output / asset).read_bytes(), (previous / asset).read_bytes())

            (previous / "kernel-alpha.so.xz").write_bytes(b"corrupt")
            args.root = root / "only-meta"
            stage(channels[1], "d" * 40)
            args.output = root / "partial"
            package_release(args)
            manifest = json.loads((args.output / "kernel-index.json").read_text(encoding="utf-8"))
            self.assertEqual(manifest["defaultKernel"], "meta")
            self.assertNotIn("alpha", [entry["id"] for entry in manifest["kernels"]])
            self.assertFalse((args.output / "kernel-alpha.so.xz").exists())

            args.output = root / "first-release"
            args.previous_index = str(root / "missing.json")
            package_release(args)
            manifest = json.loads((args.output / "kernel-index.json").read_text(encoding="utf-8"))
            self.assertEqual([entry["id"] for entry in manifest["kernels"]], ["meta"])
            self.assertEqual(manifest["defaultKernel"], "meta")

    def test_release_notes_and_download_stats_are_cumulative(self) -> None:
        self.assertEqual(
            format_release_timestamp("2026-12-16T01:11:39Z"),
            "Wed Dec 16 09:11:39 CST 2026",
        )
        manifest = {
            "schemaVersion": 4,
            "generatedAt": "2026-12-16T01:11:39Z",
            "release": {
                "kind": "official",
                "tag": "kernel",
                "manifestUrl": "https://github.com/YumeYucca/Kernel-Builder/releases/download/kernel/kernel-index.json",
            },
            "kernels": [
                {
                    "id": "alpha",
                    "name": "Mihomo-Alpha",
                    "runtime": "mihomo",
                    "version": "alpha-988295c7",
                    "commit": "988295c7" + "0" * 32,
                    "sourceRef": "Alpha",
                    "asset": "kernel-alpha.so.xz",
                    "sizeBytes": 14_000_000,
                },
                {
                    "id": "concord",
                    "name": "Concord",
                    "runtime": "concord",
                    "version": "concord-01234567",
                    "commit": "01234567" + "0" * 32,
                    "sourceRef": "main",
                    "asset": "kernel-concord.so.xz",
                    "sizeBytes": 12_000_000,
                },
            ],
        }
        previous = {
            "schemaVersion": 1,
            "releaseTag": "kernel",
            "kernels": {
                "alpha": {"asset": "kernel-alpha.so.xz", "downloads": 5},
                "concord": {"asset": "kernel-concord.so.xz", "downloads": 2},
            },
        }
        with tempfile.TemporaryDirectory() as temporary:
            release_json = Path(temporary) / "release.json"
            release_json.write_text(
                json.dumps({"assets": [{"name": "kernel-alpha.so.xz", "download_count": 3}]}),
                encoding="utf-8",
            )
            stats_file = Path(temporary) / "stats.json"
            stats_file.write_text(json.dumps(previous), encoding="utf-8")
            self.assertEqual(load_previous_asset_downloads(str(release_json)), {"kernel-alpha.so.xz": 3})
            loaded = load_previous_download_stats(str(stats_file))
            self.assertEqual(loaded["kernels"]["concord"]["downloads"], 2)
        stats = merge_download_stats(
            loaded,
            manifest["kernels"],
            {"kernel-alpha.so.xz": 3, "kernel-concord.so.xz": 4},
            release_tag="kernel",
            generated_at="2026-12-16T01:11:39Z",
            kind="official",
        )
        self.assertEqual(stats["totalDownloads"], 14)
        self.assertEqual(stats["kernels"]["alpha"]["downloads"], 8)
        self.assertEqual(stats["kernels"]["concord"]["downloads"], 6)
        notes = render_release_notes(manifest, stats)
        self.assertIn("Release created at Wed Dec 16 09:11:39 CST 2026", notes)
        self.assertIn("Synchronize Alpha, main branch code updates, keeping only the latest version", notes)
        self.assertIn("⚠️ Nightly builds may be unstable. Use with caution.", notes)
        self.assertIn(
            "| Mihomo-Alpha (`alpha`) | `mihomo` | `Alpha` | `alpha-988295c7` | `988295c7` | 13.35 MB | 8 |",
            notes,
        )
        self.assertIn("**Total downloads:** 14", notes)

    @staticmethod
    def run_git(directory: Path, *args: str) -> str:
        result = subprocess.run(
            ["git", "-C", str(directory), *args],
            check=True,
            text=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
        )
        return result.stdout.strip()


if __name__ == "__main__":
    unittest.main()
