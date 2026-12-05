import { useEffect, useRef } from 'preact/hooks';

/**
 * Dither Text (after dithercn): a word rendered as Bayer-ordered dots.
 * The glyphs are rasterized offscreen, sampled per 2px cell, and inked by
 * ordered threshold — when the text changes, the new word *materialises*
 * in dots over ~420ms instead of swapping instantly. The real text stays
 * in the DOM as the accessible name (aria-label) and screen-reader text;
 * the canvas is the visual layer (status labels are one word, so the loss
 * of text selection is an acceptable trade for the effect).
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

const CELL = 2;
const DURATION = 420; // ms, Emil range

type RGB = [number, number, number];

function parseColor(css: string): RGB {
  const m = css.match(/\d+(\.\d+)?/g);
  if (!m) return [255, 255, 255];
  return [Number(m[0]), Number(m[1]), Number(m[2])];
}

export function DitherText({
  text,
  className = '',
}: {
  text: string;
  className?: string;
}) {
  const wrapRef = useRef<HTMLSpanElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const wrap = wrapRef.current;
    const canvas = canvasRef.current;
    if (!wrap || !canvas) return;
    const wrapEl: HTMLSpanElement = wrap;
    const ctx2d = canvas.getContext('2d');
    if (!ctx2d) return;
    const canvasEl: HTMLCanvasElement = canvas;
    const ctx: CanvasRenderingContext2D = ctx2d;

    let raf = 0;
    let disposed = false;
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    function fontOf(el: HTMLElement): string {
      const cs = getComputedStyle(el);
      return `${cs.fontWeight} ${cs.fontSize} ${cs.fontFamily}`;
    }

    function render(progress: number) {
      if (disposed) return;
      const cs = getComputedStyle(wrapEl);
      const font = fontOf(wrapEl);
      const size = parseFloat(cs.fontSize) || 12;
      const ink = parseColor(cs.color);

      // Rasterize the glyphs once per render at CSS resolution.
      const probe = document.createElement('canvas');
      const pctx = probe.getContext('2d');
      if (!pctx) return;
      pctx.font = font;
      const metrics = pctx.measureText(text);
      const tw = Math.ceil(metrics.width) + 2;
      const asc = metrics.actualBoundingBoxAscent ?? size;
      const desc = metrics.actualBoundingBoxDescent ?? size * 0.25;
      const th = Math.ceil(asc + desc) + 2;
      probe.width = tw;
      probe.height = th;
      pctx.font = font;
      pctx.textBaseline = 'alphabetic';
      pctx.fillStyle = '#000';
      pctx.fillText(text, 1, 1 + asc);

      const gw = Math.max(1, Math.ceil(tw / CELL));
      const gh = Math.max(1, Math.ceil(th / CELL));
      canvasEl.width = gw;
      canvasEl.height = gh;
      canvasEl.style.width = `${tw}px`;
      canvasEl.style.height = `${th}px`;

      let alpha: Uint8ClampedArray;
      try {
        alpha = pctx.getImageData(0, 0, tw, th).data;
      } catch {
        return;
      }

      const img = ctx.createImageData(gw, gh);
      // Ordered dissolve: at progress p, a cell inks when its glyph alpha
      // beats a threshold that sweeps from full down to a crisp core level
      // (90) at p=1, with Bayer jitter so the reveal moves in ordered waves
      // instead of noise (no flicker, Turbo rule). A low final threshold
      // would merge the dots into an unreadable blob at badge sizes.
      const cutoff = (1 - progress) * 165 + 90;
      for (let y = 0; y < gh; y++) {
        for (let x = 0; x < gw; x++) {
          const px = Math.min(tw - 1, Math.round(x * CELL + CELL / 2));
          const py = Math.min(th - 1, Math.round(y * CELL + CELL / 2));
          const a = alpha[(py * tw + px) * 4 + 3];
          const th8 = BAYER8[(y & 7) * 8 + (x & 7)];
          const i = (y * gw + x) * 4;
          if (a > cutoff + (th8 - 0.5) * 40) {
            img.data[i] = ink[0];
            img.data[i + 1] = ink[1];
            img.data[i + 2] = ink[2];
            img.data[i + 3] = 255;
          } else {
            img.data[i + 3] = 0;
          }
        }
      }
      ctx.putImageData(img, 0, 0);
    }

    if (reduced) {
      render(1);
    } else {
      const start = performance.now();
      const tick = (now: number) => {
        if (disposed) return;
        const p = Math.min(1, (now - start) / DURATION);
        // ease-out settle, matching the app's motion tokens
        render(1 - Math.pow(1 - p, 3));
        if (p < 1) raf = requestAnimationFrame(tick);
      };
      raf = requestAnimationFrame(tick);
    }

    const mo = new MutationObserver(() => render(1));
    mo.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['data-sephiro-theme'],
    });

    return () => {
      disposed = true;
      cancelAnimationFrame(raf);
      mo.disconnect();
    };
  }, [text]);

  return (
    <span ref={wrapRef} className={`inline-block leading-none ${className}`}>
      <span className="sr-only">{text}</span>
      <canvas ref={canvasRef} className="dither-field block" aria-hidden="true" />
    </span>
  );
}
