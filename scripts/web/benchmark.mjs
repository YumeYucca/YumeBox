// After python scripts/build.py openwrt, run node scripts/web/benchmark.mjs.
// Use --webpage after building webpage, then click Connect in the dashboard.
// For Chrome on a connected phone use adb reverse tcp:19642 tcp:19642.
// Open http://127.0.0.1:19642/?rows=1500&nodes=600&live=1 and inspect the console.
// Use live=steady for counter changes without reordering, omit live for
// identical snapshots, or set rules=5000 to exercise rule loading.
// draw=1 counts callbacks with WebGL draws separately. Callback CPU time
// excludes GPU execution and is not a measurement of display refresh rate.
// Set YUME_BENCH_PORT to compare two builds in separate origins.
// The test origin has no access to a router. No instrumentation ships in the APK.
import { createServer } from 'node:http'
import { readFileSync } from 'node:fs'

const site = process.argv.includes('--webpage')
  ? new URL('../../webpage/dist/web/', import.meta.url)
  : new URL('../../openwrt/dist/web/', import.meta.url)
const html = readFileSync(new URL('index.html', site), 'utf8')
const port = Number(process.env.YUME_BENCH_PORT ?? 19642)

function fixture() {
  const options = new URLSearchParams(location.search)
  const count = (key, fallback) => Math.max(0, Math.min(10000, Number(options.get(key) ?? fallback)))
  const steady = options.get('live') === 'steady'
  const live = steady || options.get('live') === '1'
  const rows = Array.from({length: count('rows', 1500)}, (_, i) => ({
    id: 'id-' + i, metadata: {
      host: live ? 'node-' + i + '.example.org' : 'example.org',
      network: 'tcp', type: 'Tun', destinationIP: '192.0.2.15',
      destinationPort: '443', sourceIP: '192.0.2.12', sourcePort: String(i + 5000),
      process: 'chrome', dnsMode: 'fake-ip', sourceGeoIP: null, destinationGeoIP: ['US'],
      sourceIPASN: '', destinationIPASN: 'AS123', processPath: 'Browser/chrome.exe', inboundName: 'DEFAULT-TUN'
    }, upload: 23456, download: 3456789, start: '2026-12-01T00:00:00Z',
    chains: ['JP 01', 'Proxy'], rule: 'DomainSuffix', rulePayload: 'example.org'
  }))
  // Prepare both samples before the app starts. No fixture serialization or
  // sorting on the main thread during a poll.
  const records = [JSON.stringify(rows)]
  if (live) {
    for (const [i, row] of rows.entries()) {
      row.download += steady ? 200000 : 1 + (i * 7919) % 200000
      row.upload += (i + 1) * 7
    }
    records.push(JSON.stringify(steady ? rows : rows.reverse()))
  }
  const rules = JSON.stringify({rules: Array.from({length: count('rules', 0)}, (_, index) => ({
    index, type: 'DomainSuffix', payload: 'site-' + index + '.example.org', proxy: 'Proxy',
    extra: {hitCount: index, missCount: 0, disabled: false}
  }))})
  const nodes = Array.from({length: count('nodes', 600)}, (_, i) => 'JP ' + String(i + 1).padStart(2, '0'))
  const proxies = Object.fromEntries(nodes.map(name => [name, {type: 'Shadowsocks'}]))
  proxies.Proxy = {type: 'Selector', all: [...nodes, 'DIRECT'], now: nodes[0] || 'DIRECT'}
  const proxyData = JSON.stringify({proxies})
  const original = window.fetch
  let polls = 0
  const sample = () => ({frames: [], draws: [], intervals: [], stalls: [], pollDelay: []})
  let stats = sample()
  window.fetch = async (url, init) => {
    const target = new URL(url, location.href)
    if (target.hostname === 'api.ip.sb') return new Response('{"ip":"8.8.8.8","asn":15169,"asn_organization":"Google LLC"}')
    let path
    if (target.origin === location.origin) {
      if (init?.method !== 'POST') return original(url, init)
      path = new URLSearchParams(new TextDecoder().decode(init.body)).get('path')?.split('?')[0]
    } else if (target.origin === 'http://127.0.0.1:9090') {
      path = target.pathname
    } else {
      throw Error('Unexpected remote request')
    }
    switch (path) {
      case '/connections': {
        const start = performance.now()
        // Timer latency includes scheduling, independent of frame CPU time.
        setTimeout(() => stats.pollDelay.push(performance.now() - start), 0)
        const data = records[polls % records.length]
        return new Response('{"connections":' + data + ',"downloadTotal":' + (++polls * 200000) + ',"uploadTotal":12345}')
      }
      case '/configs': return Response.json({mode: 'rule'})
      case '/proxies': return new Response(proxyData)
      case '/rules': return new Response(rules)
      case '/logs': return new Response('{"type":"info","payload":"Fixture log"}\n')
      case '/version': return Response.json({version: 'Fixture'})
      default: return Response.json({delay: 45})
    }
  }
  if (PerformanceObserver.supportedEntryTypes.includes('longtask')) {
    new PerformanceObserver(list => stats.stalls.push(...list.getEntries().map(t => Math.round(t.duration))))
      .observe({entryTypes: ['longtask']})
  }
  const raf = window.requestAnimationFrame
  let draws = 0
  if (options.get('draw') === '1' && window.WebGL2RenderingContext) {
    const gl = WebGL2RenderingContext.prototype
    const draw = gl.drawArraysInstanced
    gl.drawArraysInstanced = function(mode, first, count, instances) {
      draws++
      return draw.call(this, mode, first, count, instances)
    }
  }
  let first, previous
  window.requestAnimationFrame = fn => {
    // Only count intervals for frames requested inside another callback.
    // Time spent idle on a static dashboard does not indicate a dropped frame.
    const requestedFrom = previous
    return raf(t => {
      if (requestedFrom != null && t > requestedFrom) stats.intervals.push(t - requestedFrom)
      const before = draws
      const start = performance.now()
      previous = t
      try {
        fn(t)
      } finally {
        previous = undefined
        const elapsed = performance.now() - start
        stats.frames.push(elapsed)
        if (draws !== before) stats.draws.push(elapsed)
      }
      if (!first && document.querySelector('canvas')?.width > 300) first = performance.now()
    })
  }
  const percentile = (list, p) => list.length
    ? Math.round(list.sort((a,b) => a-b)[Math.ceil(list.length * p)-1] * 100) / 100 : null
  setInterval(() => {
    const canvas = document.querySelector('canvas')
    console.log('YumeBox benchmark', JSON.stringify({
      visible: !document.hidden, firstFrame: Math.round(first), polls,
      dpr: devicePixelRatio, width: canvas?.width, height: canvas?.height,
      callbacks: stats.frames.length, overBudget: stats.frames.filter(ms => ms > 1000 / 120).length,
      frameCPU50: percentile(stats.frames, .5), frameCPU95: percentile(stats.frames, .95),
      frameCPU99: percentile(stats.frames, .99), intervals: stats.intervals.length,
      drawFrames: stats.draws.length, drawCPU95: percentile(stats.draws, .95),
      drawOverBudget: stats.draws.filter(ms => ms > 1000 / 120).length,
      interval50: percentile(stats.intervals, .5), interval95: percentile(stats.intervals, .95),
      pollDelay50: percentile(stats.pollDelay, .5), pollDelay95: percentile(stats.pollDelay, .95),
      longTasks: stats.stalls, heap: performance.memory?.usedJSHeapSize
    }))
    stats = sample()
  }, 5000)
}

