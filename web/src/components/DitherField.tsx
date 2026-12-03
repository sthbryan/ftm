import { useEffect, useRef } from 'preact/hooks';

/**
 * Ordered-dither ambient field.
 *
 * A few soft "orbs" of theme ink (accent, success) drift on slow Lissajous
 * paths over the app background; every pixel is snapped through an 8x8 Bayer
 * matrix into a handful of flat inks, so the gradient reads as a classic
 * 1-bit halftone instead of a smooth blur. The orbs live mostly at the
 * edges, which keeps a quiet zone in the middle for text. One low-res
 * canvas (4px cells, upscaled pixelated) keeps the cost tiny, and the loop
 * pauses off-screen, in hidden tabs and under prefers-reduced-motion.
 */

// 8x8 Bayer ordered-dither matrix, normalized to 0..1.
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

const CELL = 5; // device px per dither cell
const MAX_COVERAGE = 0.4; // share of dots inked at the core of an orb
const INK_DARK = 0.45; // how far an inked dot goes toward its ink on dark themes
const INK_LIGHT = 0.24; // same, on light themes where dots read louder

type RGB = [number, number, number];

function cssColor(name: string): RGB {
  const raw = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  const el = document.createElement('div');
  el.style.color = raw;
  document.body.appendChild(el);
  const resolved = getComputedStyle(el).color;
  el.remove();
  const m = resolved.match(/\d+(\.\d+)?/g);
  if (!m) return [0, 0, 0];
  return [Number(m[0]), Number(m[1]), Number(m[2])];
}

function mix(a: RGB, b: RGB, t: number): RGB {
  return [
    a[0] + (b[0] - a[0]) * t,
    a[1] + (b[1] - a[1]) * t,
    a[2] + (b[2] - a[2]) * t,
  ];
}

interface Orb {
  ink: RGB;
  weight: number;
  bx: number; // base position, fractions of width/height
  by: number;
  r: number; // radius, fraction of max(w, h)
  ax: number; // lissajous amplitudes
  ay: number;
  sx: number; // speeds
  sy: number;
  px: number; // phases
  py: number;
}

