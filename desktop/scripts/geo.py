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
    'geoip.metadb': '24600e5565bc2d5f3cb49c112e42d35c51c5e8db06b58c1335a9ab4dbeeff8ea',
    'geosite.dat': 'a2649047390a543369f7b48e473a18ee0074fb034e15f1a3fecb2d593988016a',
    'GeoLite2-ASN.mmdb': 'f539e23a2dfedeecfafe85b188fe22e647352dd3760f469d709f3ce2e7f2ea8e',
    'country.mmdb': '5f1f154a7e42033876932006ecec6439569d021de000c7e00a6d32a7b7514cd9',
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

if __name__ == '__main__':
    dest = ROOT / 'build/geo'
    dest.mkdir(exist_ok=True, parents=True)
    with ThreadPoolExecutor(max_workers=4) as tasks:
        list(tasks.map(lambda name: fetch(dest, name, ASSETS[name]), ASSETS))
