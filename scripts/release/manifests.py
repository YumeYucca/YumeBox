"""Generate stable WinGet and Scoop manifests, optionally including an AUR recipe."""
import json
import os
from pathlib import Path
import re

from assets import desktop_files, release_files

ROOT = Path(__file__).resolve().parents[2]
PROJECT = 'https://github.com/YumeYucca/YumeBox'
WINGET_ID = 'YumeYucca.YumeBox'
WINDOWS_ARCHES = {'amd64': ('x64', '64bit'), 'arm64': ('arm64', 'arm64')}


def render(version, sums, output, *, build_aur=False):
    base = version['base']
    if version['name'] != base or not re.fullmatch(r'[0-9]+\.[0-9]+\.[0-9]+', base):
        raise ValueError('Expected a stable release version')
    hashes = {}
    for line in sums.read_text(encoding='ascii').splitlines():
        value, name = line.split('  ')
        if name in hashes or not re.fullmatch('[0-9a-f]{64}', value):
            raise ValueError(f'Invalid checksum entry: {name}')
        hashes[name] = value
    if set(hashes) != set(release_files(version)):
        raise ValueError('Checksums do not match the release')
    url = f'{PROJECT}/releases/download/v{base}'
    config = json.loads((ROOT / 'desktop/mygo.json').read_text(encoding='utf8'))
    description = config['linux']['comment']
    license_id = config['license']
    winget = output / 'winget'
    winget.mkdir(parents=True, exist_ok=True)
    scoop = {'version': base, 'description': description, 'homepage': PROJECT, 'license': license_id,
             'architecture': {}, 'shortcuts': [['YumeBox.exe', 'YumeBox']], 'persist': 'data'}
    installers = ''

    def asset(target, suffix):
        return next(name for _, name in desktop_files(target, version) if name.endswith(suffix))

    for arch, (win, bucket) in WINDOWS_ARCHES.items():
        exe = asset(f'windows-{arch}', '.exe')
        for scope, switch in [('machine', 'AllUsers'), ('user', 'CurrentUser')]:
            installers += f"""- Architecture: {win}
  Scope: {scope}
  InstallerUrl: {url}/{exe}
  InstallerSha256: '{hashes[exe]}'
  InstallerSwitches:
    Silent: /S
    SilentWithProgress: /P
    Upgrade: /UPDATE
    Custom: /{switch}
"""
        portable = asset(f'windows-{arch}', '.zip')
        scoop['architecture'][bucket] = {'url': f'{url}/{portable}', 'hash': hashes[portable]}

    def manifest(suffix, kind, body):
        text = (f'# yaml-language-server: $schema=https://aka.ms/winget-manifest.{kind}.1.10.0.schema.json\n\n'
                f'PackageIdentifier: {WINGET_ID}\nPackageVersion: {base}\n{body}'
                f'ManifestType: {kind}\nManifestVersion: 1.10.0\n')
        (winget / f'{WINGET_ID}{suffix}.yaml').write_text(text, encoding='utf8', newline='\n')

    manifest('', 'version', 'DefaultLocale: en-US\n')
    manifest('.locale.en-US', 'defaultLocale', f"""PackageLocale: en-US
Publisher: YumeYucca
PackageName: YumeBox
PackageUrl: {PROJECT}
License: {license_id}
LicenseUrl: {PROJECT}/blob/v{base}/LICENSE
ShortDescription: {description}
Moniker: yumebox
ReleaseNotesUrl: {PROJECT}/releases/tag/v{base}
""")
    manifest('.installer', 'installer', f"""InstallerType: nullsoft
UpgradeBehavior: install
AppsAndFeaturesEntries:
- DisplayName: YumeBox
  Publisher: YumeYucca
  ProductCode: {config['identifier']}
Installers:
{installers}""")
    (output / 'yumebox.json').write_text(json.dumps(scoop, indent=2) + '\n', encoding='utf8', newline='\n')
    if not build_aur:
        return

    template = (ROOT / 'desktop/packaging/aur/PKGBUILD.in').read_text(encoding='utf8')
    archive = asset('linux-amd64', '.tar.gz')
    pkg = (template.replace('@VERSION@', base).replace('@SOURCE@', f'{url}/{archive}')
           .replace('@SHA256@', hashes[archive]))
    (output / 'PKGBUILD').write_text(pkg, encoding='utf8', newline='\n')


if __name__ == '__main__':
    render(json.loads(os.environ['YUME_VERSION']), Path('publish/SHA256SUMS'), Path('distribution'),
           build_aur=os.getenv('BUILD_AUR') == 'true')
