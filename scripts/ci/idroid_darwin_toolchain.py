"""Install the pinned Darwin Rust and Go toolchains into an iDroid guest root."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[2]
RUST_NIGHTLY = '2026-12-27'
RUST_ARCHIVES = (
    (
        f'https://static.rust-lang.org/dist/{RUST_NIGHTLY}/rust-nightly-aarch64-apple-darwin.tar.xz',
        '34ca385b48c58716d890e5689eb15ba79f2cac2eb48804212cfd2a27b8e0ffb9',
        'rust',
    ),
    (
        f'https://static.rust-lang.org/dist/{RUST_NIGHTLY}/rust-std-nightly-x86_64-apple-darwin.tar.xz',
        'b94d74602fcfdca6e9b242c1bfc705df250aeaab4a160639175b7df07eaa95ed',
        'std-amd64',
    ),
)
GO_ARCHIVE = (
    'https://go.dev/dl/go1.27.5.darwin-arm64.tar.gz',
    'fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0',
    'go',
)


def digest(path):
    hasher = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            hasher.update(chunk)
    return hasher.hexdigest()


def download(url, checksum, dest):
    dest.parent.mkdir(parents=True, exist_ok=True)
    if dest.is_file() and digest(dest) == checksum:
        return dest
    with tempfile.NamedTemporaryFile(dir=dest.parent, delete=False) as tmp:
        part = Path(tmp.name)
    try:
        subprocess.run(['curl', '-fsSL', '--retry', '2', '--max-time', '420', url, '-o', str(part)], check=True)
        if digest(part) != checksum:
            raise ValueError(f'Checksum mismatch for {url}')
        os.replace(part, dest)
    finally:
        part.unlink(missing_ok=True)
    return dest


def fetch(directory):
    directory = Path(directory)
    directory.mkdir(parents=True, exist_ok=True)
    archives = (*RUST_ARCHIVES, GO_ARCHIVE)
    with ThreadPoolExecutor(max_workers=len(archives)) as pool:
        downloads = [pool.submit(download, url, checksum, directory / Path(url).name)
                     for url, checksum, _ in archives]
        return [job.result() for job in downloads]


def extract_installer(archive, work):
    with tarfile.open(archive) as source:
        source.extractall(work, filter='data')
    matches = [path for path in Path(work).iterdir() if path.is_dir()]
    if len(matches) != 1:
        raise ValueError(f'Expected one extracted directory in {archive}')
    return matches[0]


def install_rust(archive, prefix):
    with tempfile.TemporaryDirectory(prefix='.rust-', dir=prefix.parent) as work:
        installer = extract_installer(archive, work)
        command = ['bash', str(installer / 'install.sh'), f'--prefix={prefix}', '--disable-ldconfig']
        components = installer / 'components'
        if components.is_file() and 'rust-docs' in components.read_text(encoding='utf-8').splitlines():
            command.append('--without=rust-docs')
        subprocess.run(command, check=True)


def install_go(archive, prefix):
    if prefix.exists():
        shutil.rmtree(prefix)
    prefix.mkdir(parents=True)
    with tarfile.open(archive) as source:
        source.extractall(prefix, filter='data')
    nested = prefix / 'go'
    if nested.is_dir():
        for path in nested.iterdir():
            shutil.move(str(path), prefix / path.name)
        nested.rmdir()
    if not (prefix / 'bin' / 'go').is_file():
        raise ValueError(f'Darwin Go toolchain is missing from {prefix}')


def install(directory, guest_root):
    directory = Path(directory)
    guest_root = Path(guest_root)
    rust_prefix = guest_root / 'opt/yumebox/rust'
    go_prefix = guest_root / 'opt/yumebox/go'
    rust_prefix.parent.mkdir(parents=True, exist_ok=True)
    archives = {Path(url).name: directory / Path(url).name for url, _, _ in (*RUST_ARCHIVES, GO_ARCHIVE)}
    for path in archives.values():
        if not path.is_file():
            raise FileNotFoundError(f'Missing Darwin toolchain archive: {path}')
    install_rust(archives[Path(RUST_ARCHIVES[0][0]).name], rust_prefix)
    install_rust(archives[Path(RUST_ARCHIVES[1][0]).name], rust_prefix)
    install_go(archives[Path(GO_ARCHIVE[0]).name], go_prefix)
    print(f'Installed Darwin toolchains under {guest_root / "opt/yumebox"}')


def prefetch_cargo():
    cargo_home = Path(os.environ['CARGO_HOME'])
    cargo_home.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        ['cargo', 'fetch', '--locked', '--manifest-path', str(ROOT / 'override/rust/Cargo.toml')],
        check=True,
    )


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest='command', required=True)
    download_parser = sub.add_parser('download')
    download_parser.add_argument('directory', type=Path)
    install_parser = sub.add_parser('install')
    install_parser.add_argument('directory', type=Path)
    install_parser.add_argument('guest_root', type=Path)
    sub.add_parser('fetch-cargo')
    args = parser.parse_args()
    if args.command == 'download':
        fetch(args.directory)
    elif args.command == 'install':
        install(args.directory, args.guest_root)
    elif args.command == 'fetch-cargo':
        prefetch_cargo()
    else:
        raise ValueError(args.command)


if __name__ == '__main__':
    main()
