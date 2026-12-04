import { beforeAll, describe, expect, it, vi } from "vitest";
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
