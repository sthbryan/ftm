import { describe, expect, it } from 'vitest';
import {
  expiryLevel,
  foundryCheck,
  inviteMessage,
  momentOf,
  playersAt,
  playersJoined,
  tableOnStage,
} from './ritual';
import type { Tunnel } from './types';

function tunnel(id: string, state: string, extra: Partial<Tunnel> = {}): Tunnel {
  return { id, name: id, provider: 'cloudflare', port: 30000, state, ...extra };
}

describe('momentOf', () => {
  it('is ready when nothing runs', () => {
    expect(momentOf(tunnel('a', 'stopped'))).toBe('ready');
    expect(momentOf(tunnel('a', 'need_installing'))).toBe('ready');
  });

  it('is opening while it downloads, starts or connects', () => {
    for (const state of ['starting', 'installing', 'downloading', 'connecting']) {
      expect(momentOf(tunnel('a', state))).toBe('opening');
    }
  });

  it('is invite until the first player is in, and again once everyone left', () => {
    expect(momentOf(tunnel('a', 'online'))).toBe('invite');
    expect(momentOf(tunnel('a', 'online', { activeSessions: 1 }))).toBe('session');
    expect(momentOf(tunnel('a', 'online', { activeSessions: 1 }), 0)).toBe('invite');
  });

  it('is closing until the connection is down', () => {
    expect(momentOf(tunnel('a', 'stopping', { activeSessions: 2 }))).toBe('closing');
  });

  it('is failed after an error or timeout', () => {
    expect(momentOf(tunnel('a', 'error'))).toBe('failed');
    expect(momentOf(tunnel('a', 'timeout'))).toBe('failed');
  });
});

describe('tableOnStage', () => {
  it('shows the table the GM picked, whatever the others do', () => {
    const list = [tunnel('a', 'connecting'), tunnel('b', 'stopped')];
    expect(tableOnStage(list, 'b')).toBe(list[1]);
  });

  it('shows the table that needs the GM most when none is picked', () => {
    const list = [
      tunnel('a', 'stopped'),
      tunnel('b', 'online', { activeSessions: 2 }),
      tunnel('c', 'connecting'),
    ];
    expect(tableOnStage(list, null)?.id).toBe('c');
    expect(tableOnStage(list.slice(0, 2), 'gone')?.id).toBe('b');
    expect(tableOnStage(list.slice(0, 1), null)?.id).toBe('a');
  });

  it('shows nothing without connections', () => {
    expect(tableOnStage([], null)).toBeNull();
  });
});

describe('expiryLevel', () => {
  it('is none without an expiry', () => {
    expect(expiryLevel(0)).toBe('none');
  });
  it('warns in the last ten minutes', () => {
    expect(expiryLevel(30 * 60_000)).toBe('later');
    expect(expiryLevel(10 * 60_000)).toBe('soon');
    expect(expiryLevel(60_000)).toBe('soon');
  });
});

describe('foundryCheck', () => {
  it('answers when the port is busy among the common Foundry ports', () => {
    expect(foundryCheck(30000, [30000])).toBe('answers');
  });
  it('is silent when a common port is free', () => {
    expect(foundryCheck(30001, [30000])).toBe('silent');
  });
  it('is unknown for ports outside the scanned range or before a scan', () => {
    expect(foundryCheck(8080, [30000])).toBe('unknown');
    expect(foundryCheck(30000, null)).toBe('unknown');
  });
  it('checks a custom port when the server scanned it', () => {
    expect(foundryCheck(8080, [8080], [30000, 8080])).toBe('answers');
    expect(foundryCheck(8080, [], [30000, 8080])).toBe('silent');
  });
  it('tells Foundry from another program on the port', () => {
    expect(foundryCheck(30000, [30000], undefined, [30000])).toBe('answers');
    expect(foundryCheck(30000, [30000], undefined, [])).toBe('other');
  });
});

describe('inviteMessage', () => {
  it('fills the world and link into the template', () => {
    expect(inviteMessage('Join {name}: {url}', 'Curse', 'https://x.test')).toBe(
      'Join Curse: https://x.test',
    );
  });
});

describe('playersJoined', () => {
  it('counts only new players on connections already known', () => {
    const before = { a: 1, b: 0 };
    expect(playersJoined(before, { a: 2, b: 0 })).toBe(1);
    expect(playersJoined(before, { a: 0, b: 0 })).toBe(0);
    expect(playersJoined(before, { a: 1, b: 0, c: 3 })).toBe(0);
  });
});

describe('playersAt', () => {
  const world = (users: number, active = true) => ({ port: 30000, active, users });
  const on = (id: string, activeSessions = 0) => ({ ...tunnel(id, 'online', { activeSessions }), port: 30000 });

  it("takes Foundry's count without the GM", () => {
    const table = on('a', 1);
    expect(playersAt(table, [table], [world(4)])).toBe(3);
    expect(playersAt(table, [table], [world(1)])).toBe(0);
    expect(playersAt(table, [table], [world(0)])).toBe(0);
  });

  it('falls back to the link count without a launched world', () => {
    const table = on('a', 2);
    expect(playersAt(table, [table], [])).toBe(2);
    expect(playersAt(table, [table], [world(5, false)])).toBe(2);
  });

  it('uses the link count when connections share the port', () => {
    const a = on('a', 1);
    const b = on('b', 2);
    expect(playersAt(a, [a, b], [world(4)])).toBe(1);
    expect(playersAt(b, [a, b], [world(4)])).toBe(2);
  });

  it('is zero for a connection that is not online', () => {
    const closed = { ...tunnel('a', 'stopped'), port: 30000 };
    expect(playersAt(closed, [closed], [world(4)])).toBe(0);
  });
});
