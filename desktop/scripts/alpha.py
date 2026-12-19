"""Build the pinned desktop Alpha executable, independent of the Android source tree."""
from pathlib import Path
import hashlib
import subprocess
import tarfile
import tempfile
import os

ROOT = Path(__file__).resolve().parents[1]
REV = '148bb6b3c8cc473abf6fc7a5b42070ea4e6e9330'


def build(system=None, arch=None):
    host = subprocess.check_output(['go', 'env', 'GOHOSTOS', 'GOHOSTARCH'], text=True).splitlines()
    system, arch = system or host[0], arch or host[1]
    env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED='0')
    output = ROOT / 'build'
    output.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='.stage-', dir=output) as tmp:
        archive = Path(tmp) / 'source.tgz'
        url = f'https://codeload.github.com/MetaCubeX/mihomo/tar.gz/{REV}'
        if os.getenv('YUME_INPUTS'):
            archive = Path(os.environ['YUME_INPUTS']) / f'mihomo-{REV[:8]}.tar.gz'
        else:
            subprocess.run(['curl', '-fsSL', '--retry', '2', '--max-time', '90', url, '-o', str(archive)], check=True)
        if hashlib.sha256(archive.read_bytes()).hexdigest() != '2c92dc92525855b5ad6669ee4336275e3fa435247945cdd3a4437c68ce05c18a':
            raise ValueError('Mihomo source archive checksum mismatch')
        with tarfile.open(archive) as source:
            source.extractall(tmp, filter='data')
        path = Path(tmp) / ('mihomo-' + REV)
        name = 'mihomo' + ('.exe' if system == 'windows' else '')
        subprocess.run(['go', 'build', '-mod=readonly', '-trimpath', '-tags', 'foss,with_gvisor',
                        '-ldflags', f'-s -w -X github.com/metacubex/mihomo/constant.Version=alpha-{REV[:8]}',
                        '-o', str(output / name), '.'], cwd=path, env=env, check=True)
        if [system, arch] == host:
            subprocess.run([str(output / name), '-v'], check=True)


if __name__ == '__main__':
    build()
