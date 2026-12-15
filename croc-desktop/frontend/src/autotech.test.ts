import { beforeAll, describe, expect, it, vi } from "vitest";
import type { TechniqueAdvice } from "./api";
import { createAdviceLoader, estimateSend, formatRepackSaving, nextAuto } from "./autotech";

type WailsApp = typeof import("./api").App;

// The stubs only exist with ?preview=1 in a browser, so fake that window
// before api.ts is first loaded.
let App: WailsApp;
beforeAll(async () => {
  vi.stubGlobal("window", { location: { search: "?preview=1" } });
  App = (await import("./api")).App;
});

describe("preview AnalyzeForTechnique", () => {
  it("recommends strong compression for text-like files", async () => {
    for (const f of ["a.log", "b.json", "c.csv", "d.sql", "e.html", "f.go"]) {
      const a = await App.AnalyzeForTechnique([`D:/x/${f}`]);
      expect(a.class).toBe("compressible");
      expect(a.tech.adaptive).toBe(true);
      expect(a.reason).not.toBe("");
    }
  });
  it("skips strong compression for already-compressed files", async () => {
    for (const f of ["a.zip", "b.mp4", "c.jpg", "d.7z"]) {
      const a = await App.AnalyzeForTechnique([`D:/x/${f}`]);
      expect(a.class).toBe("incompressible");
      expect(a.tech.zstdBest).toBe(false);
      expect(a.tech.entropySkip).toBe(true);
    }
  });
  it("treats wav and bmp as lightly compressible", async () => {
    for (const f of ["a.wav", "b.bmp"]) {
      const a = await App.AnalyzeForTechnique([`D:/x/${f}`]);
      expect(a.class).toBe("light");
      expect(a.tech.zstdBest).toBe(false);
    }
  });
  it("falls back to the defaults for no files or unknown types", async () => {
    const none = await App.AnalyzeForTechnique([]);
    expect(none.class).toBe("unknown");
    expect(none.tech.adaptive).toBe(true);
    const odd = await App.AnalyzeForTechnique(["D:/x/weird.xyz"]);
    expect(odd.class).toBe("unknown");
  });
});

const advice = (reason: string): TechniqueAdvice => ({
  tech: { adaptive: true, entropySkip: true, backoff: true, zstdBest: false, pipeline: false },
  class: "light",
  reason,
  linkMBps: 0,
  linkSource: "unknown",
  sampleRatio: 1,
  entropy: 7,
});

describe("nextAuto", () => {
  it("stays on for advice and turns off for manual choices", () => {
    expect(nextAuto(true, "advice")).toBe(true);
    expect(nextAuto(false, "advice")).toBe(false);
    expect(nextAuto(true, "manual")).toBe(false);
    expect(nextAuto(true, "preset")).toBe(false);
  });
});

describe("createAdviceLoader", () => {
  it("ignores an older answer that arrives after a newer one", async () => {
    const resolvers: Array<(a: TechniqueAdvice) => void> = [];
    const loader = createAdviceLoader(() => new Promise((r) => resolvers.push(r)));
    const seen: Array<string | null> = [];
    loader.load(["a"], (a) => seen.push(a?.reason ?? null));
    loader.load(["a", "b"], (a) => seen.push(a?.reason ?? null));
    resolvers[1](advice("new"));
    resolvers[0](advice("old"));
    await new Promise((r) => setTimeout(r, 0));
    expect(seen).toEqual(["new"]);
  });
  it("reports no advice for an empty list without asking the backend", () => {
    const fetchAdvice = vi.fn();
    const seen: Array<TechniqueAdvice | null> = [];
    createAdviceLoader(fetchAdvice).load([], (a) => seen.push(a));
    expect(seen).toEqual([null]);
    expect(fetchAdvice).not.toHaveBeenCalled();
  });
  it("reports no advice when the analysis fails", async () => {
    const seen: Array<TechniqueAdvice | null> = [];
    createAdviceLoader(() => Promise.reject(new Error("x"))).load(["a"], (a) => seen.push(a));
    await new Promise((r) => setTimeout(r, 0));
    expect(seen).toEqual([null]);
  });
  it("drops an answer after cancel", async () => {
    const seen: Array<TechniqueAdvice | null> = [];
    const loader = createAdviceLoader(() => Promise.resolve(advice("late")));
    loader.load(["a"], (a) => seen.push(a));
    loader.cancel();
    await new Promise((r) => setTimeout(r, 0));
    expect(seen).toEqual([]);
  });
});

describe("estimateSend", () => {
  const base = {
    tech: {} as never, class: "compressible" as const, reason: "", linkMBps: 10,
    linkSource: "", sampleRatio: 0.25, totalBytes: 100e6, entropy: 3,
  };
  it("computes saving and times", () => {
    const e = estimateSend(base)!;
    expect(e.wireBytes).toBe(25e6);
    expect(e.savedPct).toBe(75);
    expect(e.seconds).toBeCloseTo(2.5);
    expect(e.rawSeconds).toBeCloseTo(10);
  });
  it("has no time when the link is unknown and nothing for tiny/unknown", () => {
    expect(estimateSend({ ...base, linkMBps: 0 })!.seconds).toBeNull();
    expect(estimateSend({ ...base, class: "tiny" })).toBeNull();
    expect(estimateSend(null)).toBeNull();
  });
});

describe("formatRepackSaving", () => {
  it("formats savings >= 1 MB as ~X MB", () => {
    expect(formatRepackSaving(12 * 1024 * 1024)).toBe("~12 MB");
    expect(formatRepackSaving(1.4 * 1024 * 1024)).toBe("~1 MB");
  });
  it("returns null when saving is below 1 MB or missing", () => {
    expect(formatRepackSaving(512 * 1024)).toBeNull();
    expect(formatRepackSaving(0)).toBeNull();
    expect(formatRepackSaving(undefined)).toBeNull();
  });
});
