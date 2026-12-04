import { useEffect, useState } from "react";
import { App as Backend, RelayState, onEvent } from "../api";
import { useT } from "../i18n";
import TailnetPanel from "../components/relay/TailnetPanel";

function errMsg(e: unknown): string {
  if (e instanceof Error) return e.message;
  return String(e);
}

export default function RelayView() {
  const t = useT();
  const [ports, setPorts] = useState("9009,9010,9011,9012,9013");
  const [password, setPassword] = useState("");
  const [state, setState] = useState<RelayState>({ running: false });
  const [error, setError] = useState<string | null>(null);
  const [lan, setLan] = useState<string[]>([]);
  useEffect(() => {
    Backend.GetLanAddresses()
      .then((a) => setLan(a ?? []))
      .catch(() => setLan([]));
  }, []);

  useEffect(() => {
    Backend.GetRelayState()
      .then(setState)
      .catch(() => {});
    return onEvent<RelayState>("relay:state", (s) => {
      setState(s);
      if (s.error) setError(s.error);
    });
  }, []);

  const toggle = async () => {
    setError(null);
    try {
      if (state.running) {
        await Backend.StopRelay();
        setState({ running: false });
      } else {
        const list = ports
          .split(",")
          .map((p) => p.trim())
          .filter(Boolean);
        await Backend.StartRelay(list, password);
      }
    } catch (e) {
      setError(errMsg(e));
    }
  };

  const firstPort = (state.ports?.[0] ?? ports.split(",")[0] ?? "").trim();
  const addrs =
    lan.length > 0 ? lan.map((ip) => `${ip}:${firstPort}`) : [`<ip-máy-này>:${firstPort}`];

  return (
    <div className="view">
      <h2 className="view-title">{t("relay.title")}</h2>
      <section className="card" aria-labelledby="relay-local">
        <header className="panel-head">
          <h3 id="relay-local" className="panel-title">
            {t("relay.localTitle")}
          </h3>
          <div className="relay-status">
            <span className={`dot ${state.running ? "dot-on" : "dot-off"}`} />
            <span className="status">
              {state.running ? t("relay.running") : t("relay.stopped")}
            </span>
            {state.running && <span className="relay-ports">{state.ports?.join(", ")}</span>}
          </div>
        </header>
        {state.running && <p className="hint">{t("relay.hint")}</p>}
        {state.running && (
          <ul className="relay-addrs">
            {addrs.map((a) => (
              <li key={a}>
                <code>{a}</code>
              </li>
            ))}
          </ul>
        )}
        {state.running && <p className="hint">{t("relay.otherMachine")}</p>}

        <label className="field">
          <span className="field-label">{t("relay.portsLabel")}</span>
          <input
            className="input"
            value={ports}
            disabled={state.running}
            onChange={(e) => setPorts(e.target.value)}
          />
        </label>

        <label className="field">
          <span className="field-label">{t("relay.passwordLabel")}</span>
          <input
            className="input"
            type="password"
            value={password}
            disabled={state.running}
            onChange={(e) => setPassword(e.target.value)}
          />
        </label>

        {error && <p className="error-text">{error}</p>}

        <div className="card-actions">
          <button
            className={`btn ${state.running ? "btn-danger" : "btn-primary"}`}
            onClick={toggle}
          >
            {state.running ? t("relay.stop") : t("relay.start")}
          </button>
        </div>
      </section>

      <TailnetPanel />
    </div>
  );
}
