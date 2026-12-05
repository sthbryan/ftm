import { useEffect, useRef } from 'preact/hooks';

/**
 * Ordered-dither texture for the round table.
 *
 * Two static modes, drawn through an 8x8 Bayer matrix on a low-res canvas
 * upscaled with pixelated rendering:
 * - `halo`: a narrow ring of accent ink hugging the table's rim, fading both
 *   ways, so the table sits in a halftone glow instead of floating on black.
 * - `felt`: a faint grain inside the table top, like the cloth of a real
 *   gaming table.
 *
 * It is not decoration for its own sake: it carries state and stays round.
 * - The table is a circle inside a square canvas, so every pixel fades to
 *   nothing before the canvas edge and the pointer is tested against the
 *   circle, never the bounding box: no square can ever show.
 * - While `active` (the panel is answering) the halo breathes slowly, in
 *   step with a living session; when the connection drops it dims to a
 *   third, so the table's glow agrees with the frozen clock.
 * - The felt reacts to the cursor: a ripple of ink travels out from the
 *   pointer, like touching the cloth. The halo answers on its band, so the
 *   glow moves round the rim instead of flooding the page.
 * - `prefers-reduced-motion` disables both and leaves one static frame.
 *
 * Colours come from the theme variables, so every Sephiro theme gets its
 * own ink.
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

const CELL = 4; // css px per dither cell

type RGB = [number, number, number];

function cssColor(name: string, fallback: RGB): RGB {
  const raw = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  if (!raw) return fallback;
  const probe = document.createElement('div');
  probe.style.color = raw;
  document.body.appendChild(probe);
  const resolved = getComputedStyle(probe).color;
  probe.remove();
  const m = resolved.match(/\d+(\.\d+)?/g);
  if (!m) return fallback;
  return [Number(m[0]), Number(m[1]), Number(m[2])];
}

/** Deterministic per-cell noise in 0..1 (hash, no seed state). */
function noise(x: number, y: number): number {
  const s = Math.sin(x * 12.9898 + y * 78.233) * 43758.5453;
  return s - Math.floor(s);
}

