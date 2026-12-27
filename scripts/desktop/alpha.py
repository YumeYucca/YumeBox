"""Build the pinned official Mihomo Alpha executable."""
import argparse
from datetime import datetime, timezone
from pathlib import Path
import hashlib
import json
import os
import subprocess
import tarfile
import tempfile

ROOT = Path(__file__).resolve().parents[2] / 'desktop'
LOCK = json.loads((ROOT.parent / 'override/mihomo.json').read_text(encoding='utf-8'))
REV = LOCK['revision']
SHA256 = LOCK['archiveSha256']
SIZE = LOCK['archiveSize']
YAML_MODULE = 'go.yaml.in/yaml/v3'
INPUT_VERSION = REV + ' ' + LOCK['yamlVersion']


def host_platform():
    output = subprocess.check_output(['go', 'env', 'GOHOSTOS', 'GOHOSTARCH'], text=True).splitlines()
    return output[0], output[1]


def binary_name(system):
    return 'mihomo-alpha' + ('.exe' if system == 'windows' else '')


def is_current(output, system):
    rev_file = output / '.mihomo-alpha.rev'
    return (rev_file.is_file()
            and rev_file.read_text(encoding='ascii').strip() == INPUT_VERSION
            and (output / binary_name(system)).is_file())


def build(system=None, arch=None, dest=None, host=None, force=False, openwrt=False, tune=''):
    host = host or host_platform()
    system, arch = system or host[0], arch or host[1]
    output = (Path(dest) if dest else ROOT / 'build').resolve()
    if not force and is_current(output, system):
        return output / binary_name(system)
    env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED='0')
    if tune:
        key, value = tune.split('=', 1)
        env[key] = value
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
            candidates = [inputs / f'mihomo-{REV[:8]}.tar.gz', inputs / f'mihomo-alpha-{REV[:8]}.tar.gz']
            archive = next((candidate for candidate in candidates if candidate.is_file()), candidates[0])
            if not archive.is_file():
                raise FileNotFoundError(f'missing Mihomo source archive: {archive}')
        else:
            url = f'https://codeload.github.com/MetaCubeX/mihomo/tar.gz/{REV}'
            subprocess.run(['curl', '-fsSL', '--retry', '2', '--max-time', '90', url, '-o', str(archive)], check=True)
        data = archive.read_bytes()
        if len(data) != SIZE or hashlib.sha256(data).hexdigest() != SHA256:
            raise ValueError('Mihomo Alpha source archive checksum mismatch')
        with tarfile.open(archive) as source:
            timestamp = source.next().mtime
            source.extractall(tmp_path, filter='data')
        path = tmp_path / ('mihomo-' + REV)
        host_env = dict(os.environ, GOOS=host[0], GOARCH=host[1], CGO_ENABLED='0')
        subprocess.run(['go', 'run', './internal/genschema', '-check', path / 'config/config.go'],
                       cwd=ROOT.parent / 'override/yaml', env=host_env, check=True)
        yaml_dependency = f"{YAML_MODULE}@{LOCK['yamlVersion']}"
        subprocess.run(['go', 'mod', 'edit', '-require=' + yaml_dependency], cwd=path, env=env, check=True)
        subprocess.run(['go', 'mod', 'download', yaml_dependency], cwd=path, env=env, check=True)
        selected = subprocess.check_output(['go', 'list', '-mod=readonly', '-m', YAML_MODULE],
                                           cwd=path, env=env, text=True).strip()
        if selected != f"{YAML_MODULE} {LOCK['yamlVersion']}":
            raise ValueError(f'Unexpected Mihomo YAML module: {selected}')
        staged = tmp_path / 'output'
        staged.mkdir()
        name = binary_name(system)
        binary = output / name
        flags = f'-s -w -X github.com/metacubex/mihomo/constant.Version=alpha-{REV[:8]}'
        if openwrt:
            built = datetime.fromtimestamp(timestamp, timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')
            flags += f' -X github.com/metacubex/mihomo/constant.BuildTime={built}'
        subprocess.run(['go', 'build', '-mod=readonly', '-trimpath', *(['-buildvcs=false'] if openwrt else []),
                        '-tags', 'foss,with_gvisor',
                        '-ldflags', flags,
                        '-o', str(staged / name), '.'], cwd=path, env=env, check=True)
        if not (staged / name).is_file() or (staged / name).stat().st_size == 0:
            raise FileNotFoundError(f'go build did not produce {name}')
        if (system, arch) == tuple(host):
            subprocess.run([str(staged / name), '-v'], check=True)
        os.replace(staged / name, binary)
        (output / '.mihomo-alpha.rev').write_text(INPUT_VERSION + '\n', encoding='ascii')
        return binary


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--force', action='store_true')
    build(force=parser.parse_args().force)
