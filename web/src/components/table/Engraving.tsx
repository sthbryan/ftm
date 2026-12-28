import { useEffect, useLayoutEffect, useMemo, useRef } from 'preact/hooks';
import { HOLE, brokenDash, innerEdge, patternFor, ringCount, ringPaths, type Pattern } from '@/lib/engraving';
import { ringMotion, ringsStill } from '@/lib/stores/rings';
import { prefersReducedMotion } from '@/lib/utils/motion';

export type EngravingLook = 'idle' | 'opening' | 'session' | 'broken';

const VIEW = { viewBox: '0 0 200 200', 'aria-hidden': true } as const;
const SETTLE = 'cubic-bezier(.16,1,.3,1)';
const MORPH_MS = 380;
/** Points per strand while the shape is moving; a still ring gets the full count. */
const MORPH_POINTS = 160;

function angleOf(element: Element): number {
  const matrix = new DOMMatrix(getComputedStyle(element).transform);
  return (Math.atan2(matrix.b, matrix.a) * 180) / Math.PI;
}

/** Neighbouring rings turn opposite ways. */
const direction = (ring: number) => (ring % 2 ? -1 : 1);

function setTurn(ring: SVGElement, from: number, to: number, options: KeyframeAnimationOptions): void {
  ring.style.transform = `rotate(${to}deg)`;
  ring.animate([{ transform: `rotate(${from}deg)` }, { transform: `rotate(${to}deg)` }], options);
}

/** Picks every ring up from the angle it is at and starts the turn that applies now. */
function turn(rings: SVGElement[], kind: number, quick: boolean, loopSeconds: number): void {
  rings.forEach((ring, index) => {
    const from = angleOf(ring);
    for (const animation of ring.getAnimations()) if (!(animation instanceof CSSAnimation)) animation.cancel();
    ring.style.transform = `rotate(${from}deg)`;
    if (ringsStill()) return;

    const way = direction(index);
    if (loopSeconds > 0) {
      const duration = (loopSeconds + index * loopSeconds * 0.2) * 1000;
      ring.animate([{ transform: `rotate(${from}deg)` }, { transform: `rotate(${from + 360 * way}deg)` }], {
        duration,
        iterations: Infinity,
      });
    } else if (kind) {
      const sweep = quick ? 7 + index * 2 : 34 + index * 9;
      setTurn(ring, from, from + way * kind * sweep, {
        duration: quick ? 520 : 1500,
        easing: quick ? SETTLE : 'cubic-bezier(.2,0,0,1)',
      });
    }
  });
}

/** The ring's own drawing, inside the layer that turns, so both can move at once. */
const strandsOf = (ring: SVGElement) => ring.lastElementChild as SVGGElement;

function arrive(ring: SVGElement, delay: number): void {
  strandsOf(ring).animate(
    ringsStill()
      ? [{ opacity: 0 }, { opacity: 1 }]
      : [
          { transform: 'scale(1.16)', opacity: 0 },
          { transform: 'scale(1)', opacity: 1 },
        ],
    { duration: 360, delay, easing: SETTLE, fill: 'backwards' },
  );
}

/** A lit copy goes back out while the ring itself is already an empty seat. */
function depart(ring: SVGElement, layer: Element): void {
  const ghost = ring.cloneNode(true) as SVGElement;
  ghost.setAttribute('class', 'ftm-rings__ghost');
  layer.append(ghost);
  strandsOf(ghost).animate(
    ringsStill()
      ? [{ opacity: 1 }, { opacity: 0 }]
      : [
          { transform: 'scale(1)', opacity: 1 },
          { transform: 'scale(1.16)', opacity: 0 },
        ],
    { duration: 280, easing: 'cubic-bezier(.3,0,.4,1)', fill: 'forwards' },
  ).onfinish = () => ghost.remove();
}

/** The rings that stay barely stir, nearest to the change first. */
function stir(rings: SVGElement[], at: number, way: number): void {
  if (ringsStill()) return;
  rings.forEach((ring, index) => {
    if (index === at) return;
    strandsOf(ring).animate(
      [{ transform: 'scale(1)' }, { transform: `scale(${1 + 0.016 * way})`, offset: 0.35 }, { transform: 'scale(1)' }],
      { duration: 320, delay: 70 + Math.abs(index - at) * 24, easing: 'ease-out' },
    );
  });
}

function drawAt(root: Element, pattern: Pattern, hole: number, count: number, points?: number): void {
  root.querySelectorAll<SVGElement>('.ftm-rings__ring').forEach((ring, index) => {
    const paths = ringPaths(pattern, hole, count, index, points);
    strandsOf(ring)
      .querySelectorAll('path')
      .forEach((path, strand) => path.setAttribute('d', paths[strand]));
  });
  root.querySelector('.ftm-rings__plate')?.setAttribute('d', innerEdge(pattern, hole, count, points));
}

/**
 * The rings around the one thing the screen is about. Every player lights one.
 * Each ring is its own layer: turning it is a transform the compositor does
 * alone, so nothing is redrawn while a session runs.
 */
