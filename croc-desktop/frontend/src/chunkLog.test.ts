import { describe, expect, it } from "vitest";
import { clampPage, fmtClock, fmtMicros, kindColor, pageCount, ratioPct, tagKey } from "./chunkLog";

describe("paging helpers", () => {
  it("pageCount covers every row and never drops below one page", () => {
    expect(pageCount(0, 100)).toBe(1);
    expect(pageCount(100, 100)).toBe(1);
    expect(pageCount(101, 100)).toBe(2);
    expect(pageCount(24644, 100)).toBe(247);
  });
  it("clampPage keeps the index inside the pages", () => {
    expect(clampPage(-3, 5)).toBe(0);
    expect(clampPage(99, 5)).toBe(4);
    expect(clampPage(2.9, 5)).toBe(2);
    expect(clampPage(NaN, 5)).toBe(0);
  });
});

describe("terminal log formatting", () => {
  it("fmtClock gives elapsed HH:MM:SS.mmm", () => {
    expect(fmtClock(13 * 3600000 + 5 * 60000 + 9007)).toBe("13:05:09.007");
    expect(fmtClock(0)).toBe("00:00:00.000");
    expect(fmtClock(-5)).toBe("00:00:00.000");
  });
  it("ratioPct is wire over raw", () => {
    expect(ratioPct(1000, 250)).toBe("25%");
    expect(ratioPct(1000, 1000)).toBe("100%");
    expect(ratioPct(0, 0)).toBe("-");
  });
  it("fmtMicros picks the unit", () => {
    expect(fmtMicros(850)).toBe("850 µs");
    expect(fmtMicros(1500)).toBe("1.50 ms");
    expect(fmtMicros(12400)).toBe("12.4 ms");
    expect(fmtMicros(2_500_000)).toBe("2.50 s");
    expect(fmtMicros(0)).toBe("0 µs");
  });
  it("kindColor is distinct per kind with a fallback", () => {
    expect(kindColor("switch")).not.toBe(kindColor("probe"));
    expect(kindColor("nope")).toBe("#d1d5db");
  });
  it("tagKey maps known tags only", () => {
    expect(tagKey("probe")).toBe("clog.tag.probe");
    expect(tagKey("")).toBe("");
    expect(tagKey("x")).toBe("");
  });
});
