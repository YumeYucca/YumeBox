"""Package the browser dashboards without putting optional assets on the startup path."""
import base64
import hashlib
import json
import os
import re
import subprocess

from version import ROOT, current

SCENES = {'regions/' + theme + code + '.webp' for theme in ('', 'night/')
          for code in ('jp', 'hk', 'sg', 'tw', 'kr', 'gb', 'de', 'us-ny')}

LOADER = """async function instantiate(url) {
        let response = await fetch(url)
        if (!response.ok) throw new Error('WASM HTTP ' + response.status)
        if (WebAssembly.instantiateStreaming && response.body) {
          // Some uhttpd versions serve .wasm as application/octet-stream.
          if (response.headers.get('Content-Type') !== 'application/wasm')
            response = new Response(response.body, {headers: {'Content-Type':'application/wasm'}})
          return WebAssembly.instantiateStreaming(response, go.importObject)
        }
        return WebAssembly.instantiate(await response.arrayBuffer(), go.importObject)
      }"""


def digest(data):
    return base64.b64encode(hashlib.sha256(data).digest()).decode('ascii')


def validate(site):
    html = (site / 'index.html').read_text(encoding='utf8')
    wasm, = site.glob('*.wasm')
    if (wasm.name not in html or hashlib.sha256(wasm.read_bytes()).hexdigest()[:12] != wasm.name.split('.')[-2]
            or 'instantiateStreaming(response' not in html):
        raise ValueError('Invalid WASM loader or digest')
    manifest = json.loads(html.split('window.yumeboxAssets = ', 1)[1].split('\n', 1)[0])
    if SCENES.union({'asn'}) != set(manifest):
        raise ValueError('Missing dashboard assets')
    for entry in manifest.values():
        name = entry['file']
        if not re.fullmatch(r'assets/[0-9a-f]{16}\.(?:bin|webp)', name):
            raise ValueError('Invalid dashboard asset path')
        data = (site / name).read_bytes()
        if len(data) != entry['size'] or 'sha256-' + digest(data) != entry['integrity']:
            raise ValueError('Invalid dashboard asset: ' + name)


def package(site, asn):
    assets = site / 'assets'
    assets.mkdir()
    manifest = {}

    def add(key, data, suffix):
        name = hashlib.sha256(data).hexdigest()[:16] + suffix
        (assets / name).write_bytes(data)
        manifest[key] = dict(file='assets/' + name, size=len(data), integrity='sha256-' + digest(data))

    add('asn', asn.read_bytes(), '.bin')
    resources = ROOT / 'desktop/resources'
    for scene in sorted(SCENES):
        add(scene, (resources / scene).read_bytes(), '.webp')
    (assets / 'NOTICE.txt').write_bytes((ROOT / 'desktop/internal/infra/geo/asn/NOTICE').read_bytes())
    index = site / 'index.html'
    html = index.read_text(encoding='utf8')
    prefix = 'window.yumeboxAssets = ' + json.dumps(manifest, separators=(',', ':')) + '\n      '
    wasm, = site.glob('*.wasm')
    old = f'WebAssembly.instantiateStreaming(fetch("{wasm.name}"), go.importObject)'
    if html.count(old) != 1:
        raise ValueError('MyGo web loader changed')
    html = html.replace(old, prefix + LOADER + f'\n      instantiate("{wasm.name}")')
    index.write_text(html, encoding='utf8', newline='\n')
    validate(site)


def build(target):
    from geo import prepare_browser_asn

    asn = prepare_browser_asn()
    env = os.environ.copy()
    env['GOFLAGS'] = (env.get('GOFLAGS', '') + ' -tags=yumebox_assets').strip()
    subprocess.run(['go', 'tool', 'mygo', 'build', '-platform', 'web', '-version', current()['base']],
                   cwd=ROOT / target, env=env, check=True)
    package(ROOT / target / 'dist/web', asn)
