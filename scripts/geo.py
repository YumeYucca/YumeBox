"""Fetch and verify the same Geo data used by the Android asset pipeline."""
import gzip
import hashlib
import lzma
from concurrent.futures import ThreadPoolExecutor
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
ASSETS = {
    'geoip.metadb': '2333be7ad9388d607a3b9d5bd2f0e985d940cec0d3213516937f649a2bb25db5',
    'geosite.dat': 'feead93a8402b052d125b9b7074b90c26b8fe234ff77c825b497a157abbee0e6',
    'GeoLite2-ASN.mmdb': '397f7c0549849a70463779c0710aa17c098ab705d98d0231f97e4cf4127a88c8',
}

def fetch(dest, name, checksum):
    path = dest / name
    if path.exists() and hashlib.sha256(path.read_bytes()).hexdigest() == checksum:
        return
    url = 'https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/8099f9b0f86fb6fe36b0f5bb233144ba1d309ccc/' + name
    with tempfile.TemporaryDirectory(dir=dest) as work:
        part = Path(work) / name
        if os.getenv('YUME_INPUTS'):
            shutil.copyfile(Path(os.environ['YUME_INPUTS']) / 'geo' / name, part)
        else:
            subprocess.run(['curl', '-fsSL', '--retry', '2', '--max-time', '420', url, '-o', str(part)], check=True)
        if hashlib.sha256(part.read_bytes()).hexdigest() != checksum:
            raise ValueError(f'Geo checksum changed for {name}. Review the upstream release before updating pins.')
        os.replace(part, path)

def ensure(dest=None):
    dest = Path(dest) if dest else ROOT / 'build/geo'
    dest.mkdir(exist_ok=True, parents=True)
    # MyGo dev copies this entire generated directory, including stale assets.
    (dest / 'country.mmdb').unlink(missing_ok=True)
    with ThreadPoolExecutor(max_workers=len(ASSETS)) as tasks:
        list(tasks.map(lambda name: fetch(dest, name, ASSETS[name]), ASSETS))
    return dest


def prepare_browser_asn():
    name = 'GeoLite2-ASN.mmdb'
    source = ROOT / 'build/geo'
    source.mkdir(parents=True, exist_ok=True)
    fetch(source, name, ASSETS[name])
    target = ROOT / 'desktop/internal/infra/geo/asn' / (name + '.gz')
    with tempfile.TemporaryDirectory(prefix='.asn-', dir=target.parent) as work:
        part = Path(work) / name
        part.write_bytes(gzip.compress((source / name).read_bytes(), compresslevel=6, mtime=0))
        os.replace(part, target)
    return target


def compress_android(output):
    source = ensure()
    output.mkdir(parents=True, exist_ok=True)
    (output / 'BundleMRS.7z').unlink(missing_ok=True)
    for name in ASSETS:
        target = 'ASN.mmdb' if name == 'GeoLite2-ASN.mmdb' else name
        with (source / name).open('rb') as src, lzma.open(output / (target + '.xz'), 'wb') as dst:
            shutil.copyfileobj(src, dst)


if __name__ == '__main__':
    ensure()
