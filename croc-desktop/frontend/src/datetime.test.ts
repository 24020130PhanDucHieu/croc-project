import { describe, expect, it } from "vitest";
import { formatWhen } from "./datetime";

describe("formatWhen", () => {
  const when = new Date(2026, 11, 5, 2, 7); // 5 December 2026, local time

  it("writes the day first, 24-hour clock, in Vietnamese", () => {
    const out = formatWhen(when, "vi");
    expect(out).toContain("05/12/2026");
    expect(out).toContain("02:07");
    expect(out).not.toMatch(/AM|PM/i);
  });

  it("follows the app language, not the browser's", () => {
    const out = formatWhen(when, "en-US");
    expect(out).toContain("12/05/2026");
    expect(out).toContain("02:07");
  });

  it("uses a two-digit year for dense tables", () => {
    const out = formatWhen(when, "vi", true);
    expect(out).toContain("05/12/26");
    expect(out).not.toContain("2026");
  });

  it("accepts the ISO strings the backend sends and survives garbage", () => {
    expect(formatWhen(when.toISOString(), "vi")).toContain("05/12/2026");
    expect(formatWhen("not a date", "vi")).toBe("—");
  });
});
