import { useCallback, useEffect, useState } from "react";
import { App as Backend, TailnetState } from "../../api";
import { canConnect, relayAddressFor, stateLabelKey } from "../../tailnet";
import { useT } from "../../i18n";

const OFF: TailnetState = { state: "off", ip: "", hostname: "", error: "" };

function errMsg(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

/**
 * Joins the app to a Tailscale network without installing Tailscale. The auth
 * key lives only in this field: it is cleared once the join succeeds and is
 * never saved by the frontend.
 */
export default function TailnetPanel() {
  const t = useT();
  const [state, setState] = useState<TailnetState>(OFF);
  const [authKey, setAuthKey] = useState("");
  const [hostname, setHostname] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const refresh = useCallback(() => {
    Backend.GetTailnetState()
      .then(setState)
      .catch(() => {});
  }, []);
  useEffect(refresh, [refresh]);
  // the app may be rejoining from a saved identity in the background
  useEffect(() => {
    if (state.state !== "connecting") return;
    const id = setInterval(refresh, 1500);
    return () => clearInterval(id);
  }, [state.state, refresh]);

  const connect = async () => {
    setBusy(true);
    setError(null);
    setState((s) => ({ ...s, state: "connecting", error: "" }));
    try {
      await Backend.TailnetConnect(authKey, hostname);
      setAuthKey("");
    } catch (e) {
      setError(errMsg(e));
    } finally {
      setBusy(false);
      refresh();
    }
  };
  const disconnect = async () => {
    setError(null);
    await Backend.TailnetDisconnect().catch((e) => setError(errMsg(e)));
    refresh();
  };

  const addr = relayAddressFor(state);
  const copy = async () => {
    if (!addr) return;
    try {
      await navigator.clipboard.writeText(addr);
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      /* clipboard unavailable: the address is shown above anyway */
    }
  };
  const online = state.state === "online";
  const shownError = error ?? (state.state === "error" ? state.error : null);

  return (
    <section className="card tailnet" aria-label={t("tailnet.title")}>
      <header className="panel-head">
        <h3 className="panel-title">{t("tailnet.title")}</h3>
        <span className="relay-status">
          <span className={`dot ${online ? "dot-on" : "dot-off"}`} />
          <span className="status">{t(stateLabelKey(state.state))}</span>
        </span>
      </header>
      <p className="hint">{t("tailnet.lead")}</p>

      {online ? (
        <>
          <p className="hint">{t("tailnet.ip")}</p>
          <ul className="relay-addrs">
            <li>
              <code>{state.ip}</code>
              {state.hostname && <span className="hint"> · {state.hostname}</span>}
            </li>
          </ul>
          {addr && (
            <div className="btn-row btn-row-start">
              <code>{addr}</code>
              <button className="btn btn-ghost btn-sm" onClick={copy}>
                {copied ? t("tailnet.copied") : t("tailnet.copyAddr")}
              </button>
            </div>
          )}
          <p className="hint">{t("tailnet.relayHint")}</p>
          <div className="card-actions">
            <button className="btn btn-danger" onClick={disconnect}>
              {t("tailnet.disconnect")}
            </button>
          </div>
        </>
      ) : (
        <>
          <label className="field">
            <span className="field-label">{t("tailnet.keyLabel")}</span>
            <input
              className="input"
              type="password"
              autoComplete="off"
              spellCheck={false}
              value={authKey}
              placeholder={t("tailnet.keyPlaceholder")}
              onChange={(e) => setAuthKey(e.target.value)}
            />
          </label>
          <label className="field">
            <span className="field-label">{t("tailnet.hostLabel")}</span>
            <input
              className="input"
              value={hostname}
              onChange={(e) => setHostname(e.target.value)}
            />
          </label>
          <p className="hint">{t("tailnet.keyNote")}</p>
          {shownError && <p className="error-text">{shownError}</p>}
          <div className="card-actions">
            <button
              className="btn btn-primary"
              disabled={!canConnect(state.state, authKey, busy)}
              onClick={connect}
            >
              {busy || state.state === "connecting"
                ? t("tailnet.connecting")
                : t("tailnet.connect")}
            </button>
          </div>
        </>
      )}
    </section>
  );
}
