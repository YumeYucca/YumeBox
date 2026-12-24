"""Fetch and verify the same Geo data used by the Android asset pipeline."""
import hashlib
from concurrent.futures import ThreadPoolExecutor
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
ASSETS = {
    'geoip.metadb': '3c47dd4dfeeb81106b53dfc38bafda076a98c73a051ff1de8f23709021e08b37',
    'geosite.dat': '9a8ec164b9b9f15636d2f8c10ebb3340d39e9d54dd2a541e368aa55fd76b12ca',
    'GeoLite2-ASN.mmdb': 'f539e23a2dfedeecfafe85b188fe22e647352dd3760f469d709f3ce2e7f2ea8e',
}

def fetch(dest, name, checksum):
    path = dest / name
    if path.exists() and hashlib.sha256(path.read_bytes()).hexdigest() == checksum:
        return
    url = 'https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest/' + name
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
    if dest == ROOT / 'build/geo':
        (dest / 'country.mmdb').unlink(missing_ok=True)
    with ThreadPoolExecutor(max_workers=len(ASSETS)) as tasks:
        list(tasks.map(lambda name: fetch(dest, name, ASSETS[name]), ASSETS))
    return dest


if __name__ == '__main__':
    ensure()
