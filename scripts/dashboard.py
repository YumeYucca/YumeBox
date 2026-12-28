"""Package the browser dashboards without putting optional assets on the startup path."""
import base64
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
from textwrap import indent

from version import ROOT, current

SCENES = {'regions/' + theme + code + '.webp' for theme in ('', 'night/')
          for code in ('jp', 'hk', 'sg', 'tw', 'kr', 'gb', 'de', 'us-ny')}

LOADER = """async function instantiate(url) {
        const file = await fetch(url)
        if (!file.ok) throw new Error('WASM HTTP ' + file.status)
        // Fetch already decodes Content-Encoding. Plain static servers such
        // as uhttpd send the gzip file itself, with no encoding header.
        let body = file.body
        if (file.headers.get('Content-Encoding') !== 'gzip') {
          if (!window.DecompressionStream)
            throw new Error('This dashboard needs a browser with gzip DecompressionStream support')
          body = body.pipeThrough(new DecompressionStream('gzip'))
        }
        const response = new Response(body, {headers: {'Content-Type':'application/wasm'}})
        if (WebAssembly.instantiateStreaming) {
          return WebAssembly.instantiateStreaming(response, go.importObject)
        }
        return WebAssembly.instantiate(await response.arrayBuffer(), go.importObject)
      }"""


def digest(data):
    return base64.b64encode(hashlib.sha256(data).digest()).decode('ascii')


def version_label(version):
    return f"{version['name']} ({version['code']})"


def validate(site):
    html = (site / 'index.html').read_text(encoding='utf8')
    wasm, = site.glob('*.wasm.gz')
    with gzip.open(wasm, 'rb') as stream:
        binary = stream.read()
    if version_label(current()).encode() not in binary:
        raise ValueError('Dashboard version does not match this build')
    if (f'instantiate("{wasm.name}")' not in html or hashlib.sha256(binary).hexdigest()[:12] != wasm.stem.split('.')[-2]
            or 'instantiateStreaming(response' not in html or 'window.yumeboxDrawInstances =' not in html):
        raise ValueError('Invalid WASM loader or digest')
    manifest = json.loads(html.split('window.yumeboxAssets = ', 1)[1].split('\n', 1)[0])
    if SCENES != set(manifest):
        raise ValueError('Missing dashboard assets')
    for entry in manifest.values():
        name = entry['file']
        if not re.fullmatch(r'assets/[0-9a-f]{16}\.webp', name):
            raise ValueError('Invalid dashboard asset path')
        data = (site / name).read_bytes()
        if len(data) != entry['size'] or 'sha256-' + digest(data) != entry['integrity']:
            raise ValueError('Invalid dashboard asset: ' + name)


def package(site, *, standalone=False):
    assets = site / 'assets'
    assets.mkdir()
    manifest = {}

    def add(key, data, suffix):
        name = hashlib.sha256(data).hexdigest()[:16] + suffix
        (assets / name).write_bytes(data)
        manifest[key] = dict(file='assets/' + name, size=len(data), integrity='sha256-' + digest(data))

    resources = ROOT / 'desktop/resources'
    for scene in sorted(SCENES):
        add(scene, (resources / scene).read_bytes(), '.webp')
    index = site / 'index.html'
    html = index.read_text(encoding='utf8')
    prefix = 'window.yumeboxAssets = ' + json.dumps(manifest, separators=(',', ':')) + '\n      '
    wasm, = site.glob('*.wasm')
    old = f'WebAssembly.instantiateStreaming(fetch("{wasm.name}"), go.importObject)'
    if not standalone:
        runtime = hashlib.sha256((site / 'wasm_exec.js').read_bytes()).hexdigest()[:12]
        html = html.replace('src="wasm_exec.js"', f'src="wasm_exec.js?v={runtime}"')
    if html.count(old) != 1:
        raise ValueError('MyGo web loader changed')
    instances = (ROOT / 'scripts/web/instances.js').read_text(encoding='utf8').rstrip() + '\n      '
    if standalone:
        instances += (ROOT / 'webpage/controller.js').read_text(encoding='utf8').rstrip() + '\n      '
    # Keep MyGo's digest of the uncompressed module. Ship only one copy;
    # the router need not compress responses or store the expanded binary.
    packed = wasm.with_suffix('.wasm.gz')
    with wasm.open('rb') as src, packed.open('wb') as out:
        with gzip.GzipFile(filename='', fileobj=out, mode='wb', mtime=0, compresslevel=9) as dst:
            shutil.copyfileobj(src, dst)
    print(f'WASM: {wasm.stat().st_size:,} bytes, {packed.stat().st_size:,} bytes gzip')
    wasm.unlink()
    html = html.replace('<head>', f'<head>\n    <link rel="preload" href="{packed.name}" as="fetch" crossorigin>')
    html = html.replace(old, instances + prefix + LOADER + f'\n      instantiate("{packed.name}")')
    index.write_text(html, encoding='utf8', newline='\n')
    validate(site)


