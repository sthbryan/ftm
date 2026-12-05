/**
 * Coyote time for the live connection: a blip that reconnects inside the
 * grace never reaches the table, so a dropped frame doesn't dim the table,
 * freeze the clock and then bring both back a second later.
 *
 * The timers come in as arguments so a test can fire the grace by hand.
 */
export const DISCONNECT_GRACE_MS = 1500;

type SetTimer = (run: () => void, ms: number) => unknown;
type ClearTimer = (handle: unknown) => void;

export interface Liveness {
  /** The link is back: forget any pending loss. */
  connected(): void;
  /** The link dropped: report it once the grace runs out. */
  disconnected(): void;
  /** The page is going away: stop watching. */
  reset(): void;
}

export function createLiveness(
  onLost: () => void,
  grace: number = DISCONNECT_GRACE_MS,
  setTimer: SetTimer = (run, ms) => setTimeout(run, ms),
  clearTimer: ClearTimer = (handle) => clearTimeout(handle as ReturnType<typeof setTimeout>),
): Liveness {
  let handle: unknown = null;

  function cancel(): void {
    if (handle === null) return;
    clearTimer(handle);
    handle = null;
  }

  return {
    connected: cancel,
    disconnected() {
      // One timer per drop: a repeat doesn't push the loss further away.
      if (handle !== null) return;
      handle = setTimer(() => {
        handle = null;
        onLost();
      }, grace);
    },
    reset: cancel,
  };
}
