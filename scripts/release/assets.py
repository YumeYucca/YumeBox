"""Keep raw binaries, intermediate files and signing material out of releases."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil


def desktop_files(base, code):
    version = f'{base}.{code}'
    for arch, rpm in [('amd64', 'x86_64'), ('arm64', 'aarch64')]:
        yield 'windows', f'windows-{arch}', f'yumebox-setup-{base}-{arch}.exe'
        yield 'linux', f'linux-{arch}', f'yumebox_{version}_{arch}.deb'
        yield 'linux', f'linux-{arch}', f'yumebox-{version}-1.{rpm}.rpm'
        yield 'linux', f'linux-{arch}', f'yumebox-{version}-linux-{arch}.tar.gz'
        yield 'macos', f'darwin-{arch}', f'yumebox-{version}-{arch}.dmg'
    yield 'macos', 'darwin-universal', f'yumebox-{version}.dmg'


def collect(target, version, publish):
    base = version['base']
    packages = list(desktop_files(base, version['code']))
    if target != 'release':
        publish.mkdir()
        for system, folder, name in packages:
            if system == target:
                src = Path('desktop/dist') / folder / name
                if not src.is_file() or not src.stat().st_size:
                    raise ValueError(f'Missing installer: {src}')
                shutil.copyfile(src, publish / name)
        return

    expected = {name for _, _, name in packages}
    expected.update(f'YumeBox-{variant}-{base}.apk' for variant in ('external', 'builtin'))
    actual = {p.name for p in publish.iterdir()}
    if actual != expected:
        raise ValueError(f'Missing: {expected - actual}; unexpected: {actual - expected}')
    checksums = []
    for name in sorted(expected):
        path = publish / name
        if not path.is_file() or not path.stat().st_size:
            raise ValueError(f'Not a package: {path}')
        with path.open('rb') as f:
            digest = hashlib.file_digest(f, 'sha256').hexdigest()
        checksums.append(f'{digest}  {name}\n')
    (publish / 'SHA256SUMS').write_text(''.join(checksums), encoding='ascii', newline='\n')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('target', choices=['windows', 'linux', 'macos', 'release'])
    collect(parser.parse_args().target, json.loads(os.environ['YUME_VERSION']), Path('publish'))
