import { describe, expect, it } from "vitest";
import { clampPage, pageCount } from "./chunkLog";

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
