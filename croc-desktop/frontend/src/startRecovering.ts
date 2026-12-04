export const BUSY_MESSAGE = "another transfer is still running";

/** The backend refused to start because a transfer is still running. */
export class StartBusyError extends Error {
  constructor() {
    super(BUSY_MESSAGE);
    this.name = "StartBusyError";
  }
}

const isBusy = (e: unknown) => String((e as Error)?.message ?? e).includes("already in progress");

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

/**
 * Runs a start call. When the backend says a transfer is already in progress:
 *  - if the screen shows no transfer (canRecover), the backend one is a leftover
 *    (declined, stuck or cancelled but still unwinding): cancel it, wait for it
 *    to finish and start again once;
 *  - otherwise a transfer the user can see is running, and it is never
 *    cancelled on their behalf.
 * Either way a still-busy backend ends in StartBusyError, not a raw message.
 */
export async function startRecovering<T>(
  start: () => Promise<T>,
  cancel: () => unknown,
  isRunning: () => Promise<boolean>,
  opts: { canRecover: boolean; waitMs?: number; stepMs?: number }
): Promise<T> {
  try {
    return await start();
  } catch (e) {
    if (!isBusy(e)) throw e;
    if (!opts.canRecover) throw new StartBusyError();
  }
  await cancel();
  const stepMs = opts.stepMs ?? 100;
  const deadline = Date.now() + (opts.waitMs ?? 5000);
  while (await isRunning()) {
    if (Date.now() >= deadline) throw new StartBusyError();
    await sleep(stepMs);
  }
  try {
    return await start();
  } catch (e) {
    throw isBusy(e) ? new StartBusyError() : e;
  }
}
