import { describe, expect, it } from "vitest";
import { resolveTheme } from "./theme";

describe("resolveTheme", () => {
  it("defaults to dark when unset", () => {
    expect(resolveTheme("", false)).toBe("dark");
    expect(resolveTheme(undefined, false)).toBe("dark");
  });
  it("honours explicit choices and the OS for system", () => {
    expect(resolveTheme("light", true)).toBe("light");
    expect(resolveTheme("dark", false)).toBe("dark");
    expect(resolveTheme("system", false)).toBe("light");
    expect(resolveTheme("system", true)).toBe("dark");
  });
});
