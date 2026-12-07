import { describe, expect, it, vi } from "vitest";

// useTransfer pulls in api.ts, which reads window at import time
vi.stubGlobal("window", { location: { search: "" }, go: undefined, runtime: undefined });

const { beginTransfer, initialTransfer } = await import("./useTransfer");

describe("beginTransfer", () => {
  it("starts a fresh transfer in the connecting phase", () => {
    const t = beginTransfer(initialTransfer, "receive", "code");
    expect(t).toMatchObject({ direction: "receive", code: "code", phase: "connecting" });
  });

  it("keeps a terminal event that landed before the start call returned", () => {
    // the backend can fail in milliseconds; its error event reaches the UI
    // before StartReceive resolves, and must not be rolled back to "connecting"
    const failed = { ...initialTransfer, phase: "error" as const, error: "relay refused" };
    const t = beginTransfer(failed, "receive", "");
    expect(t.phase).toBe("error");
    expect(t.error).toBe("relay refused");
    expect(t.direction).toBe("receive");
  });

  it("keeps a cancelled or finished state the same way", () => {
    expect(beginTransfer({ ...initialTransfer, phase: "cancelled" }, "send", "c").phase).toBe(
      "cancelled"
    );
    const done = { ...initialTransfer, phase: "done" as const, result: { files: [] } };
    expect(beginTransfer(done as never, "send", "c").phase).toBe("done");
  });

  it("keeps a live phase that already arrived", () => {
    expect(beginTransfer({ ...initialTransfer, phase: "waiting" }, "send", "c").phase).toBe(
      "waiting"
    );
  });
});