createServer((req, res) => {
  const {pathname} = new URL(req.url, 'http://127.0.0.1')
  res.setHeader('Content-Type', 'text/html; charset=utf-8')
  if (pathname === '/') return res.end(`<!doctype html>
    <meta name="viewport" content="width=device-width,initial-scale=1">
    <style>body{margin:0}iframe{border:none;width:100%;height:100dvh;display:block}</style>
    <script>window.L={env:{token:'mock'}}
    window.yumeboxRouter=async()=>({configured:true,running:true,writable:true,library:{Profiles:[]}})</script>
    <iframe></iframe><script>document.querySelector('iframe').src='/panel'+location.search</script>`)
  if (pathname === '/panel') {
    return res.end(html.replace('<head>', '<head><script>(' + fixture.toString() + ')()</script>'))
  }
  if (!/^\/(?:icon\.png|wasm_exec\.js|yumebox-(?:web|openwrt)\.[a-f0-9]+\.wasm|assets\/[a-f0-9]+\.(?:bin|webp))$/.test(pathname)) {
    res.writeHead(404)
    return res.end()
  }
  try {
    const file = readFileSync(new URL(pathname.slice(1), site))
    res.setHeader('Content-Type', pathname.endsWith('.js') ? 'text/javascript' : 'application/octet-stream')
    if (pathname.endsWith('.wasm') || pathname.startsWith('/assets/')) {
      res.setHeader('Cache-Control', 'max-age=86400, immutable')
    }
    res.end(file)
  } catch {
    res.writeHead(404)
    res.end()
  }
}).listen(port, '127.0.0.1', () => console.log('http://127.0.0.1:' + port + '/'))
