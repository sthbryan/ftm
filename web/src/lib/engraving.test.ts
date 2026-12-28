import { describe, expect, it } from 'vitest';
import { HOLE, HOLE_QR, innerEdge, nextVariant, patternFor, ringCount, ringPaths } from './engraving';

const radii = (path: string) =>
  [...path.matchAll(/([\d.]+) ([\d.]+)/g)].map(([, x, y]) => Math.hypot(Number(x) - 100, Number(y) - 100));

describe('engraving', () => {
  it('gives a name the same drawing every time, whatever its case and accents', () => {
    expect(patternFor('Maldición de Strahd')).toEqual(patternFor('maldicion DE strahd'));
    expect(patternFor('Curse of Strahd')).not.toEqual(patternFor('Tomb of Annihilation'));
  });

  it('seeds names written in other scripts', () => {
    expect(patternFor('Проклятие').seed).not.toBe(patternFor('呪い').seed);
  });

  it('draws another engraving for another variant', () => {
    expect(patternFor('Strahd', 7)).not.toEqual(patternFor('Strahd'));
    expect(nextVariant(5, () => 4 / 9998)).toBe(6);
    expect(nextVariant(0, () => 0)).toBe(1);
  });

  it('draws a ring per player past the minimum', () => {
    expect(ringCount(0)).toBe(6);
    expect(ringCount(9)).toBe(9);
  });

  it('keeps every ring inside its box and the edge inside every strand', () => {
    for (const name of ['Curse of Strahd', 'Tomb of Annihilation', 'Abomination Vaults', '']) {
      for (const hole of [HOLE, HOLE_QR]) {
        const pattern = patternFor(name);
        const outer = Math.max(...ringPaths(pattern, hole, 6, 5).flatMap(radii));
        expect(outer).toBeLessThan(108);
        const edge = radii(innerEdge(pattern, hole, 6));
        for (const strand of ringPaths(pattern, hole, 6, 0)) {
          radii(strand).forEach((r, index) => expect(edge[index]).toBeLessThan(r));
        }
      }
    }
  });
});
