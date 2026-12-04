import type { TailnetState } from "./api";

type Name = TailnetState["state"];

/** relay address the other machine should type, or null when not reachable yet */
export function relayAddressFor(state: TailnetState, port = 9009): string | null {
  if (state.state !== "online" || !state.ip) return null;
  return state.ip.includes(":") ? `[${state.ip}]:${port}` : `${state.ip}:${port}`;
}

export function stateLabelKey(s: Name): string {
  return `tailnet.state.${s}`;
}

/** the Connect button needs a key and no join already in progress */
export function canConnect(state: Name, authKey: string, busy: boolean): boolean {
  if (busy) return false;
  if (state === "online" || state === "connecting") return false;
  return authKey.trim() !== "";
}
