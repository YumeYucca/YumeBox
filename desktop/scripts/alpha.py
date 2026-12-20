"""Build the pinned official Mihomo Alpha and Meta executables."""
from pathlib import Path
import hashlib
import os
import subprocess
import sys
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[1]
BRANCHES = {
    'alpha': {
        'rev': '4cd419e204b2a60b1ea28399983fce9403f42951',
        'sha256': '94e8211d50c4f718a0305d25d9c8217a6e53fb929b2530f696737aa3cb18540f',
        'size': 1357635,
    },
    'meta': {
        'rev': 'af0c8cd6fe314e01cad8bb6bfbe3df717262a1a0',
        'sha256': 'd30a404516000f336457e2e06af3b810b9296795e8ec5ff108da38fbb18b5715',
        'size': 1308120,
    },
}


def host_platform():
    output = subprocess.check_output(['go', 'env', 'GOHOSTOS', 'GOHOSTARCH'], text=True).splitlines()
    return output[0], output[1]


def binary_name(system, branch):
    if branch not in BRANCHES:
        raise ValueError(f'unsupported Mihomo branch {branch!r}')
    return f'mihomo-{branch}' + ('.exe' if system == 'windows' else '')


def is_current(output, system, branch):
    rev_file = output / f'.mihomo-{branch}.rev'
    return (rev_file.is_file()
            and rev_file.read_text(encoding='ascii').strip() == BRANCHES[branch]['rev']
            and (output / binary_name(system, branch)).is_file())


def ensure(system, arch, dest, host=None):
    """Build every branch whose pinned revision is not already present in dest."""
    output = Path(dest).resolve()
    for branch in BRANCHES:
        if not is_current(output, system, branch):
            build(system, arch, output, branch=branch, host=host)


def build(system=None, arch=None, dest=None, branch='alpha', host=None, force=False):
    if branch not in BRANCHES:
        raise ValueError(f'unsupported Mihomo branch {branch!r}')
    host = host or host_platform()
    system, arch = system or host[0], arch or host[1]
    meta = BRANCHES[branch]
    rev = meta['rev']
    output = (Path(dest) if dest else ROOT / 'build').resolve()
    if not force and is_current(output, system, branch):
        return output / binary_name(system, branch)
    env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED='0')
    flags = env.get('GOFLAGS', '').split()
    if not any(flag == '-p' or flag.startswith('-p=') for flag in flags):
        flags.append('-p=1')
        env['GOFLAGS'] = ' '.join(flags)
    output.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='.stage-', dir=output) as tmp:
        tmp_path = Path(tmp)
        archive = tmp_path / 'source.tgz'
        if os.getenv('YUME_INPUTS'):
            inputs = Path(os.environ['YUME_INPUTS'])
            candidates = [inputs / f'mihomo-{rev[:8]}.tar.gz', inputs / f'mihomo-{branch}-{rev[:8]}.tar.gz']
            archive = next((candidate for candidate in candidates if candidate.is_file()), candidates[0])
            if not archive.is_file():
                raise FileNotFoundError(f'missing Mihomo source archive: {archive}')
        else:
            url = f'https://codeload.github.com/MetaCubeX/mihomo/tar.gz/{rev}'
            subprocess.run(['curl', '-fsSL', '--retry', '2', '--max-time', '90', url, '-o', str(archive)], check=True)
        data = archive.read_bytes()
        if len(data) != meta['size'] or hashlib.sha256(data).hexdigest() != meta['sha256']:
            raise ValueError(f'Mihomo {branch} source archive checksum mismatch')
        with tarfile.open(archive) as source:
            source.extractall(tmp_path, filter='data')
        path = tmp_path / ('mihomo-' + rev)
        staged = tmp_path / 'output'
        staged.mkdir()
        name = binary_name(system, branch)
        binary = output / name
        subprocess.run(['go', 'build', '-mod=readonly', '-trimpath',
                        '-tags', 'foss,with_gvisor',
                        '-ldflags', f'-s -w -X github.com/metacubex/mihomo/constant.Version={branch}-{rev[:8]}',
                        '-o', str(staged / name), '.'], cwd=path, env=env, check=True)
        if not (staged / name).is_file() or (staged / name).stat().st_size == 0:
            raise FileNotFoundError(f'go build did not produce {name}')
        if (system, arch) == tuple(host):
            subprocess.run([str(staged / name), '-v'], check=True)
        os.replace(staged / name, binary)
        (output / f'.mihomo-{branch}.rev').write_text(rev + '\n', encoding='ascii')
        return binary


if __name__ == '__main__':
    arguments = sys.argv[1:]
    force = '--force' in arguments
    selected = [item for item in arguments if item != '--force'] or list(BRANCHES)
    for item in selected:
        build(branch=item, force=force)