export function DitherHalo({
  mode,
  className = '',
  strength = 1,
  active = true,
  pulse,
}: {
  mode: 'halo' | 'felt';
  className?: string;
  strength?: number;
  /** False while the panel is unreachable: the texture dims with the table. */
  active?: boolean;
  /**
   * A number that changes when something worth seeing happens, like a player
   * joining: the texture answers with one short flash (an impact frame), so
   * the GM catches it in the corner of an eye without watching the count.
   */
  pulse?: number;
}) {
  const ref = useRef<HTMLCanvasElement>(null);
  const activeRef = useRef(active);
  activeRef.current = active;
  const pulseRef = useRef(pulse);
  const burstAt = useRef(Number.NEGATIVE_INFINITY);

  useEffect(() => {
    if (pulse === undefined || pulse === pulseRef.current) return;
    pulseRef.current = pulse;
    burstAt.current = performance.now();
  }, [pulse]);

  useEffect(() => {
    const canvasRef = ref.current;
    if (!canvasRef) return;
    const canvas: HTMLCanvasElement = canvasRef;
    const ctx2d = canvas.getContext('2d');
    if (!ctx2d) return;
    const ctx: CanvasRenderingContext2D = ctx2d;

    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    // Pointer in canvas-normalized coords; null when the cursor is away.
    const pointer = { x: 0.5, y: 0.5, inside: false };
    // How far from the middle the pointer still counts as on the table:
    // the halo's canvas is the whole table (it reaches the seats), the
    // felt's canvas is the round top itself.
    const reach = mode === 'halo' ? 0.86 : 0.98;
    let raf = 0;
    let last = 0;

    function onPointerMove(e: PointerEvent) {
      const rect = canvas.getBoundingClientRect();
      const x = (e.clientX - rect.left) / rect.width;
      const y = (e.clientY - rect.top) / rect.height;
      const dx = x - 0.5;
      const dy = ((e.clientY - rect.top) / rect.height - 0.5) * (rect.height / rect.width);
      // A circle, not the bounding box: the corners of the canvas are off
      // the table and must not wake the ink.
      pointer.inside = Math.hypot(dx, dy) * 2 <= reach;
      if (pointer.inside) {
        pointer.x = x;
        pointer.y = y;
      }
    }
    function onPointerLeave() {
      pointer.inside = false;
    }

    function draw(now: number) {
      const rect = canvas.getBoundingClientRect();
      const w = Math.max(1, Math.ceil(rect.width / CELL));
      const h = Math.max(1, Math.ceil(rect.height / CELL));
      if (canvas.width !== w || canvas.height !== h) {
        canvas.width = w;
        canvas.height = h;
      }

      const bg = cssColor('--sph-bg', [10, 10, 12]);
      // Ink on paper reads louder than ink on graphite: hold light themes back.
      const lum = (0.2126 * bg[0] + 0.7152 * bg[1] + 0.0722 * bg[2]) / 255;
      const lift = lum > 0.5 ? 0.55 : 1;
      const ink =
        mode === 'halo'
          ? cssColor('--sph-accent', [139, 92, 246])
          : cssColor('--sph-surface-elevated', [38, 38, 44]);
      const [r, g, b] = ink;
      const aspect = h / Math.max(1, w);

      // State carried by the texture: slow breath while live, dim when not.
      const breathe = reduced ? 1 : 0.8 + 0.2 * Math.sin(now / 1400);
      const life = activeRef.current ? breathe : 0.3;
      // One frame of extra ink after something happened, then it settles.
      const flash = reduced ? 0 : Math.max(0, 1 - (now - burstAt.current) / 260);

      const img = ctx.createImageData(w, h);
      const data = img.data;
      for (let y = 0; y < h; y++) {
        for (let x = 0; x < w; x++) {
          const nx = x / w - 0.5;
          const ny = (y / h - 0.5) * aspect;
          const dist = Math.sqrt(nx * nx + ny * ny) * 2; // 0 centre, 1 at the edge

          // Ink may never reach the canvas boundary: the canvas is a square
          // box around a round table, and a square edge would betray it.
          let tone: number;
          let mask: number;
          let band = 0;
          if (mode === 'halo') {
            // A narrow band hugging the rim, gone well before the seats end.
            band = Math.exp(-((dist - 0.6) ** 2) / (2 * 0.045 ** 2));
            mask = Math.max(0, 1 - Math.max(0, dist - 0.7) / 0.2);
            tone = strength * lift * life * 0.34 * band * mask;
          } else {
            // Felt: even grain, eased out at the rim so it never draws a hard edge.
            mask = Math.max(0, 1 - Math.max(0, dist - 0.82) / 0.18);
            tone = strength * lift * life * mask * (0.1 + 0.16 * noise(x, y));
          }

          // Cursor ripple: ink gathers under the pointer and a wave travels
          // out from it, like a finger brushing the cloth. On the halo it
          // only lights its band, so the glow runs round the rim.
          if (pointer.inside && !reduced) {
            const dx = x / w - pointer.x;
            const dy = (y / h - pointer.y) * aspect;
            const d = Math.sqrt(dx * dx + dy * dy);
            const near = Math.exp(-(d * d) / (2 * 0.07 ** 2));
            const wave = 0.5 + 0.5 * Math.sin(now / 260 - d * 14);
            const onRing = mode === 'halo' ? band : 1;
            tone += strength * lift * life * mask * near * onRing * (0.35 + 0.18 * wave);
          }

          if (flash > 0) {
            tone += strength * lift * flash * mask * (mode === 'halo' ? band : 0.35) * 0.9;
          }

          const i = (y * w + x) * 4;
          if (tone > BAYER8[(y % 8) * 8 + (x % 8)]) {
            data[i] = r;
            data[i + 1] = g;
            data[i + 2] = b;
            data[i + 3] = 110;
          } else {
            data[i + 3] = 0;
          }
        }
      }
      ctx.putImageData(img, 0, 0);
    }

    function frame(now: number) {
      // ~30fps is plenty for a breathing glow and keeps the loop cheap.
      if (now - last >= 33) {
        last = now;
        draw(now);
      }
      raf = requestAnimationFrame(frame);
    }

    const ro = new ResizeObserver(() => draw(performance.now()));
    ro.observe(canvas);
    const mo = new MutationObserver(() => draw(performance.now()));
    mo.observe(document.documentElement, { attributes: true, attributeFilter: ['class', 'data-theme', 'style'] });
    window.addEventListener('pointermove', onPointerMove, { passive: true });
    window.addEventListener('pointerleave', onPointerLeave);

    // Paint at once: a hidden or throttled tab may never run a frame, and an
    // unpainted canvas would sit empty long after the table is on screen.
    draw(performance.now());
    if (!reduced) raf = requestAnimationFrame(frame);

    return () => {
      cancelAnimationFrame(raf);
      ro.disconnect();
      mo.disconnect();
      window.removeEventListener('pointermove', onPointerMove);
      window.removeEventListener('pointerleave', onPointerLeave);
    };
  }, [mode, strength]);

  return <canvas ref={ref} className={className} aria-hidden="true" />;
}
