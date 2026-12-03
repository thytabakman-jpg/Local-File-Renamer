"use strict";

// One active state read. Explicit refreshes during a read request one trailing
// read so callers awaiting a mutation observe state fetched after the mutation.
function createRefreshQueue(read, stopped) {
  let active, again = false;
  return function refresh() {
    if (stopped()) return Promise.resolve();
    if (active) {
      again = true;
      return active;
    }
    active = Promise.resolve().then(async () => {
      try {
        do {
          again = false;
          await read();
        } while (again && !stopped());
      } finally {
        active = undefined;
      }
    });
    return active;
  };
}

// Superseded reads cannot publish data or errors, even if abort arrives late.
function createLatestRead() {
  let active;
  return {
    begin(timeout = 5000) {
      active?.abort();
      const controller = new AbortController();
      active = controller;
      return {
        signal: AbortSignal.any([controller.signal, AbortSignal.timeout(timeout)]),
        current: () => active === controller && !controller.signal.aborted
      };
    },
    cancel() {
      active?.abort();
      active = undefined;
    }
  };
}
