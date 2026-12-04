import { useEffect, useRef } from 'preact/hooks';

/**
 * Dithered area chart (after grimcodes/dither-kit): the filled area is not a
 * smooth gradient but Bayer-ordered dot coverage whose density follows the
 * value, over a 2-ink palette, with a slow ±10% "breathing" of coverage.
 * Ordered Bayer keeps the animation loop flicker-free. Transparent
 * background, so it sits on any card.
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
type Tone = 'accent' | 'success' | 'danger' | 'muted';

const TONE_VAR: Record<Tone, string> = {
  accent: '--sph-accent',
  success: '--sph-success',
  danger: '--sph-text-error',
  muted: '--sph-text-muted',
};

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

const CELL = 3;

export function DitherChart({
  series,
  height = 48,
  label,
  className = '',
  breathe = true,
}: {
  series: { values: number[]; tone: Tone }[];
  height?: number;
  label?: string;
  className?: string;
  breathe?: boolean;
}) {
  const ref = useRef<HTMLCanvasElement>(null);
  const dataRef = useRef(series);
  dataRef.current = series;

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
    let inks: RGB[] = [];

    function readInks() {
      inks = dataRef.current.map((s) => cssColor(TONE_VAR[s.tone]));
    }

    function resize() {
      const rect = canvas.getBoundingClientRect();
      w = Math.max(2, Math.ceil(rect.width / CELL));
      h = Math.max(2, Math.ceil(rect.height / CELL));
      canvas.width = w;
      canvas.height = h;
      img = ctx.createImageData(w, h);
      readInks();
    }

    function render(t: number) {
      if (!img) return;
      const data = img.data;
      data.fill(0);
      const list = dataRef.current;
      if (!list.length || !inks.length) return;
      const maxV = Math.max(1, ...list.flatMap((s) => s.values));
      const breatheK = breathe ? 1 + 0.1 * Math.sin(t * 0.9) : 1;
      // Draw back series first so the front series wins overlaps.
      for (let si = list.length - 1; si >= 0; si--) {
        const s = list[si];
        if (s.values.length < 2) continue;
        const ink = inks[si] ?? inks[0];
        const n = s.values.length;
        for (let y = 0; y < h; y++) {
          for (let x = 0; x < w; x++) {
            const pos = (x / Math.max(1, w - 1)) * (n - 1);
            const i0 = Math.min(n - 1, Math.floor(pos));
            const i1 = Math.min(n - 1, i0 + 1);
            const frac = pos - i0;
            const v = s.values[i0] * (1 - frac) + s.values[i1] * frac;
            const vn = v / maxV;
            // y=0 is the top row; height fraction from the bottom:
            const fromBottom = 1 - y / Math.max(1, h - 1);
            if (fromBottom > vn) continue;
            // Inside the area: coverage rises with the value (halftone fill).
            const coverage = Math.min(1, (0.22 + 0.78 * vn) * breatheK);
            const th = BAYER8[(y & 7) * 8 + (x & 7)];
            if (coverage <= th) continue;
            const i = (y * w + x) * 4;
            data[i] = ink[0];
            data[i + 1] = ink[1];
            data[i + 2] = ink[2];
            data[i + 3] = 255;
          }
        }
      }
      ctx.putImageData(img, 0, 0);
      // Crisp 1px polyline on top of the dots, in the front ink.
      const front = list[0];
      if (front && front.values.length >= 2 && inks[0]) {
        ctx.strokeStyle = `rgb(${inks[0][0]},${inks[0][1]},${inks[0][2]})`;
        ctx.lineWidth = 1;
        ctx.beginPath();
        front.values.forEach((v, i) => {
          const x = (i / (front.values.length - 1)) * (w - 1);
          const y = (1 - v / maxV) * (h - 1);
          if (i === 0) ctx.moveTo(x, y);
          else ctx.lineTo(x, y);
        });
        ctx.stroke();
      }
    }

    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    function loop(now: number) {
      raf = requestAnimationFrame(loop);
      if (!visible || document.hidden) return;
      if (now - last < 80) return; // ~12fps breathing
      last = now;
      render(now / 1000);
    }

    resize();
    render(1.2);
    if (!reduced) raf = requestAnimationFrame(loop);

    const ro = new ResizeObserver(() => {
      resize();
      render(1.2);
    });
    ro.observe(canvas);
    const io = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
    });
    io.observe(canvas);
    const themeObserver = new MutationObserver(() => {
      readInks();
      render(1.2);
    });
    themeObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-sephiro-theme'],
    });
    return () => {
      cancelAnimationFrame(raf);
      ro.disconnect();
      io.disconnect();
      themeObserver.disconnect();
    };
  }, [breathe]);

  return (
    <canvas
      ref={ref}
      className={`dither-field ${className}`}
      style={{ height, width: '100%', display: 'block' }}
      role="img"
      aria-label={label}
    />
  );
}
