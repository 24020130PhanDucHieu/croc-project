/** Prefix of the backend error returned when the configured relay is on this
 *  machine but not running (see relay_preflight.go). */
export const LOCAL_RELAY_DOWN = "relay-local-not-running";

export function isLocalRelayError(e: unknown): boolean {
  const msg = e instanceof Error ? e.message : String(e ?? "");
  return msg.includes(LOCAL_RELAY_DOWN);
}

interface RelayBackend<S extends { relayAddress: string }> {
  GetSettings(): Promise<S>;
  SaveSettings(s: S): Promise<unknown>;
  GetAppInfo(): Promise<{ defaultRelay: string }>;
}

/** Saves the public default relay as the relay to use. Called only from an
 *  explicit click: a saved setting is never changed silently. */
export async function switchToPublicRelay<S extends { relayAddress: string }>(
  backend: RelayBackend<S>
): Promise<void> {
  const [settings, info] = await Promise.all([backend.GetSettings(), backend.GetAppInfo()]);
  const addr = info.defaultRelay.includes(":") ? info.defaultRelay : `${info.defaultRelay}:9009`;
  await backend.SaveSettings({ ...settings, relayAddress: addr });
}
