"""Wrap MyGo's Linux payload in the official type-2 runtime and a SquashFS image."""
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile

# https://github.com/AppImage/type2-runtime/releases/tag/20251108
RUNTIMES = {
    'amd64': ('x86_64', '2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d'),
    'arm64': ('aarch64', '00cbdfcf917cc6c0ff6d3347d59e0ca1f7f45a6df1a428a0d6d8a78664d87444'),
}


def package(folder, arch, version):
    cpu, digest = RUNTIMES[arch]
    stem = f'yumebox-{version}-linux-{arch}'
    with tempfile.TemporaryDirectory(dir=folder) as tmp:
        work = Path(tmp)
        runtime = work / 'runtime'
        if os.getenv('YUME_INPUTS'):
            runtime = Path(os.environ['YUME_INPUTS']) / f'runtime-{cpu}'
        else:
            url = f'https://github.com/AppImage/type2-runtime/releases/download/20251108/runtime-{cpu}'
            subprocess.run(['curl', '-fsSL', '--retry', '2', '--max-time', '90', url, '-o', runtime], check=True)
        with runtime.open('rb') as src:
            if hashlib.file_digest(src, 'sha256').hexdigest() != digest:
                raise ValueError(f'Unexpected AppImage runtime for {arch}')

        # The tarball contains exactly the installed files, including MyGo's native libraries.
        app = work / 'AppDir'
        with tarfile.open(folder / (stem + '.tar.gz')) as archive:
            archive.extractall(app, filter='data')
        for name in ('yumebox', 'mihomo-alpha', 'override', 'profile-yaml'):
            if not os.access(app / name, os.X_OK):
                raise ValueError(f'Missing Linux executable: {name}')
        for name in ('yumebox.png', 'yumebox.desktop'):
            if not (app / name).is_file():
                raise ValueError(f'Missing AppDir resource: {name}')
        (app / 'AppRun').symlink_to('yumebox')
        (app / '.DirIcon').symlink_to('yumebox.png')
        image = work / (stem + '.AppImage')
        subprocess.run(['mksquashfs', app, image, '-noappend', '-all-root', '-no-progress',
                        '-comp', 'zstd', '-offset', str(runtime.stat().st_size)], check=True)
        with image.open('r+b') as out, runtime.open('rb') as src:
            shutil.copyfileobj(src, out)
            if out.read(4) != b'hsqs':
                raise ValueError('Missing SquashFS superblock after runtime')
        image.chmod(0o755)
        os.replace(image, folder / image.name)
