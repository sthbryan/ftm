/**
 * The engraving every connection wears: interlaced rings in the manner of the
 * guilloche on a banknote. The connection's name seeds it, so the same world
 * always gets the same drawing. Coordinates live in a 200 by 200 box.
 */

/** Rings drawn at least; a fuller table gets one ring per player. */
export const MIN_RINGS = 6;

/** Share of the radius left open in the middle, normally and to show a QR. */
export const HOLE = 0.52;
export const HOLE_QR = 0.76;

export interface Pattern {
  seed: number;
  /** Waves around the circle. */
  waves: number;
  /** Slower swell that varies the height of the waves. */
  swell: number;
  /** Strands braided into each ring. */
  strands: number;
  height: number;
}

function hash(text: string): number {
  let value = 2166136261;
  for (const char of text) value = Math.imul(value ^ char.codePointAt(0)!, 16777619);
  return value >>> 0;
}

function slug(name: string): string {
  return name
    .toLowerCase()
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .replace(/[^\p{L}\p{N}]+/gu, '-')
    .replace(/^-|-$/g, '');
}

/** `variant` picks another drawing for the same name; 0 is the name's own. */
export function patternFor(name: string, variant = 0): Pattern {
  const seed = hash(slug(name) + (variant ? `#${variant}` : ''));
  return {
    seed,
    waves: 7 + (seed % 9),
    swell: 2 + ((seed >>> 4) % 4),
    strands: 5 + ((seed >>> 8) % 4),
    height: 5.5 + ((seed >>> 12) % 4),
  };
}

export function ringCount(players: number): number {
  return Math.max(MIN_RINGS, players);
}

function radius(pattern: Pattern, hole: number, rings: number, ring: number, strand: number, angle: number): number {
  const middle = 100 * (hole + ((1 - hole) * (ring + 0.5)) / rings) * 0.93;
  const phase = (strand * Math.PI * 2) / pattern.strands + ring * 0.6;
  const wave = Math.sin(pattern.waves * angle + phase) * (1 + 0.35 * Math.sin(pattern.swell * angle + ring));
  return middle + pattern.height * (1 - hole) * 1.35 * wave;
}

function closedLine(radiusAt: (angle: number) => number, points: number): string {
  let path = '';
  for (let index = 0; index < points; index += 1) {
    const angle = (index / points) * Math.PI * 2;
    const r = radiusAt(angle);
    path += `${index ? 'L' : 'M'}${(100 + r * Math.cos(angle)).toFixed(2)} ${(100 + r * Math.sin(angle)).toFixed(2)}`;
  }
  return `${path}Z`;
}

/** One path per strand of a ring. */
export function ringPaths(pattern: Pattern, hole: number, rings: number, ring: number, points = 300): string[] {
  return Array.from({ length: pattern.strands }, (_, strand) =>
    closedLine((angle) => radius(pattern, hole, rings, ring, strand, angle), points),
  );
}

/**
 * The inner edge of the drawing. The button and the plate under the QR take
 * this shape, so nothing square sits inside the rings.
 */
export function innerEdge(pattern: Pattern, hole: number, rings: number, points = 300): string {
  return closedLine((angle) => {
    let nearest = 100;
    for (let strand = 0; strand < pattern.strands; strand += 1) {
      nearest = Math.min(nearest, radius(pattern, hole, rings, 0, strand, angle));
    }
    return nearest - 2.2;
  }, points);
}

/** Gaps for a strand of a broken engraving, as fractions of its length. */
export function brokenDash(pattern: Pattern, ring: number, strand: number): string {
  const dash = 0.05 + 0.03 * ((pattern.seed >>> (ring + strand)) % 4);
  const gap = 0.05 + 0.02 * ((pattern.seed >>> ring) % 4);
  return `${dash} ${gap}`;
}

/** A variant other than the current one, for "another engraving". */
export function nextVariant(current: number, random: () => number = Math.random): number {
  const next = 1 + Math.floor(random() * 9998);
  return next >= current && current > 0 ? next + 1 : next;
}
