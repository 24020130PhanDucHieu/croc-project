import { describe, expect, it } from "vitest";
import { laneModel } from "./topology";
import type { Sample } from "./compression";

const s = (
  t: number,
  raw: number,
  wire: number,
  mix: Record<string, number> = {},
  done = raw
): Sample => ({
  t,
  raw,
  wire,
  done,
  mix,
});

describe("laneModel", () => {
  it("is idle with no samples", () => {
    const m = laneModel([], "idle");
    expect(m.state).toBe("idle");
    expect(m.rawBps).toBe(0);
    expect(m.packetsPerSec).toBe(0);
  });
  it("maps waiting and connecting phases to connecting", () => {
    expect(laneModel([], "connecting").state).toBe("connecting");
    expect(laneModel([], "waiting").state).toBe("connecting");
  });
  it("narrows the wire side by wire/raw and colours by the last interval", () => {
    const m = laneModel(
      [
        s(0, 0, 0, {}),
        s(1000, 8e6, 4e6, { zstd: 6e6, s2: 2e6 }),
        s(2000, 16e6, 6e6, { zstd: 6e6, s2: 2e6, "zstd-best": 8e6 }),
      ],
      "transferring"
    );
    expect(m.state).toBe("active");
    expect(m.narrowing).toBeCloseTo(6 / 16);
    expect(new Set(m.colors)).toEqual(new Set(["zstd-best"]));
    expect(m.colors).toHaveLength(10);
    expect(m.packetsPerSec).toBeGreaterThan(0);
    expect(m.packetsPerSec).toBeLessThanOrEqual(12);
  });
  it("has no narrowing or colours without adaptive data", () => {
    const m = laneModel([s(0, 0, 0, {}, 0), s(1000, 0, 0, {}, 5e6)], "transferring");
    expect(m.narrowing).toBe(1);
    expect(m.colors).toEqual([]);
    expect(m.rawBps).toBeCloseTo(5e6);
  });
  it("stops packets at zero rate and maps done/error", () => {
    expect(laneModel([s(0, 5, 5), s(1000, 5, 5)], "transferring").packetsPerSec).toBe(0);
    expect(laneModel([], "done").state).toBe("done");
    expect(laneModel([], "error").state).toBe("error");
  });
});
