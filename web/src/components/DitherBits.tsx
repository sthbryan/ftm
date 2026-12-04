import { useEffect, useRef } from 'preact/hooks';

/**
 * Small dither primitives that paint one pattern each on a tiny canvas:
 * - DitherSwatch: a live mini-preview of a theme (bg + surface orb + accent
 *   dots, Bayer-ordered). Used by ThemeGrid so every theme sells itself.
 * - DitherSpinner: a rotating ring of halftone dots (loading states).
 * - DitherPulse: a pulsing halftone QR-ish silhouette (idle states).
 */

const BAYER8 = [
  0, 48, 12, 60, 3, 51, 15, 63,
  32, 16, 44, 28, 35, 19, 47, 31,
  8, 56, 4, 52, 11, 59, 7, 55,
  40, 24, 36, 20, 43, 27, 39, 23,
  2, 50, 14, 62, 1, 49, 13, 61,
  34, 18, 46, 30, 33, 17, 45, 29,
  10, 58, 6, 54, 9, 57, 5, 53,
  42, 26, 38, 22, 41, 25, 37, 21,
].map((v) => (v + 0.5) / 64);

type RGB = [number, number, number];

function hex(h: string): RGB {
  const c = h.replace('#', '');
  const full = c.length === 3 ? c.split('').map((ch) => ch + ch).join('') : c;
  const n = parseInt(full, 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function mix(a: RGB, b: RGB, t: number): RGB {
  return [a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t];
}

export function DitherSwatch({
  bg,
  surface,
  accent,
  className = '',
}: {
  bg: string;
  surface: string;
  accent: string;
  className?: string;
}) {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const ctx2d = el.getContext('2d');
    if (!ctx2d) return;
    const canvas: HTMLCanvasElement = el;
    const ctx: CanvasRenderingContext2D = ctx2d;
    const rect = el.getBoundingClientRect();
    const CELL = 3;
    const w = Math.max(2, Math.ceil(rect.width / CELL));
    const h = Math.max(2, Math.ceil(rect.height / CELL));
    canvas.width = w;
    canvas.height = h;
    const img = ctx.createImageData(w, h);
    const bgC = hex(bg);
    const surfC = hex(surface);
    const accC = hex(accent);
    const maxDim = Math.max(w, h);
    const cx = w * 0.72;
    const cy = h * 0.42;
    const r = maxDim * 0.55;
    for (let y = 0; y < h; y++) {
      for (let x = 0; x < w; x++) {
        const d = Math.hypot(x - cx, y - cy) / r;
        const tone = Math.max(0, Math.pow(1 - Math.min(1, d), 1.6));
        const i = (y * w + x) * 4;
        let c = bgC;
        if (tone > 0.02) {
          const cov = tone * 0.85;
          const th = BAYER8[(y & 7) * 8 + (x & 7)];
          c = cov > th ? mix(bgC, x > cx ? accC : surfC, 0.85) : bgC;
        }
        img.data[i] = c[0];
        img.data[i + 1] = c[1];
        img.data[i + 2] = c[2];
        img.data[i + 3] = 255;
      }
    }
    ctx.putImageData(img, 0, 0);
  }, [bg, surface, accent]);

  return <canvas ref={ref} className={`dither-field ${className}`} aria-hidden="true" />;
}

export function DitherSpinner({ size = 36, className = '' }: { size?: number; className?: string }) {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const ctx2d = el.getContext('2d');
    if (!ctx2d) return;
    const canvas: HTMLCanvasElement = el;
    const ctx: CanvasRenderingContext2D = ctx2d;
    const CELL = 2;
    const w = Math.ceil(size / CELL);
    const h = w;
    canvas.width = w;
    canvas.height = h;
    let raf = 0;
    let last = 0;
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    function ink(): RGB {
      const raw = getComputedStyle(document.documentElement).getPropertyValue('--sph-accent').trim();
      const probe = document.createElement('div');
      probe.style.color = raw;
      document.body.appendChild(probe);
      const resolved = getComputedStyle(probe).color;
      probe.remove();
      const m = resolved.match(/\d+(\.\d+)?/g);
      return m ? [Number(m[0]), Number(m[1]), Number(m[2])] : [255, 255, 255];
    }
    let inkC = ink();

    function render(t: number) {
      ctx.clearRect(0, 0, w, h);
      const cx = w / 2;
      const cy = h / 2;
      const rad = Math.min(cx, cy) - 1.5;
      for (let i = 0; i < 16; i++) {
        const a = t * 1.4 + (i / 16) * Math.PI * 2;
        const x = cx + Math.cos(a) * rad;
        const y = cy + Math.sin(a) * rad;
        const head = ((i / 16 + t * 0.22) % 1 + 1) % 1;
        const alpha = 0.15 + 0.85 * head;
        ctx.fillStyle = `rgba(${inkC[0]},${inkC[1]},${inkC[2]},${alpha})`;
        ctx.fillRect(Math.round(x), Math.round(y), 1, 1);
      }
    }

    render(0);
    if (!reduced) {
      const loop = (now: number) => {
        raf = requestAnimationFrame(loop);
        if (document.hidden || now - last < 66) return;
        last = now;
        render(now / 1000);
      };
      raf = requestAnimationFrame(loop);
    }
    const mo = new MutationObserver(() => {
      inkC = ink();
      render(0);
    });
    mo.observe(document.documentElement, { attributes: true, attributeFilter: ['data-sephiro-theme'] });
    return () => {
      cancelAnimationFrame(raf);
      mo.disconnect();
    };
  }, [size]);

  return (
    <canvas
      ref={ref}
      className={`dither-field ${className}`}
      style={{ width: size, height: size }}
      aria-hidden="true"
    />
  );
}

