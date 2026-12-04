import { describe, expect, it } from "vitest";
import { App, TailnetState } from "./api";
import { canConnect, relayAddressFor, stateLabelKey } from "./tailnet";

const st = (state: TailnetState["state"], ip = ""): TailnetState => ({
  state,
  ip,
  hostname: "may-a",
  error: "",
});

describe("relayAddressFor", () => {
  it("gives the address the other machine must use once online", () => {
    expect(relayAddressFor(st("online", "100.64.0.5"))).toBe("100.64.0.5:9009");
    expect(relayAddressFor(st("online", "100.64.0.5"), 9010)).toBe("100.64.0.5:9010");
  });
  it("gives nothing while offline, connecting, failed or without an IP", () => {
    expect(relayAddressFor(st("off"))).toBeNull();
    expect(relayAddressFor(st("connecting"))).toBeNull();
    expect(relayAddressFor(st("error"))).toBeNull();
    expect(relayAddressFor(st("online", ""))).toBeNull();
  });
  it("brackets an IPv6 address", () => {
    expect(relayAddressFor(st("online", "fd7a:115c:a1e0::1"))).toBe("[fd7a:115c:a1e0::1]:9009");
  });
});

describe("stateLabelKey", () => {
  it("has one i18n key per state", () => {
    expect(stateLabelKey("off")).toBe("tailnet.state.off");
    expect(stateLabelKey("connecting")).toBe("tailnet.state.connecting");
    expect(stateLabelKey("online")).toBe("tailnet.state.online");
    expect(stateLabelKey("error")).toBe("tailnet.state.error");
  });
});

describe("canConnect", () => {
  it("needs a key and no connection in progress", () => {
    expect(canConnect("off", "tskey-auth-x", false)).toBe(true);
    expect(canConnect("error", "tskey-auth-x", false)).toBe(true);
    expect(canConnect("off", "   ", false)).toBe(false);
    expect(canConnect("online", "tskey-auth-x", false)).toBe(false);
    expect(canConnect("connecting", "tskey-auth-x", false)).toBe(false);
    expect(canConnect("off", "tskey-auth-x", true)).toBe(false);
  });
  it("lets a failed join be retried without retyping the key", () => {
    expect(canConnect("error", "", false)).toBe(true);
    expect(canConnect("off", "", false)).toBe(false);
  });
});

describe("preview backend", () => {
  it("starts off and goes online with the demo address after connecting", async () => {
    expect((await App.GetTailnetState()).state).toBe("off");
    await App.TailnetConnect("tskey-auth-demo", "demo");
    const s = await App.GetTailnetState();
    expect(s.state).toBe("online");
    expect(s.ip).toMatch(/^100\./);
    await App.TailnetDisconnect();
    expect((await App.GetTailnetState()).state).toBe("off");
  });
});