export function DitherField({
  className = '',
  strength = 1,
  horizon = 0.62,
  layout = 'band',
}: {
  className?: string;
  strength?: number;
  /* Fraction of the height where the field has fully faded out. */
  horizon?: number;
  /* 'band' spreads ink across a wide strip; 'hero' centres it on a mark. */
  layout?: 'band' | 'hero';
}) {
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
    let visible = true;
    let w = 0;
    let h = 0;
    let img: ImageData | null = null;
    let orbs: Orb[] = [];

    function readPalette() {
      const bg = cssColor('--sph-bg');
      const accent = cssColor('--sph-accent');
      const success = cssColor('--sph-success');
      const warning = cssColor('--sph-warning');
      // Ink on paper reads louder than ink on graphite: hold light themes back.
      const lum = (0.2126 * bg[0] + 0.7152 * bg[1] + 0.0722 * bg[2]) / 255;
      const lift = lum > 0.5 ? 0.45 : 1;
      orbs = layout === 'hero'
        ? [
            { ink: accent, weight: 0.7 * strength * lift, bx: 0.5, by: 0.34, r: 0.3, ax: 0.04, ay: 0.12, sx: 0.11, sy: 0.083, px: 0.4, py: 1.2 },
            { ink: warning, weight: 0.42 * strength * lift, bx: 0.34, by: 0.22, r: 0.24, ax: 0.05, ay: 0.1, sx: 0.089, sy: 0.104, px: 2.6, py: 0.2 },
            { ink: success, weight: 0.3 * strength * lift, bx: 0.67, by: 0.28, r: 0.22, ax: 0.05, ay: 0.12, sx: 0.13, sy: 0.097, px: 4.1, py: 3.3 },
          ]
        : [
            { ink: accent, weight: 0.62 * strength * lift, bx: 0.95, by: 0.4, r: 0.42, ax: 0.04, ay: 0.28, sx: 0.11, sy: 0.083, px: 0.4, py: 1.2 },
            { ink: success, weight: 0.42 * strength * lift, bx: 0.18, by: 0.6, r: 0.34, ax: 0.05, ay: 0.3, sx: 0.089, sy: 0.104, px: 2.6, py: 0.2 },
            { ink: warning, weight: 0.18 * strength * lift, bx: 0.58, by: 0.3, r: 0.3, ax: 0.04, ay: 0.26, sx: 0.13, sy: 0.097, px: 4.1, py: 3.3 },
          ];
      return bg;
    }

    let bg = readPalette();
    let inkStrength = INK_DARK;
    inkStrength = (0.2126 * bg[0] + 0.7152 * bg[1] + 0.0722 * bg[2]) / 255 > 0.5 ? INK_LIGHT : INK_DARK;

    function resize() {
      const rect = canvas.getBoundingClientRect();
      w = Math.max(2, Math.ceil(rect.width / CELL));
      h = Math.max(2, Math.ceil(rect.height / CELL));
      canvas.width = w;
      canvas.height = h;
      img = ctx.createImageData(w, h);
    }

    function render(t: number) {
      if (!img || !orbs.length) return;
      const data = img.data;
      const maxDim = Math.max(w, h);
      // Orb positions for this frame.
      const pos = orbs.map((o) => ({
        x: (o.bx + o.ax * Math.sin(t * o.sx + o.px)) * w,
        y: (o.by + o.ay * Math.cos(t * o.sy + o.py)) * h,
        r: o.r * maxDim,
        ink: o.ink,
        weight: o.weight,
      }));

      // One ink per pixel (the strongest orb), dithered as dot coverage, so
      // the result stays two-tone print instead of per-channel colour noise.
      const base = mix(bg, [0, 0, 0], 0);
      // Optional horizon: dense at the top, gone further down.
      const horizonPx = horizon > 0 ? h * horizon : Infinity;
      for (let y = 0; y < h; y++) {
        const rowFade = Math.max(0, 1 - y / horizonPx);
        if (rowFade <= 0) {
          for (let x = 0; x < w; x++) {
            const i = (y * w + x) * 4;
            data[i] = base[0];
            data[i + 1] = base[1];
            data[i + 2] = base[2];
            data[i + 3] = 255;
          }
          continue;
        }
        for (let x = 0; x < w; x++) {
          let tone = 0;
          let ink = base;
          for (const o of pos) {
            const dx = (x - o.x) / o.r;
            const dy = (y - o.y) / o.r;
            const d2 = dx * dx + dy * dy;
            if (d2 >= 1) continue;
            const fall = Math.pow(1 - d2, 1.7) * o.weight;
            if (fall > tone) {
              tone = fall;
              ink = o.ink;
            }
          }

          const i = (y * w + x) * 4;
          if (tone <= 0.002) {
            data[i] = base[0];
            data[i + 1] = base[1];
            data[i + 2] = base[2];
            data[i + 3] = 255;
            continue;
          }

          const coverage = Math.min(1, tone * Math.pow(rowFade, 1.15)) * MAX_COVERAGE;
          const th = BAYER8[(y & 7) * 8 + (x & 7)];
          const c = coverage > th ? mix(base, ink, inkStrength) : base;
          data[i] = c[0];
          data[i + 1] = c[1];
          data[i + 2] = c[2];
          data[i + 3] = 255;
        }
      }
      ctx.putImageData(img, 0, 0);
    }

    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    function loop(now: number) {
      raf = requestAnimationFrame(loop);
      if (!visible || document.hidden) return;
      if (now - last < 42) return; // ~24fps is plenty for a slow drift
      last = now;
      render(now / 1000);
    }

    resize();
    render(3); // paint once up front: rAF is throttled in hidden tabs
    if (!reduced) raf = requestAnimationFrame(loop);

    const ro = new ResizeObserver(() => {
      resize();
      render(3);
    });
    ro.observe(canvas);

    const io = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
    });
    io.observe(canvas);

    const themeObserver = new MutationObserver(() => {
      bg = readPalette();
      inkStrength =
        (0.2126 * bg[0] + 0.7152 * bg[1] + 0.0722 * bg[2]) / 255 > 0.5 ? INK_LIGHT : INK_DARK;
      render(3);
    });
    themeObserver.observe(document.documentElement, { attributes: true, attributeFilter: ['data-sephiro-theme'] });

    return () => {
      cancelAnimationFrame(raf);
      ro.disconnect();
      io.disconnect();
      themeObserver.disconnect();
    };
  }, [strength, horizon, layout]);

  return <canvas ref={ref} className={`dither-field ${className}`} aria-hidden="true" />;
}
