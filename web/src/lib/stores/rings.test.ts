import { describe, expect, it } from 'vitest';
import { DEFAULT_RINGS, parseRings } from './rings';

describe('parseRings', () => {
  it('reads what was saved', () => {
    expect(parseRings('{"motion":"never","colour":true}')).toEqual({ motion: 'never', colour: true });
  });

  it('falls back when nothing or nonsense is stored', () => {
    expect(parseRings(null)).toEqual(DEFAULT_RINGS);
    expect(parseRings('no')).toEqual(DEFAULT_RINGS);
    expect(parseRings('{"motion":"fast","colour":"yes"}')).toEqual(DEFAULT_RINGS);
  });
});
