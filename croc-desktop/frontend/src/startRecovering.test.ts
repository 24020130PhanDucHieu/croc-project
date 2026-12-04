import { describe, expect, it, vi } from "vitest";
import { BUSY_MESSAGE, StartBusyError, startRecovering } from "./startRecovering";

const busy = () => new Error("a transfer is already in progress");

describe("startRecovering", () => {
  it("starts normally when nothing is in the way", async () => {
    const start = vi.fn().mockResolvedValue("code");
    const cancel = vi.fn();
    expect(await startRecovering(start, cancel, async () => false, { canRecover: true })).toBe(
      "code"
    );
    expect(cancel).not.toHaveBeenCalled();
  });

  it("cancels a leftover transfer the UI knows nothing about, then retries", async () => {
    const start = vi.fn().mockRejectedValueOnce(busy()).mockResolvedValueOnce("code");
    const cancel = vi.fn();
    const running = vi.fn().mockResolvedValueOnce(true).mockResolvedValue(false);
    const out = await startRecovering(start, cancel, running, {
      canRecover: true,
      stepMs: 1,
      waitMs: 500,
    });
    expect(out).toBe("code");
    expect(cancel).toHaveBeenCalledTimes(1);
    expect(start).toHaveBeenCalledTimes(2);
  });

  it("never cancels a transfer the user can see running", async () => {
    const start = vi.fn().mockRejectedValue(busy());
    const cancel = vi.fn();
    await expect(
      startRecovering(start, cancel, async () => true, { canRecover: false })
    ).rejects.toBeInstanceOf(StartBusyError);
    expect(cancel).not.toHaveBeenCalled();
    expect(start).toHaveBeenCalledTimes(1);
  });

  it("gives up with a clear error when the old transfer will not stop", async () => {
    const start = vi.fn().mockRejectedValue(busy());
    const cancel = vi.fn();
    await expect(
      startRecovering(start, cancel, async () => true, {
        canRecover: true,
        stepMs: 1,
        waitMs: 20,
      })
    ).rejects.toThrow(BUSY_MESSAGE);
    expect(start).toHaveBeenCalledTimes(1);
  });

  it("passes other errors through untouched", async () => {
    const start = vi.fn().mockRejectedValue(new Error("code is too short"));
    const cancel = vi.fn();
    await expect(
      startRecovering(start, cancel, async () => false, { canRecover: true })
    ).rejects.toThrow("code is too short");
    expect(cancel).not.toHaveBeenCalled();
  });
});
