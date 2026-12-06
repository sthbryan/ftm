import { describe, expect, it } from 'vitest';
import { createLiveness, DISCONNECT_GRACE_MS } from './liveness';

/** Timers the test fires by hand, so the grace is checked without waiting. */
function handTimers() {
  let pending: { run: () => void } | null = null;
  const delays: number[] = [];
  return {
    delays,
    setTimer(run: () => void, ms: number) {
      delays.push(ms);
      pending = { run };
      return pending;
    },
    clearTimer(handle: unknown) {
      if (handle === pending) pending = null;
    },
    fire() {
      const timer = pending;
      pending = null;
      timer?.run();
    },
    get waiting() {
      return pending !== null;
    },
  };
}

describe('createLiveness', () => {
  it('reports a loss when the grace runs out, not before', () => {
    const timers = handTimers();
    let lost = 0;
    const link = createLiveness(
      () => lost++,
      DISCONNECT_GRACE_MS,
      timers.setTimer,
      timers.clearTimer,
    );

    link.disconnected();
    expect(lost).toBe(0);
    expect(timers.waiting).toBe(true);

    timers.fire();
    expect(lost).toBe(1);
    expect(timers.waiting).toBe(false);
  });

  it('waits the default grace', () => {
    const timers = handTimers();
    createLiveness(() => {}, undefined, timers.setTimer, timers.clearTimer).disconnected();
    expect(timers.delays).toEqual([DISCONNECT_GRACE_MS]);
  });

  it('forgets the pending loss when the link comes back inside the grace', () => {
    const timers = handTimers();
    let lost = 0;
    const link = createLiveness(() => lost++, 1500, timers.setTimer, timers.clearTimer);

    link.disconnected();
    link.connected();
    expect(timers.waiting).toBe(false);

    timers.fire();
    expect(lost).toBe(0);
  });

  it('keeps one timer when the drop repeats', () => {
    const timers = handTimers();
    let lost = 0;
    const link = createLiveness(() => lost++, 1500, timers.setTimer, timers.clearTimer);

    link.disconnected();
    link.disconnected();
    expect(timers.delays).toEqual([1500]);

    timers.fire();
    expect(lost).toBe(1);
  });

  it('cancels the pending loss on reset', () => {
    const timers = handTimers();
    let lost = 0;
    const link = createLiveness(() => lost++, 1500, timers.setTimer, timers.clearTimer);

    link.disconnected();
    link.reset();
    expect(timers.waiting).toBe(false);

    timers.fire();
    expect(lost).toBe(0);
  });
});
