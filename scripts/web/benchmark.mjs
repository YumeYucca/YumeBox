// Run after python scripts/build.py openwrt with node scripts/web/benchmark.mjs.
// For Chrome on a connected phone use adb reverse tcp:19642 tcp:19642.
// Open http://127.0.0.1:19642/?rows=1500&nodes=600 and inspect the console.
// The test origin has no access to a router. No instrumentation ships in the APK.
import { createServer } from 'node:http'
import { readFileSync } from 'node:fs'

const site = new URL('../../openwrt/dist/web/', import.meta.url)
const html = readFileSync(new URL('index.html', site), 'utf8')

function fixture() {
  const options = new URLSearchParams(location.search)
  const count = (key, fallback) => Math.max(0, Math.min(10000, Number(options.get(key) ?? fallback)))
  const rows = Array.from({length: count('rows', 1500)}, (_, i) => ({
    id: 'id-' + i, metadata: {
      host: 'example.org', network: 'tcp', type: 'Tun', destinationIP: '192.0.2.15',
      destinationPort: '443', sourceIP: '192.0.2.12', sourcePort: String(i + 5000),
      process: 'chrome', dnsMode: 'fake-ip', sourceGeoIP: null, destinationGeoIP: ['US'],
      sourceIPASN: '', destinationIPASN: 'AS123', processPath: 'Browser/chrome.exe', inboundName: 'DEFAULT-TUN'
    }, upload: 23456, download: 3456789, start: '2026-12-01T00:00:00Z',
    chains: ['JP 01', 'Proxy'], rule: 'DomainSuffix', rulePayload: 'example.org'
  }))
  const records = JSON.stringify(rows)
  const nodes = Array.from({length: count('nodes', 600)}, (_, i) => 'JP ' + String(i + 1).padStart(2, '0'))
  const proxies = Object.fromEntries(nodes.map(name => [name, {type: 'Shadowsocks'}]))
  proxies.Proxy = {type: 'Selector', all: [...nodes, 'DIRECT'], now: nodes[0] || 'DIRECT'}
  const original = window.fetch
  let polls = 0
  let stats = {frames: [], stalls: [], pollDelay: []}
  window.fetch = async (url, init) => {
    const target = new URL(url, location.href)
    if (target.hostname === 'api64.ipify.org') return new Response('8.8.8.8')
    if (target.origin !== location.origin) throw Error('Unexpected remote request')
    if (init?.method !== 'POST') return original(url, init)
    const path = new URLSearchParams(new TextDecoder().decode(init.body)).get('path')?.split('?')[0]
    switch (path) {
      case '/connections': {
        const start = performance.now()
        // Time until the browser gets a turn, not total decoding duration.
        setTimeout(() => stats.pollDelay.push(performance.now() - start), 0)
        return new Response('{"connections":' + records + ',"downloadTotal":' + (++polls * 200000) + ',"uploadTotal":12345}')
      }
      case '/configs': return Response.json({mode: 'rule'})
      case '/proxies': return Response.json({proxies})
      case '/rules': return Response.json({rules: []})
      default: return Response.json({delay: 45})
    }
  }
  if (PerformanceObserver.supportedEntryTypes.includes('longtask')) {
    new PerformanceObserver(list => stats.stalls.push(...list.getEntries().map(t => Math.round(t.duration))))
      .observe({entryTypes: ['longtask']})
  }
  const raf = window.requestAnimationFrame
  let first
  window.requestAnimationFrame = fn => raf(t => {
    const start = performance.now()
    fn(t)
    if (!first && document.querySelector('canvas')?.width > 300) first = performance.now()
    stats.frames.push(performance.now() - start)
  })
  const percentile = (list, p) => Math.round(list.sort((a,b) => a-b)[Math.floor(list.length * p)] * 10) / 10
  setInterval(() => {
    const canvas = document.querySelector('canvas')
    console.log('YumeBox benchmark', JSON.stringify({
      visible: !document.hidden, firstFrame: Math.round(first), polls,
      dpr: devicePixelRatio, width: canvas?.width, height: canvas?.height,
      frameCPU95: percentile(stats.frames, .95), pollDelay50: percentile(stats.pollDelay, .5),
      longTasks: stats.stalls, heap: performance.memory?.usedJSHeapSize
    }))
    stats = {frames: [], stalls: [], pollDelay: []}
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
  if (!/^\/(?:icon\.png|wasm_exec\.js|yumebox-openwrt\.[a-f0-9]+\.wasm|assets\/[a-f0-9]+\.(?:bin|webp))$/.test(pathname)) {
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
}).listen(19642, '127.0.0.1', () => console.log('http://127.0.0.1:19642/'))
