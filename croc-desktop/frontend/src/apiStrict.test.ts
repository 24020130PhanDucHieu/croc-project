import { describe, expect, it } from "vitest";
import { App, AppStrict } from "./api";

// Without a Wails bridge the bindings reject. App falls back to preview
// defaults (fine for reading); AppStrict must reject so nothing writes those
// defaults back over the user's real settings.
describe("AppStrict", () => {
  it("does not fall back to preview defaults", async () => {
    await expect(App.GetSettings()).resolves.toHaveProperty("relayPassword");
    await expect(AppStrict.GetSettings()).rejects.toBeDefined();
  });
});
