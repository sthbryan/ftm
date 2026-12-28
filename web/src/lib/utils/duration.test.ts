import { describe, expect, it } from 'vitest';
import { formatElapsed } from './duration';

describe('formatElapsed', () => {
  it('counts hours and minutes', () => {
    expect(formatElapsed(0)).toBe('0:00');
    expect(formatElapsed(53 * 60_000 + 59_000)).toBe('0:53');
    expect(formatElapsed(134 * 60_000)).toBe('2:14');
    expect(formatElapsed(-5)).toBe('0:00');
  });
});