export function DitherPulse({ className = '' }: { className?: string }) {
  const ref = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    const ctx2d = el.getContext('2d');
    if (!ctx2d) return;
    const canvas: HTMLCanvasElement = el;
    const ctx: CanvasRenderingContext2D = ctx2d;
    let raf = 0;
    let last = 0;
    let w = 0;
    let h = 0;
    let img: ImageData | null = null;

    function ink(): RGB {
      const raw = getComputedStyle(document.documentElement).getPropertyValue('--sph-accent').trim();
      const probe = document.createElement('div');
      probe.style.color = raw;
      document.body.appendChild(probe);
      const resolved = getComputedStyle(probe).color;
      probe.remove();
      const m = resolved.match(/\d+(\.\d+)?/g);
      return m ? [Number(m[0]), Number(m[1]), Number(m[2])] : [255, 255, 255];
    }
    // Cached: a DOM probe per frame was pure waste.
    let inkC = ink();

    function resize() {
      const rect = canvas.getBoundingClientRect();
      w = Math.max(2, Math.ceil(rect.width / 4));
      h = Math.max(2, Math.ceil(rect.height / 4));
      canvas.width = w;
      canvas.height = h;
      img = ctx.createImageData(w, h);
    }

    // A blocky QR-ish silhouette: three finder squares + scattered modules,
    // inked by Bayer coverage that pulses gently (halftone QR, Turbo-style).
    function render(t: number) {
      if (!img) return;
      const data = img.data;
      data.fill(0);
      const pulse = 0.75 + 0.25 * Math.sin(t * 1.6);
      const finder = (fx: number, fy: number) => {
        const dx = Math.abs(((Math.floor(fx) % 7) + 7) % 7 - 3);
        const dy = Math.abs(((Math.floor(fy) % 7) + 7) % 7 - 3);
        return dx <= 3 && dy <= 3 && (dx === 3 || dy === 3 || (dx <= 1 && dy <= 1));
      };
      for (let y = 0; y < h; y++) {
        for (let x = 0; x < w; x++) {
          const inFinder =
            finder(x, y) ||
            finder(x - (w - 7), y) ||
            finder(x, y - (h - 7));
          const module = Math.sin(x * 12.9898 + y * 78.233) * 43758.5453;
          const rnd = module - Math.floor(module);
          const on = inFinder || rnd > 0.55;
          if (!on) continue;
          const cov = (inFinder ? 0.9 : 0.55) * pulse;
          const th = BAYER8[(y & 7) * 8 + (x & 7)];
          if (cov <= th) continue;
          const i = (y * w + x) * 4;
          data[i] = inkC[0];
          data[i + 1] = inkC[1];
          data[i + 2] = inkC[2];
          data[i + 3] = 255;
        }
      }
      ctx.putImageData(img, 0, 0);
    }

    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    resize();
    render(0.8);
    if (!reduced) {
      const loop = (now: number) => {
        raf = requestAnimationFrame(loop);
        if (document.hidden || now - last < 90) return;
        last = now;
        render(now / 1000);
      };
      raf = requestAnimationFrame(loop);
    }
    const ro = new ResizeObserver(() => {
      resize();
      render(0.8);
    });
    ro.observe(canvas);
    const mo = new MutationObserver(() => {
      inkC = ink();
      render(0.8);
    });
    mo.observe(document.documentElement, { attributes: true, attributeFilter: ['data-sephiro-theme'] });
    return () => {
      cancelAnimationFrame(raf);
      ro.disconnect();
      mo.disconnect();
    };
  }, []);

  return <canvas ref={ref} className={`dither-field ${className}`} aria-hidden="true" />;
}
