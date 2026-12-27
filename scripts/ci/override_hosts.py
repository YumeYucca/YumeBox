"""Build and verify the WASI probe host for all OpenWrt kernel baselines."""
import argparse
import os
from pathlib import Path
import subprocess
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from ci.openwrt_targets import CORES, targets
from desktop.alpha import LOCK, YAML_MODULE
from openwrt import MACHINES
from version import ROOT


def verify(binary, goarch, tuning):
    with binary.open('rb') as stream:
        header = stream.read(20)
    bits, endian, machine = MACHINES[goarch]
    if (header[:6] != b'\x7fELF' + bytes([bits, endian])
            or int.from_bytes(header[18:20], 'little' if endian == 1 else 'big') != machine):
        raise ValueError(f'Unexpected ELF target: {binary}')
    info = subprocess.check_output(['go', 'version', '-m', binary], text=True)
    settings = {line.removeprefix('\tbuild\t') for line in info.splitlines() if line.startswith('\tbuild\t')}
    required = {'GOOS=linux', f'GOARCH={goarch}', 'CGO_ENABLED=0'}
    if tuning:
        required.add(tuning)
    if not required <= settings or f"\tdep\t{YAML_MODULE}\t{LOCK['yamlVersion']}\t" not in info:
        raise ValueError(f'Unexpected Go build settings: {binary}')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--core', choices=CORES, action='append')
    args = parser.parse_args()
    selected = args.core or list(CORES)
    for core in selected:
        goarch, tuning, _ = CORES[core]
        output = args.output.resolve() / core / 'override-wasi'
        output.parent.mkdir(parents=True, exist_ok=True)
        env = dict(os.environ, GOOS='linux', GOARCH=goarch, CGO_ENABLED='0', GOWORK='off')
        if tuning:
            key, value = tuning.split('=', 1)
            env[key] = value
        subprocess.run(['go', 'build', '-p=1', '-mod=readonly', '-buildvcs=false', '-trimpath', '-ldflags=-s -w',
                        '-o', output, '.'], cwd=ROOT / 'override/wasi', env=env, check=True)
        verify(output, goarch, tuning)
        print(f'{core}: {output.stat().st_size:,} bytes', flush=True)
    rows = [row for row in targets() if row['core'] in selected]
    print(f'Verified {len(selected)} host binaries corresponding to {len(rows)} SDK rows.')


if __name__ == '__main__':
    main()
