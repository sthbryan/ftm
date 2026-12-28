import { isRunningState } from '@/lib/utils/status';
import type { Tunnel } from '@/lib/types';

/** Where a table is right now. Each connection is in exactly one moment. */
export type Moment = 'ready' | 'opening' | 'invite' | 'session' | 'closing' | 'failed';

/** Ports `/api/detect-port` scans for a running Foundry. */
export const FOUNDRY_PORTS = [
  30000, 30001, 30002, 30003, 30004, 30005, 30006, 30007, 30008, 30009,
];

/** Below this many milliseconds left, the expiry turns into a warning. */
export const EXPIRY_WARNING_MS = 10 * 60_000;

/** An open table waits for players (invite) until the first one is in. */
export function momentOf(tunnel: Tunnel, players: number = tunnel.activeSessions ?? 0): Moment {
  if (tunnel.state === 'error' || tunnel.state === 'timeout') return 'failed';
  if (tunnel.state === 'stopping') return 'closing';
  if (tunnel.state === 'online') return players > 0 ? 'session' : 'invite';
  if (isRunningState(tunnel.state)) return 'opening';
  return 'ready';
}

/** What needs the GM first, when they have not picked a table themselves. */
const URGENCY: Moment[] = ['opening', 'invite', 'session', 'failed', 'closing', 'ready'];

/** The table on screen: the one the GM picked, or the one that needs them most. */
export function tableOnStage(
  list: Tunnel[],
  selectedId: string | null,
  playersOf: (tunnel: Tunnel) => number = (tunnel) => tunnel.activeSessions ?? 0,
): Tunnel | null {
  const selected = list.find((tunnel) => tunnel.id === selectedId);
  if (selected) return selected;
  for (const moment of URGENCY) {
    const found = list.find((tunnel) => momentOf(tunnel, playersOf(tunnel)) === moment);
    if (found) return found;
  }
  return null;
}

export type ExpiryLevel = 'none' | 'later' | 'soon';

export function expiryLevel(remainingMs: number): ExpiryLevel {
  if (remainingMs <= 0) return 'none';
  return remainingMs <= EXPIRY_WARNING_MS ? 'soon' : 'later';
}

export type FoundryCheck = 'answers' | 'other' | 'silent' | 'unknown';

/**
 * Whether Foundry answers on a port, from what detect-port reported: `busy`
 * ports something listens on, `scanned` every port it checked (without it, the
 * usual ports) and, when known, the `foundry` ports whose page is Foundry's. A
 * busy port that is not Foundry is 'other'.
 */
export function foundryCheck(
  port: number,
  busy: number[] | null,
  scanned: readonly number[] = FOUNDRY_PORTS,
  foundry: number[] | null = null,
): FoundryCheck {
  if (!busy || !scanned.includes(port)) return 'unknown';
  if (!busy.includes(port)) return 'silent';
  if (foundry && !foundry.includes(port)) return 'other';
  return 'answers';
}

export function inviteMessage(template: string, name: string, url: string): string {
  return template.replaceAll('{name}', name).replaceAll('{url}', url);
}

/** New players across connections that were already known in `before`. */
export function playersJoined(
  before: Record<string, number>,
  after: Record<string, number>,
): number {
  let joined = 0;
  for (const [id, count] of Object.entries(after)) {
    const previous = before[id];
    if (previous !== undefined && count > previous) joined += count - previous;
  }
  return joined;
}

/** What Foundry says about the world on a port: whether one is launched and who is in. */
export interface WorldCount {
  port: number;
  active: boolean;
  users: number;
}

/**
 * Players at a connection's table. Foundry's own count is the truth: it sees
 * everyone in the world, whether they came through the link, the local
 * network or this computer, and it includes the GM, who is left out here.
 * ftm's proxy count (connections through the link) stands in when Foundry has
 * no world launched, and when several running connections share the port, as
 * Foundry's one number can't say which of them a player used.
 */
export function playersAt(tunnel: Tunnel, running: Tunnel[], worlds: WorldCount[]): number {
  if (tunnel.state !== 'online') return 0;
  const throughLink = tunnel.activeSessions ?? 0;
  const world = worlds.find((entry) => entry.port === tunnel.port);
  const sharing = running.filter((other) => other.state === 'online' && other.port === tunnel.port).length;
  if (!world?.active || sharing > 1) return throughLink;
  return Math.max(0, world.users - 1);
}
