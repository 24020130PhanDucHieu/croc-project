import { describe, expect, it } from "vitest";
import { toSample } from "./useTransfer";
import { shouldAnimate } from "./topology";
import { createThemeSaver, normalizeTheme } from "./theme";
import { reloadOnState } from "./dashboard";
import type { ProgressPayload } from "./api";

const ev = (filename: string, filesDone: number, bytesDone: number): ProgressPayload => ({
  filename,
  bytesDone,
  bytesTotal: 1000,
  filesDone,
  filesTotal: 2,
});

describe("toSample across files", () => {
  it("keeps counting when two consecutive files share a name", () => {
    const a = toSample(undefined, null, ev("index.html", 0, 1000));
    const b = toSample(a, ev("index.html", 0, 1000), ev("index.html", 1, 300));
    expect(b.done).toBe(1300);
  });
  it("tracks progress within one file", () => {
    const a = toSample(undefined, null, ev("a.bin", 0, 200));
    const b = toSample(a, ev("a.bin", 0, 200), ev("a.bin", 0, 700));
    expect(b.done).toBe(700);
  });
});

describe("shouldAnimate", () => {
  const base = { active: true, pps: 5, hidden: false, onScreen: true, reduced: false };
  it("animates only when active, moving, visible and allowed", () => {
    expect(shouldAnimate(base)).toBe(true);
    expect(shouldAnimate({ ...base, onScreen: false })).toBe(false);
    expect(shouldAnimate({ ...base, hidden: true })).toBe(false);
    expect(shouldAnimate({ ...base, reduced: true })).toBe(false);
    expect(shouldAnimate({ ...base, pps: 0 })).toBe(false);
    expect(shouldAnimate({ ...base, active: false })).toBe(false);
  });
});

describe("normalizeTheme", () => {
  it("shows an unset theme as light, which is what is applied", () => {
    expect(normalizeTheme("")).toBe("light");
    expect(normalizeTheme(undefined)).toBe("light");
    expect(normalizeTheme("system")).toBe("light");
    expect(normalizeTheme("dark")).toBe("light");
  });
});

describe("createThemeSaver", () => {
  it("serialises saves so the last toggle wins", async () => {
    const stored = { theme: "dark" as string, relay: "keep" };
    const order: string[] = [];
    const get = () => new Promise<typeof stored>((r) => setTimeout(() => r({ ...stored }), 5));
    const save = (s: typeof stored) =>
      new Promise<void>((r) =>
        setTimeout(
          () => {
            order.push(s.theme);
            Object.assign(stored, s);
            r();
          },
          s.theme === "light" ? 30 : 1 // first save is the slow one
        )
      );
    const saveTheme = createThemeSaver(get, save);
    const p1 = saveTheme("light");
    const p2 = saveTheme("dark");
    await Promise.all([p1, p2]);
    expect(order).toEqual(["light", "dark"]);
    expect(stored.theme).toBe("dark");
    expect(stored.relay).toBe("keep");
  });
});

describe("reloadOnState", () => {
  it("reloads the recent list after a cancel", () => {
    expect(reloadOnState("cancelled")).toBe(true);
    expect(reloadOnState("transferring")).toBe(false);
  });
});
