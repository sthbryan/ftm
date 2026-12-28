import { effect, signal } from '@preact/signals';
import { playersJoined } from '@/lib/ritual';
import { cue } from '@/lib/sound';
import { playersOf } from './players';
import { tunnels } from './tunnels';

/** The table the GM picked; null shows the one that needs them most. */
export const selectedTable = signal<string | null>(null);

let stopWatching: (() => void) | null = null;

/** Play the subtle "ready" cue when a player joins. */
export function watchSession(): () => void {
  if (stopWatching) return stopWatching;

  let before: Record<string, number> = {};
  const dispose = effect(() => {
    const after: Record<string, number> = {};
    for (const tunnel of tunnels.value) {
      if (tunnel.state !== 'online') continue;
      after[tunnel.id] = playersOf(tunnel);
    }

    if (playersJoined(before, after) > 0) cue('joined');
    before = after;
  });

  stopWatching = () => {
    dispose();
    stopWatching = null;
  };
  return stopWatching;
}