def patch_backend(path, hooks):
    source = path.read_text(encoding='utf8')
    for before, after in hooks.items():
        if source.count(before) != 1:
            raise ValueError(f'Unexpected MyGo browser source in {path.name}: {before}')
        source = source.replace(before, after)
    path.write_text(source, encoding='utf8', newline='\n')


def optimize_fragment_shader(path):
    """Share coverage and paint work without changing MyGo's primitive dispatch."""
    source = path.read_text(encoding='utf8')
    # Keep the primitive IDs, coverage math and shader entry points in sync
    # with the pinned MyGo renderer. Check before replacing repeated calls.
    if hashlib.sha256(source.encode()).hexdigest() != 'cbbb06010005b833c43768f2fc2ee98c1a93789c2d72f9e2afa85453b24d80ad':
        raise ValueError('Review the MyGo fragment shader before updating the browser backend')
    start = source.index('// perspectiveCoverage is')
    end = source.index('float clipCoverage()', start)
    coverage = (ROOT / 'scripts/web/coverage.glsl').read_text(encoding='utf8')
    source = source[:start] + coverage + '\n' + source[end:]
    # ANGLE inlines the full gradient/AA implementations for each call in
    # the general shader. Compute each once, preserving glyph-specific radii.
    shape = 'localCoverage(p, vRect, vRadii, transformedAA(), fr)'
    paint = 'paint(p, vParam, vRect, vColor, vColor2, vGrad)'
    source = source.replace(shape, 'shape').replace(paint, 'ink')
    source = source.replace(
        'float glyphCov = transformedAA() > 0.5 ? localCoverage(p, vRect, vec4(0.0), 1.0, fr) : 1.0;',
        '''bool glyph = (kind > 1.5 && kind < 3.5) || kind > 4.5;
	float shape = localCoverage(p, vRect, glyph ? vec4(0.0) : vRadii, transformedAA(), fr);
	float glyphCov = transformedAA() > 0.5 ? shape : 1.0;''')
    source = source.replace('float clip = clipCoverage();', '''float clip = clipCoverage();
	vec4 ink = vec4(0.0);
	if (kind < 0.5 || (kind > 1.5 && kind < 2.5) || kind > 4.5)
		ink = ''' + paint + ';')
    path.write_text(source, encoding='utf8', newline='\n')


