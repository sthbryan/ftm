import { computed, signal } from '@preact/signals';
import { useMemo } from 'preact/hooks';

export const now = signal(Date.now());

let timer: ReturnType<typeof setInterval> | null = null;
let subscribers = 0;

/** One shared ticker; the UI unsubscribes when its last timer view unmounts. */
export function useClock(): () => void {
  subscribers += 1;
  if (!timer) {
    timer = setInterval(() => {
      now.value = Date.now();
    }, 1000);
  }

  return () => {
    subscribers -= 1;
    if (subscribers <= 0 && timer) {
      clearInterval(timer);
      timer = null;
      subscribers = 0;
    }
  };
}

/**
 * What `read` makes of the current time. The component renders again only when
 * that answer changes, not on every tick: `h:mm` changes once a minute. `deps`
 * lists what `read` uses besides the time.
 */
export function useNow<T>(read: (time: number) => T, deps: readonly unknown[]): T {
  return useMemo(() => computed(() => read(now.value)), deps).value;
}
