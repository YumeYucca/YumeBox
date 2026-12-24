/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
export const ParticleMorph = () => {
  const hostRef = useRef(null);
  const canvasRef = useRef(null);
  const [mode, setMode] = useState('off');

  useEffect(() => {
    const desktop = window.matchMedia('(min-width: 961px)');
    const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
    const update = () => setMode(!desktop.matches ? 'off' : motion.matches ? 'still' : 'animate');
    update();
    desktop.addEventListener('change', update);
    motion.addEventListener('change', update);
    return () => {
      desktop.removeEventListener('change', update);
      motion.removeEventListener('change', update);
    };
  }, []);

  useEffect(() => {
    if (mode === 'off') return;
    const host = hostRef.current;
    const canvas = canvasRef.current;
    const SHAPES = ['cat', 'prompt'];

    const HOLD = 3.4; // seconds a shape holds
    const MORPH = 2.0; // seconds a morph takes
    const COLORS = ['#86dbff', '#ffbea4', '#c4a2ff', '#ffd290', '#5676b8'];

    const ctx = canvas.getContext('2d');
    if (!ctx) return;
    const reduced = mode === 'still';

    let w = 0;
    let h = 0;
    let dpr = 1;
    const resize = () => {
      const r = host.getBoundingClientRect();
      w = r.width;
      h = r.height;
      dpr = Math.min(window.devicePixelRatio || 1, 2);
      canvas.width = Math.round(w * dpr);
      canvas.height = Math.round(h * dpr);
    };
    resize();

    const N = Math.round(Math.min(2600, Math.max(1200, (w * h) / 138)));
    const rand = mulberry32(7);
    const color = new Uint8Array(N);
    const phase = new Float32Array(N);
    const delay = new Float32Array(N);
    for (let i = 0; i < N; i++) {
      const r = rand();
      color[i] = r < 0.07 ? 1 : r < 0.12 ? 2 : 0;
      phase[i] = rand() * Math.PI * 2;
      delay[i] = rand();
    }

    const sprites = COLORS.map(glowSprite);
    const targets = new Map();
    // Until the icon loads, the cat is a scattered haze; until the font
    // loads, so is the prompt.
    const haze = buildHaze(N, rand);
    targets.set('cat', haze);
    targets.set('prompt', haze);
    // Each shape's colors: the cat's own once loaded, else each point's.
    const tints = new Map();
    const tintOf = (s) => tints.get(s) ?? color;

    const pos = new Float32Array(N * 3);
    const from = new Float32Array(N * 3);
    pos.set(haze);
    const ox = new Float32Array(N);
    const oy = new Float32Array(N);

    let index = 0;
    let to = haze;
    let fromTint = color;
    let toTint = color;
    let morphing = false;
    let stageStart = 0;
    let spin = 0; // completed spins, in turns
    let now = 0;
    let wobble = 0.3; // how far the cloud sways, eased per shape

    const next = () => {
      index = (index + 1) % SHAPES.length;
      from.set(pos);
      fromTint = toTint;
      to = targets.get(SHAPES[index]);
      toTint = tintOf(SHAPES[index]);
      morphing = true;
      stageStart = now;
    };

    const mouse = { x: -1e4, y: -1e4 };
    const onMove = (e) => {
      if (e.pointerType === 'touch') return;
      const r = canvas.getBoundingClientRect();
      mouse.x = e.clientX - r.left;
      mouse.y = e.clientY - r.top;
    };
    const onLeave = () => {
      mouse.x = mouse.y = -1e4;
    };
    const onClick = () => {
      if (!reduced && !morphing) next();
    };
    canvas.addEventListener('pointermove', onMove);
    canvas.addEventListener('pointerleave', onLeave);
    canvas.addEventListener('click', onClick);

    const draw = (t) => {
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, w, h);
      ctx.globalCompositeOperation = 'lighter';

      const elapsed = t - stageStart;
      let progress = 0;
      if (morphing) {
        progress = Math.min(1, elapsed / MORPH);
        if (progress >= 1) {
          morphing = false;
          stageStart = t;
          spin += 1;
          pos.set(to);
        }
      } else if (!reduced && elapsed > HOLD && tints.has('cat')) {
        next();
      }

      const turn = morphing ? easeInOut(progress) : 0;
      wobble += (0.16 - wobble) * 0.04;
      const rotY = (spin + turn) * Math.PI * 2 + 0.55 * wobble * Math.sin(t * 0.42);
      const rotX = (0.18 + 0.22 * Math.sin(t * 0.31)) * wobble;
      const cy = Math.cos(rotY);
      const sy = Math.sin(rotY);
      const cx = Math.cos(rotX);
      const sx = Math.sin(rotX);
      const S = Math.min(w, h) * 0.34;
      const fov = 3.4;
      const midX = w / 2;
      const midY = h / 2;
      const R = 90;

      for (let i = 0; i < N; i++) {
        const k = i * 3;
        let x;
        let y;
        let z;
        let tint = toTint[i];
        if (morphing) {
          // Each point leaves on its own beat, bursts out and swirls in.
          const local = clamp01((progress - delay[i] * 0.35) / 0.65);
          const e = easeInOut(local);
          const burst = Math.sin(Math.PI * e);
          if (e < 0.5) tint = fromTint[i];
          x = from[k] + (to[k] - from[k]) * e;
          y = from[k + 1] + (to[k + 1] - from[k + 1]) * e;
          z = from[k + 2] + (to[k + 2] - from[k + 2]) * e;
          const len = Math.hypot(x, y, z) || 1;
          const push = burst * (0.45 + 0.5 * delay[i]);
          x += (x / len) * push;
          y += (y / len) * push;
          z += (z / len) * push;
          const a = burst * (1.2 + delay[i]);
          const ca = Math.cos(a);
          const sa = Math.sin(a);
          const nx = x * ca - z * sa;
          z = x * sa + z * ca;
          x = nx;
          pos[k] = x;
          pos[k + 1] = y;
          pos[k + 2] = z;
        } else {
          x = to[k];
          y = to[k + 1];
          z = to[k + 2];
        }
        // Breathing.
        const b = 0.014 * Math.sin(t * 1.4 + phase[i]);
        x += b;
        y += 0.014 * Math.cos(t * 1.1 + phase[i]);

        // Rotate: around Y, then X.
        const x1 = x * cy - z * sy;
        const z1 = x * sy + z * cy;
        const y2 = y * cx - z1 * sx;
        const z2 = y * sx + z1 * cx;

        const scale = fov / (fov + z2);
        let px = midX + x1 * S * scale;
        let py = midY + y2 * S * scale;

        const dx = px - mouse.x;
        const dy = py - mouse.y;
        const d2 = dx * dx + dy * dy;
        if (d2 < R * R) {
          const d = Math.sqrt(d2) || 1;
          const f = (1 - d / R) * 5;
          ox[i] += (dx / d) * f;
          oy[i] += (dy / d) * f;
        }
        ox[i] *= 0.9;
        oy[i] *= 0.9;
        px += ox[i];
        py += oy[i];

        const depth = clamp01((z2 + 1.4) / 2.8);
        ctx.globalAlpha = 0.25 + 0.75 * (1 - depth);
        const size = (tint === 1 ? 7 : tint === 4 ? 4.5 : 5.4) * scale * scale;
        ctx.drawImage(sprites[tint], px - size / 2, py - size / 2, size, size);
      }
      ctx.globalAlpha = 1;
      ctx.globalCompositeOperation = 'source-over';
    };

    let raf = 0;
    let running = false;
    let last = performance.now();
    const loop = (ms) => {
      now += Math.min(0.05, (ms - last) / 1000);
      last = ms;
      draw(now);
      raf = requestAnimationFrame(loop);
    };
    const start = () => {
      if (running || reduced) return;
      running = true;
      last = performance.now();
      raf = requestAnimationFrame(loop);
    };
    const stop = () => {
      running = false;
      cancelAnimationFrame(raf);
    };

    // Only animate while it shows.
    let visible = true;
    const io = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
      visible && !document.hidden ? start() : stop();
    });
    io.observe(host);
    const onVisibility = () => (visible && !document.hidden ? start() : stop());
    document.addEventListener('visibilitychange', onVisibility);
    const ro = new ResizeObserver(() => {
      resize();
      if (!running) draw(now);
    });
    ro.observe(host);

    if (!reduced) {
      document.fonts
        .load('800 180px "YB Geist Mono"')
        .catch(() => {})
        .then(() => {
          const prompt = buildPrompt(N, rand);
          targets.set('prompt', prompt);
          if (SHAPES[index] === 'prompt') {
            from.set(pos);
            to = prompt;
            morphing = true;
            stageStart = now;
          }
        });
    }

    const icon = new Image();
    icon.onload = () => {
      const cat = buildCat(icon, N, rand);
      if (!cat) return;
      targets.set('cat', cat.points);
      tints.set('cat', cat.tints);
      if (reduced) {
        // Without motion, the cat stands still.
        pos.set(cat.points);
        to = cat.points;
        toTint = cat.tints;
        morphing = false;
        draw(0);
        return;
      }
      if (SHAPES[index] === 'cat') {
        to = cat.points;
        toTint = cat.tints;
        if (!morphing) {
          from.set(pos);
          fromTint = color;
          morphing = true;
          stageStart = now;
        }
      }
    };
    icon.crossOrigin = 'anonymous';
    icon.src = '/images/brand/yumebox.png';

    draw(0);
    start();

    return () => {
      icon.onload = null;
      stop();
      io.disconnect();
      ro.disconnect();
      document.removeEventListener('visibilitychange', onVisibility);
      canvas.removeEventListener('pointermove', onMove);
      canvas.removeEventListener('pointerleave', onLeave);
      canvas.removeEventListener('click', onClick);
    };

    // ---------- Shapes, each about a unit in radius ----------

    // A haze of points scattered through a ball, which the cat gathers from.
    function buildHaze(n, rand) {
      const out = new Float32Array(n * 3);
      for (let i = 0; i < n; i++) {
        // Uniform in a ball: a random direction, a radius by the cube root.
        const u = rand() * 2 - 1;
        const a = rand() * Math.PI * 2;
        const r = 1.5 * Math.cbrt(rand());
        const q = Math.sqrt(1 - u * u);
        out[i * 3] = r * q * Math.cos(a);
        out[i * 3 + 1] = r * u;
        out[i * 3 + 2] = r * q * Math.sin(a);
      }
      return out;
    }

    // The prompt, ">_", sampled from type drawn off screen.
    function buildPrompt(n, rand) {
      const W = 420;
      const H = 240;
      const c = document.createElement('canvas');
      c.width = W;
      c.height = H;
      const g = c.getContext('2d');
      g.fillStyle = '#fff';
      g.textAlign = 'center';
      g.textBaseline = 'middle';
      g.font = '800 200px "YB Geist Mono", ui-monospace, monospace';
      g.fillText('>_', W / 2, H / 2 + 6);
      const data = g.getImageData(0, 0, W, H).data;
      const pts = [];
      for (let y = 0; y < H; y += 2) {
        for (let x = 0; x < W; x += 2) {
          if (data[(y * W + x) * 4 + 3] > 140) pts.push(x, y);
        }
      }
      const out = new Float32Array(n * 3);
      const count = pts.length / 2;
      for (let i = 0; i < n; i++) {
        const j = Math.floor(rand() * count) * 2;
        out[i * 3] = ((pts[j] - W / 2) / (W / 2)) * 1.2 + (rand() - 0.5) * 0.01;
        out[i * 3 + 1] = ((pts[j + 1] - H / 2) / (W / 2)) * 1.2;
        out[i * 3 + 2] = (rand() - 0.5) * 0.22;
      }
      return out;
    }

    // Sample the light mark inside the YumeBox icon, keeping its dark facial details.
    function buildCat(img, n, rand) {
      const size = 256;
      const c = document.createElement('canvas');
      c.width = c.height = size;
      const g = c.getContext('2d', { willReadFrequently: true });
      if (!g) return null;
      g.drawImage(img, 0, 0, size, size);
      const x0 = Math.round(size * 0.18);
      const y0 = Math.round(size * 0.15);
      const cw = Math.round(size * 0.72);
      const ch = Math.round(size * 0.72);
      const data = g.getImageData(x0, y0, cw, ch).data;

      const kind = new Uint8Array(cw * ch);
      for (let i = 0; i < cw * ch; i++) {
        const r = data[i * 4];
        const gr = data[i * 4 + 1];
        const b = data[i * 4 + 2];
        const a = data[i * 4 + 3];
        if (a < 200 || 0.299 * r + 0.587 * gr + 0.114 * b < 110) continue;
        // The two stars above the tail.
        kind[i] = i % cw > cw * 0.74 && i / cw < ch * 0.30 ? 3 : 1;
      }
      // A dark pixel next to a light one is a line: the outline, an eye's rim,
      // the mouth.
      const lit = (x, y) => x >= 0 && y >= 0 && x < cw && y < ch && kind[y * cw + x] !== 0;
      const pts = [];
      const tint = [];
      const add = (x, y, t, times) => {
        for (let k = 0; k < times; k++) {
          pts.push(x, y);
          tint.push(t);
        }
      };
      for (let y = 0; y < ch; y++) {
        for (let x = 0; x < cw; x++) {
          const k = kind[y * cw + x];
          if (k === 0) {
            if (lit(x - 1, y) || lit(x + 1, y) || lit(x, y - 1) || lit(x, y + 1) || lit(x - 2, y) || lit(x + 2, y) || lit(x, y - 2) || lit(x, y + 2)) {
              const star = x > cw * 0.74 && y < ch * 0.30;
              const edge = y / ch + 0.45 * x / cw > 0.92 ? 2 : 0;
              add(x, y, star ? 3 : edge, 6);
            }
          } else if (k === 1) {
            if ((x + y) % 3 === 0) add(x, y, 4, 1);
          } else {
            add(x, y, 3, 3);
          }
        }
      }
      if (pts.length === 0) return null;

      const half = Math.max(cw, ch) / 2;
      const points = new Float32Array(n * 3);
      const tints = new Uint8Array(n);
      const count = tint.length;
      for (let i = 0; i < n; i++) {
        const j = Math.floor(rand() * count);
        const x = ((pts[j * 2] - cw / 2) / half) * 1.4;
        const y = ((pts[j * 2 + 1] - ch / 2) / half) * 1.4;
        points[i * 3] = x;
        points[i * 3 + 1] = y;
        points[i * 3 + 2] = -0.3 * Math.sqrt(Math.max(0, 1 - (x * x + y * y) / 2)) + (rand() - 0.5) * 0.02;
        tints[i] = tint[j];
      }
      return { points, tints };
    }

    // ---------- Helpers ----------

    function glowSprite(color) {
      const size = 64;
      const c = document.createElement('canvas');
      c.width = c.height = size;
      const g = c.getContext('2d');
      const grad = g.createRadialGradient(size / 2, size / 2, 0, size / 2, size / 2, size / 2);
      grad.addColorStop(0, '#ffffff');
      grad.addColorStop(0.18, color);
      grad.addColorStop(0.45, color + '55');
      grad.addColorStop(1, color + '00');
      g.fillStyle = grad;
      g.fillRect(0, 0, size, size);
      return c;
    }

    function easeInOut(t) {
      return t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2;
    }

    function clamp01(t) {
      return t < 0 ? 0 : t > 1 ? 1 : t;
    }

    // A small seeded random, so the cloud is the same on every load.
    function mulberry32(seed) {
      return () => {
        seed |= 0;
        seed = (seed + 0x6d2b79f5) | 0;
        let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
        t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
      };
    }
  }, [mode]);

  if (mode === 'off') return null;
  return (
    <div className="morph" ref={hostRef} aria-hidden="true">
      <canvas ref={canvasRef} />
    </div>
  );
};
