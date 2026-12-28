import { describe, expect, it, vi } from 'vitest';

const answer = vi.fn();
vi.mock('@/lib/api/client', () => ({ api: { get: () => ({ json: answer }) } }));

const { checkFoundry, foundryPorts, foundryWorlds, keepThroughOneMiss, worldTitle } = await import('./foundry');
type FoundryWorld = import('./foundry').FoundryWorld;

describe('worldTitle', () => {
  it('turns a world id into a title, small words in lowercase', () => {
    expect(worldTitle('curse-of-strahd')).toBe('Curse of Strahd');
    expect(worldTitle('the_lost_mine')).toBe('The Lost Mine');
    expect(worldTitle('tumba-de-la-aniquilacion')).toBe('Tumba de la Aniquilacion');
  });
});

describe('keepThroughOneMiss', () => {
  const test: FoundryWorld = { port: 30000, active: true, world: 'test', users: 2 };

  it('keeps a Foundry that misses one check and drops it on the second', () => {
    const first = keepThroughOneMiss([test], [], new Set());
    expect(first.worlds).toEqual([test]);

    const second = keepThroughOneMiss(first.worlds, [], first.missed);
    expect(second.worlds).toEqual([]);
  });

  it('takes the fresh answer when Foundry is back', () => {
    const missed = keepThroughOneMiss([test], [], new Set());
    const back = { ...test, users: 3 };
    const next = keepThroughOneMiss(missed.worlds, [back], missed.missed);
    expect(next.worlds).toEqual([back]);
    expect(next.missed.size).toBe(0);
  });
});

describe('checkFoundry', () => {
  const seen = (uptimeMs: number, users = 2) => ({
    ports: [30000],
    scanned: [30000],
    worlds: [{ port: 30000, active: true, world: 'test', users, uptimeMs }],
  });

  it('keeps the same lists until something on screen would change', async () => {
    answer.mockResolvedValueOnce(seen(5 * 60_000 + 1_000));
    await checkFoundry();
    const worlds = foundryWorlds.value;
    const ports = foundryPorts.value;

    answer.mockResolvedValueOnce(seen(5 * 60_000 + 6_000));
    await checkFoundry();
    expect(foundryWorlds.value).toBe(worlds);
    expect(foundryPorts.value).toBe(ports);

    answer.mockResolvedValueOnce(seen(5 * 60_000 + 11_000, 3));
    await checkFoundry();
    expect(foundryWorlds.value[0].users).toBe(3);

    answer.mockResolvedValueOnce(seen(6 * 60_000 + 1_000, 3));
    await checkFoundry();
    expect(foundryWorlds.value[0].uptimeMs).toBe(6 * 60_000);
  });
});
