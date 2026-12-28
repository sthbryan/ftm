import { signal } from '@preact/signals';
import { syncFavicon } from '@/lib/mark';
import { prefersReducedMotion } from '@/lib/utils/motion';

/** When the rings turn: all the time, when something changes, or not at all. */
export const RING_MOTIONS = ['always', 'changes', 'never'] as const;

export type RingMotion = (typeof RING_MOTIONS)[number];

export type RingPreference = { motion: RingMotion; colour: boolean };

export const DEFAULT_RINGS: RingPreference = { motion: 'changes', colour: false };

const STORAGE_KEY = 'ftm-rings';

export const ringMotion = signal<RingMotion>(DEFAULT_RINGS.motion);
export const ringColour = signal(DEFAULT_RINGS.colour);

export function parseRings(raw: string | null): RingPreference {
  try {
    const stored = JSON.parse(raw ?? '') as { motion?: unknown; colour?: unknown };
    return {
      motion: RING_MOTIONS.find((motion) => motion === stored.motion) ?? DEFAULT_RINGS.motion,
      colour: stored.colour === true,
    };
  } catch {
    return DEFAULT_RINGS;
  }
}

/** Without colour the interface keeps one ink: the accent becomes the text's own. */
function applyInk(): void {
  document.documentElement.toggleAttribute('data-ink', !ringColour.value);
  syncFavicon();
}

function save(): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({ motion: ringMotion.value, colour: ringColour.value }));
  } catch {
    /* storage blocked; the choice lasts for this session */
  }
}

export function initRings(): void {
  let stored = DEFAULT_RINGS;
  try {
    stored = parseRings(localStorage.getItem(STORAGE_KEY));
  } catch {
    /* storage blocked */
  }
  ringMotion.value = stored.motion;
  ringColour.value = stored.colour;
  applyInk();
}

export function setRingMotion(motion: string): void {
  const next = RING_MOTIONS.find((option) => option === motion);
  if (!next) return;
  ringMotion.value = next;
  save();
}

export function setRingColour(on: boolean): void {
  ringColour.value = on;
  save();
  applyInk();
}

/** The system's reduced motion always wins over the setting. */
export function ringsStill(): boolean {
  return ringMotion.value === 'never' || prefersReducedMotion();
}
