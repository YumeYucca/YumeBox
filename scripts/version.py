"""Version identity shared by Gradle, MyGo, and the release manifest."""
import argparse
from datetime import datetime
import json
import os
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
OFFSETS = {'pr': 0, 'nightly': 0, 'stable': 2}


def resolve(number=0, branch='', commit=''):
    props = dict(line.split('=', 1) for line in (ROOT / 'product.properties').read_text(encoding='utf-8').splitlines()
                 if line.startswith('project.'))
    base = props['project.version.name']
    epoch = int(props['project.version.code'])
    if not re.fullmatch(r'\d+\.\d+\.\d+', base) or epoch <= 0 or number < 0:
        raise ValueError('Invalid product version or build number')
    branch = re.sub('[^a-z0-9]+', '-', branch.lower()).strip('-') if commit else ''
    short = commit[:8]
    name = '.'.join(part for part in (base, branch, short) if part)
    return dict(base=base, name=name, code=epoch + number, number=number, branch=branch, hash=short)


def current():
    value = os.getenv('YUME_VERSION')
    return json.loads(value) if value else resolve()


def ci_version(channel, count, commit='', *, build_date=''):
    # Preserve existing build numbers and allow stable to replace the same commit's Nightly.
    version = resolve(3 * count + OFFSETS[channel])
    if count < 1 or version['code'] > 65535:
        raise ValueError('Invalid history length or Windows file version overflow')
    if channel in ('pr', 'nightly'):
        if not re.fullmatch('[0-9a-f]{8,40}', commit):
            raise ValueError('Missing CI commit')
        suffix = ('pr.' if channel == 'pr' else 'n.') + commit[:8]
    else:
        suffix = ''
    if suffix:
        version['name'] += '-' + suffix
    if channel == 'nightly':
        if not re.fullmatch('[0-9]{6}', build_date):
            raise ValueError('Nightly requires a YYMMDD build date')
        datetime.strptime(build_date, '%y%m%d')
        version['build_date'] = build_date
    version.update(channel=channel, suffix=suffix)
    return version


def artifact_version(version):
    """Complete filename suffix, independent of the version embedded in packages."""
    if version.get('channel') == 'nightly':
        return f"{version['build_date']}.{version['code']}"
    return 'v' + version['name']


def artifact_name(platform, version, extension, *, arch='', firmware=''):
    parts = ('YumeBox', platform, arch, firmware, artifact_version(version))
    return '-'.join(part for part in parts if part) + '.' + extension


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--ci', action='store_true', help='include the full history of the checked-out commit')
    parser.add_argument('--channel', choices=OFFSETS, default='stable')
    parser.add_argument('--branch', default='')
    parser.add_argument('--hash', default='')
    parser.add_argument('--date', default='', help='original CI build date in Asia/Shanghai (YYMMDD)')
    parser.add_argument('--tag', help='require the tag to match the resolved version')
    args = parser.parse_args()
    number = 0
    if args.ci:
        def git(*args):
            return subprocess.check_output(['git', *args], cwd=ROOT, text=True).strip()
        if git('rev-parse', '--is-shallow-repository') != 'false':
            parser.error('CI version codes require fetch-depth: 0')
        number = int(git('rev-list', '--count', 'HEAD'))
    version = (ci_version(args.channel, number, args.hash, build_date=args.date) if args.ci
               else resolve(number, args.branch, args.hash))
    if (args.ci and args.channel in ('stable', 'nightly') and
            os.getenv('GITHUB_REPOSITORY') == 'YumeYucca/YumeBox'):
        version['desktopUpdates'] = True
        key = os.getenv('MYGO_UPDATER_PUBLIC_KEY', '').strip()
        if key:
            version['updatePublicKey'] = key
    if args.tag is not None and args.tag != 'v' + version['name']:
        parser.error('Expected tag v' + version['name'])
    value = json.dumps(version, separators=(',', ':'))
    print(value)
    if os.getenv('GITHUB_OUTPUT'):
        with open(os.environ['GITHUB_OUTPUT'], 'a', encoding='utf-8') as output:
            print('version=' + value, file=output)


if __name__ == '__main__':
    main()