def browser_module(work):
    """Patch just this build, leaving Desktop and the Go module cache untouched."""
    name = 'github.com/egoist/mygo'
    info = json.loads(subprocess.check_output(['go', 'mod', 'download', '-json', name], cwd=ROOT))
    if info['Version'] != 'v1.0.0-beta.14':
        raise ValueError('Review the MyGo surface hooks before updating the browser backend')
    module = work / 'mygo'
    # Module-cache directories are read-only on Linux. Create fresh writable
    # directories so that neither patching nor cleanup needs elevated rights.
    source_dir = Path(info['Dir'])
    for path in source_dir.rglob('*'):
        if path.is_file():
            dest = module / path.relative_to(source_dir)
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(path, dest)
    backend = module / 'internal/web'
    shutil.copyfile(ROOT / 'scripts/web/scale.go', backend / 'yumebox_scale.go')
    patch_backend(backend / 'surface.go', {
        '"strconv"': '"strconv"\n\t"strings"',
        'type surface struct {': 'type surface struct {\n\tpacing frameScale',
        's.frame = js.FuncOf(func(js.Value, []js.Value) any {': '''s.pacing.android = strings.Contains(js.Global().Get("navigator").Get("userAgent").String(), "Android")
	s.frame = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if s.pacing.android { s.pacing.observe(args[0].Float()) }''',
        'w.b.sync(s.drawFrame)': 'w.b.sync(s.drawFrame)\n\t\ts.pacing.waitingForInput = !s.pending',
        '_, pressure := device(e)': '''switch kind {
	case platform.TouchDown: s.pacing.touches++
	case platform.TouchUp, platform.TouchCancel: s.pacing.touches = max(0, s.pacing.touches-1)
	}
	_, pressure := device(e)''',
        'r.Get("height").Float(), devicePixelRatio()': 'r.Get("height").Float(), s.pacing.ratio(devicePixelRatio(), s.gl != nil)',
        # The existing ResizeObserver and window resize listener already
        # measure geometry. Only resample synchronously for a ratio change
        # or where there is no observer.
        's.measure()\n\tpw, ph := s.pixels()': '''if s.observer.IsUndefined() || s.scale != s.pacing.ratio(devicePixelRatio(), s.gl != nil) {
		s.measure()
	}
	pw, ph := s.pixels()''',
    })
    # The WebGL renderer streams every frame into the same buffer. Bind
    # a cached offset once per batch instead of crossing syscall/js for
    # every float4. Keep the stock path for an unmodified host or low memory.
    gl = module / 'internal/gpu/gl'
    optimize_fragment_shader(gl / 'shader.glsl')
    patch_backend(gl / 'load_js.go', {
        'func glVertexAttribPointer(': '''var instances = js.Global().Get("yumeboxDrawInstances")

func drawInstances(buffer uint32, offset uintptr, stride int, x, y, w, h, count int32) bool {
	return instances.Type() == js.TypeFunction &&
		instances.Invoke(cur.v, object(buffer), offset, stride, x, y, w, h, count).Bool()
}

func glVertexAttribPointer(''',
    })
    pointers = '''		for i := range uint32(attributes) {
			glVertexAttribPointer(i, 4, glFloat, false, int32(gpu.InstanceSize), offset+uintptr(i)*16)
		}'''
    clip = 'in.Left, int32(s.Height)-in.Bottom, in.Right-in.Left, in.Bottom-in.Top'
    draw = f'glScissor({clip})\n\t\t\t\tglDrawArraysInstanced(glTriangleStrip, 0, 4, int32(bt.Count))'
    check = '''	if e := glGetError(); e != glNoError {
		return fmt.Errorf("gl: drawing failed (error %#x)", e)
	}'''
    patch_backend(gl / 'gl.go', {
        # MyGo joins small, dissimilar batches. Reuse the general shader
        # for these instead of synchronously linking a new combination on
        # the first scroll or hover. Keep specialized single-class programs.
        'cl := bt.Classes()\n\tif cl&(1<<gpu.ClassGeneral) == 0 && cl < 1<<gpu.NumClasses {':
            'cl := normalizeClasses(bt.Classes())\n'
            '\tif cl&(cl-1) == 0 && cl&(1<<gpu.ClassGeneral) == 0 && cl < 1<<gpu.NumClasses {',
        pointers: '',
        draw: f'if drawInstances(r.buf, offset, gpu.InstanceSize, {clip}, int32(bt.Count)) {{\n'
              '\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t\tglBindVertexArray(r.vao)\n' +
              indent(pointers, '\t\t') + '\n\t\t\t\t' + draw,
        # getError is a synchronous GPU round trip. Preserve the startup
        # checks, context-loss handling and periodic diagnostics.
        check: '\tif r.frame%120 == 1 {\n' + indent(check, '\t') + '\n\t}',
    })
    mod = work / 'dashboard.mod'
    shutil.copyfile(ROOT / 'go.mod', mod)
    shutil.copyfile(ROOT / 'go.sum', mod.with_suffix('.sum'))
    subprocess.run(['go', 'mod', 'edit', '-modfile=' + str(mod), '-replace=' + name + '=' + str(module)],
                   cwd=ROOT, check=True)
    return mod


def build(target):
    version = current()
    env = os.environ.copy()
    # Browser Fetch negotiates HTTP/2; the Go socket implementation is unused.
    env['GOFLAGS'] = (env.get('GOFLAGS', '') + ' -tags=yumebox_assets,nethttpomithttp2').strip()
    # MyGo's web target omits the native package metadata from the WASM binary.
    label = version_label(version)
    flags = f"-X 'github.com/YumeYucca/YumeBox/desktop/pages.buildVersion={label}'"
    env['MYGO_LDFLAGS'] = (env.get('MYGO_LDFLAGS', '') + ' ' + flags).strip()
    with tempfile.TemporaryDirectory(prefix='yb-web-') as work:
        mod = browser_module(Path(work))
        env['GOFLAGS'] += ' "-modfile=' + mod.as_posix() + '"'
        subprocess.run(['go', 'tool', 'mygo', 'build', '-platform', 'web', '-version', version['base']],
                       cwd=ROOT / target, env=env, check=True)
    package(ROOT / target / 'dist/web', standalone=target == 'webpage')
