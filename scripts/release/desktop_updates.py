"""Publish MyGo updates from the final, platform-signed desktop payloads."""
import base64
import gzip
import hashlib
import json
import os
from pathlib import PurePosixPath
import stat
import tarfile
import zipfile

try:
    from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
    from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
except ImportError:
    Ed25519PrivateKey = None

from version import ROOT, artifact_name

DESKTOP_MANIFEST = 'desktop.json'
PLATFORMS = {'windows': 'windows', 'macos': 'darwin', 'linux': 'linux'}


def update_archives(version):
    # The Linux tarball is already the archive written by mygo build.
    return [artifact_name(platform, version, 'tar.gz', arch=arch)
            for platform in ('windows', 'macos') for arch in ('amd64', 'arm64')]


def repack(source, destination, platform):
    # Preserve the signed bytes and executable modes. portable.txt belongs to the
    # user's installation, never add it to an NSIS install or remove it on update.
    executable = 'YumeBox.exe' if platform == 'windows' else 'YumeBox.app/Contents/MacOS/YumeBox'
    # A retry of the same Nightly must reproduce the original digest.
    with (zipfile.ZipFile(source) as bundle, destination.open('xb') as output,
          gzip.GzipFile(filename='', mode='wb', fileobj=output, mtime=0, compresslevel=6) as compressed,
          tarfile.open(fileobj=compressed, mode='w|') as archive):
        bundle.getinfo(executable)
        for entry in bundle.infolist():
            name = entry.filename
            if entry.is_dir() or name == 'portable.txt':
                continue
            path = PurePosixPath(name)
            mode = entry.external_attr >> 16
            if (path.is_absolute() or '..' in path.parts or '\\' in name or ':' in name or
                    stat.S_ISLNK(mode) or (platform == 'macos' and path.parts[0] != 'YumeBox.app')):
                raise ValueError(f'Invalid update entry: {name}')
            info = tarfile.TarInfo(name)
            info.size, info.mode = entry.file_size, mode & 0o777 or 0o644
            with bundle.open(entry) as data:
                archive.addfile(info, data)


def desktop_manifest(directory, version, repo, tag, commit, notes):
    url = f'https://github.com/{repo}/releases'
    result = dict(schemaVersion=1, channel=version['channel'], versionName=version['name'],
                  versionCode=version['code'], commitSha=commit, notes=notes,
                  releaseUrl=f'{url}/tag/{tag}', archives={})
    public = version.get('updatePublicKey')
    if not public:
        return result
    if Ed25519PrivateKey is None:
        raise RuntimeError('Signing MyGo updates requires python3-cryptography')
    raw = base64.b64decode(os.environ['MYGO_UPDATER_PRIVATE_KEY'].strip(), validate=True)
    key = Ed25519PrivateKey.from_private_bytes(raw[:32])
    if (raw[32:] != key.public_key().public_bytes(Encoding.Raw, PublicFormat.Raw) or
            raw[32:] != base64.b64decode(public, validate=True)):
        raise ValueError('MyGo update keys do not match')
    identifier = json.loads((ROOT / 'desktop/mygo.json').read_text(encoding='utf8'))['identifier']
    revision = f"{version['base']}.{version['code']}"
    for platform, system in PLATFORMS.items():
        for arch in ('amd64', 'arm64'):
            target = f'{system}-{arch}'
            name = artifact_name(platform, version, 'tar.gz', arch=arch)
            archive = directory / name
            if platform != 'linux':
                repack(directory / artifact_name(platform, version, 'zip', arch=arch), archive, platform)
            with archive.open('rb') as stream:
                digest = hashlib.file_digest(stream, 'sha256').hexdigest()
            # MyGo internal/update.File.Statement binds the archive to app, target and revision.
            statement = (f'mygo-update-file-2\napp {identifier}\nkind archive\ntarget {target}\n'
                         f'version {revision}\nfrom \nsha256 {digest}\n').encode()
            result['archives'][target] = dict(url=f'{url}/download/{tag}/{name}', size=archive.stat().st_size,
                                              signature2=base64.b64encode(key.sign(statement)).decode())
    return result