export function Engraving({
  name,
  variant = 0,
  players = 0,
  look = 'idle',
  hole = HOLE,
  plate,
}: {
  name: string;
  variant?: number;
  players?: number;
  look?: EngravingLook;
  hole?: number;
  /** What fills the middle: the button's ground, or paper under a QR. */
  plate?: 'button' | 'paper';
}) {
  const root = useRef<HTMLSpanElement>(null);
  const ghosts = useRef<HTMLSpanElement>(null);
  const count = ringCount(players);
  const lit = look === 'session' ? players : 0;
  const motion = ringMotion.value;

  const pattern = useMemo(() => patternFor(name, variant), [name, variant]);
  const paths = useMemo(
    () => Array.from({ length: count }, (_, ring) => ringPaths(pattern, hole, count, ring)),
    [pattern, hole, count],
  );
  const edge = useMemo(() => innerEdge(pattern, hole, count), [pattern, hole, count]);

  const loopSeconds = look === 'opening' ? 14 : motion === 'always' && look !== 'broken' ? 80 : 0;
  const before = useRef<{ look: EngravingLook; lit: number; variant: number; motion: string } | null>(null);
  const rings = () => [...(root.current?.querySelectorAll<SVGElement>('.ftm-rings__ring') ?? [])];

  useLayoutEffect(() => {
    const last = before.current;
    before.current = { look, lit, variant, motion };
    const change = last ? Math.sign(lit - last.lit) : 0;
    // The first player also changes the look; that is still a player arriving.
    const quick = change !== 0 && look !== 'opening';
    const other = last !== null && (last.look !== look || last.variant !== variant || last.motion !== motion);
    if (last && !quick && !other) return;

    const all = rings();
    // A loop that is already running keeps its pace while players come and go.
    if (!(quick && loopSeconds > 0 && last?.motion === motion)) turn(all, last ? change || 1 : 0, quick, loopSeconds);
    if (!last || !quick) return;

    if (change > 0) {
      all.slice(last.lit, lit).forEach((ring, index) => arrive(ring, Math.min(index, 6) * 45));
      stir(all, lit - 1, 1);
    } else {
      if (ghosts.current) for (const ring of all.slice(lit, last.lit)) depart(ring, ghosts.current);
      stir(all, lit, -1);
    }
  }, [look, lit, variant, motion]);

  // Reduced motion can be switched on while a loop runs.
  useEffect(() => {
    const query = window.matchMedia('(prefers-reduced-motion: reduce)');
    const settle = () => turn(rings(), 0, false, loopSeconds);
    query.addEventListener('change', settle);
    return () => query.removeEventListener('change', settle);
  }, [loopSeconds]);

  // The rings open to make room for the QR and close again after it.
  const drawnHole = useRef(hole);
  useLayoutEffect(() => {
    const from = drawnHole.current;
    if (from === hole || !root.current) return;
    if (prefersReducedMotion()) {
      drawnHole.current = hole;
      return;
    }
    const element = root.current;
    const start = performance.now();
    let frame = 0;
    const step = (time: number) => {
      const progress = Math.min(1, Math.max(0, (time - start) / MORPH_MS));
      drawnHole.current = from + (hole - from) * (1 - (1 - progress) ** 4);
      if (progress < 1) {
        drawAt(element, pattern, drawnHole.current, count, MORPH_POINTS);
        frame = requestAnimationFrame(step);
      } else {
        drawnHole.current = hole;
        drawAt(element, pattern, hole, count);
      }
    };
    step(start);
    return () => cancelAnimationFrame(frame);
  }, [hole]);

  return (
    <span
      ref={root}
      class="ftm-rings"
      data-look={look}
      onPointerEnter={() => {
        if (plate === 'button' && motion === 'changes' && loopSeconds === 0) turn(rings(), 0.7, false, 0);
      }}
    >
      {paths.map((strands, ring) => (
        <svg
          key={ring}
          {...VIEW}
          class="ftm-rings__ring"
          data-lit={ring < lit ? '' : undefined}
          style={{ '--ring': String(ring) }}
        >
          {ring === 0 && plate && <path class="ftm-rings__plate" data-plate={plate} d={edge} />}
          <g>
            {strands.map((d, strand) => (
              <path
                key={strand}
                d={d}
                pathLength={look === 'broken' ? 1 : undefined}
                stroke-dasharray={look === 'broken' ? brokenDash(pattern, ring, strand) : undefined}
              />
            ))}
          </g>
        </svg>
      ))}
      <span ref={ghosts} />
    </span>
  );
}

/** Three still rings: enough to tell one table from another in a list. */
export function MiniEngraving({ name, variant = 0 }: { name: string; variant?: number }) {
  const rings = useMemo(() => {
    const pattern = patternFor(name, variant);
    return [0, 1, 2].map((ring) => ringPaths(pattern, 0.4, 3, ring, 160).join(''));
  }, [name, variant]);
  return (
    <svg {...VIEW} class="ftm-mini-rings">
      {rings.map((d, ring) => (
        <path key={ring} d={d} />
      ))}
    </svg>
  );
}
