import { describe, expect, it, vi } from "vitest";
import { isLocalRelayError, switchToPublicRelay } from "./relayError";

describe("relayError", () => {
  it("recognises the backend's local-relay error", () => {
    expect(
      isLocalRelayError(
        new Error("relay-local-not-running: the relay at 127.0.0.1:9009 is not running")
      )
    ).toBe(true);
    expect(isLocalRelayError("relay-local-not-running: x")).toBe(true);
    expect(isLocalRelayError(new Error("a transfer is already in progress"))).toBe(false);
    expect(isLocalRelayError(undefined)).toBe(false);
  });

  it("saves the public relay with a port, keeping other settings", async () => {
    const save = vi.fn().mockResolvedValue(undefined);
    await switchToPublicRelay({
      GetSettings: async () => ({ relayAddress: "127.0.0.1:9009", language: "vi" }),
      SaveSettings: save,
      GetAppInfo: async () => ({ defaultRelay: "croc.schollz.com" }),
    });
    expect(save).toHaveBeenCalledWith({ relayAddress: "croc.schollz.com:9009", language: "vi" });
  });
});
