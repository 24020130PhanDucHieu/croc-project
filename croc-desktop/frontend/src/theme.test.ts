import { describe, expect, it } from "vitest";
import { resolveTheme } from "./theme";

describe("resolveTheme", () => {
  it("is always light, whatever was stored", () => {
    for (const v of ["", undefined, "light", "dark", "system"] as const) {
      expect(resolveTheme(v, true)).toBe("light");
      expect(resolveTheme(v, false)).toBe("light");
    }
  });
});
