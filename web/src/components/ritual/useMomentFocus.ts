import { useEffect, useRef } from 'preact/hooks';

/**
 * Ready, opening, invite and failed all replace the whole screen, so whatever
 * had focus is gone by the time the next moment paints. The title takes it:
 * a screen reader hears where the flow moved, and Tab carries on from the top
 * of the new screen instead of from the document.
 */
export function useMomentFocus<T extends HTMLElement>() {
  const ref = useRef<T>(null);

  useEffect(() => {
    ref.current?.focus({ preventScroll: true });
  }, []);

  return ref;
}
