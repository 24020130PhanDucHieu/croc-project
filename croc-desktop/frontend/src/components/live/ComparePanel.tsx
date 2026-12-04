import { useEffect, useState } from "react";
import {
  App as Backend,
  BenchProgress,
  CompareResult,
  TechniquePreset,
  formatBytes,
  onEvent,
} from "../../api";
import { rankRuns } from "../../compare";
import { useT } from "../../i18n";

const RATES = [1, 10, 50, 100];
const KINDS = ["text", "log", "alt", "random"];
const BASELINE = "croc-goc";

type Phase = "idle" | "running" | "done" | "error";

/**
 * Compares technique presets on the file chosen above (first 64 MB) or on a
 * sample dataset: every preset sends the same data through a local relay
 * behind a throttled link, and the hashes are checked.
 */
export default function ComparePanel({ paths }: { paths: string[] }) {
  const t = useT();
  const [presets, setPresets] = useState<TechniquePreset[]>([]);
  const [picked, setPicked] = useState<string[]>([BASELINE, "toi-uu"]);
  const [rate, setRate] = useState(10);
  // null = no explicit choice: the chosen file if there is one, else the text sample
  const [picked_, setSourcePick] = useState<string | null>(null);
  const [phase, setPhase] = useState<Phase>("idle");
  const [progress, setProgress] = useState<Record<string, BenchProgress>>({});
  const [results, setResults] = useState<CompareResult[]>([]);
  const [error, setError] = useState<string | null>(null);
  const hasFile = paths.length > 0;
  const source = picked_ === "file" && !hasFile ? "text" : (picked_ ?? (hasFile ? "file" : "text"));
  const setSource = setSourcePick;
  const useFile = hasFile && source === "file";

  useEffect(() => {
    Backend.GetTechniquePresets()
      .then(setPresets)
      .catch(() => setPresets([]));
  }, []);
  useEffect(() => {
    const offs = [
      onEvent<BenchProgress>("compare:progress", (p) =>
        setProgress((x) => ({ ...x, [p.variant]: p }))
      ),
      onEvent<CompareResult>("compare:result", (r) =>
        setResults((x) => [...x.filter((y) => y.preset !== r.preset), r])
      ),
      onEvent<CompareResult[]>("compare:done", () => setPhase("done")),
      onEvent<string>("compare:error", (e) => {
        setError(e);
        setPhase("error");
      }),
    ];
    return () => offs.forEach((off) => off());
  }, []);

  const toggle = (id: string) =>
    setPicked((p) => (p.includes(id) ? p.filter((x) => x !== id) : [...p, id]));
  const running = phase === "running";
  const run = async () => {
    setError(null);
    setResults([]);
    setProgress({});
    setPhase("running");
    // keep the order the presets are listed in, not the order they were ticked
    const ids = presets.map((p) => p.id).filter((id) => picked.includes(id));
    try {
      await Backend.RunCompare(useFile ? paths : [], useFile ? "" : source, rate, 8, ids);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setPhase("error");
    }
  };
  const ranked = rankRuns(results, BASELINE);
  const maxX = Math.max(1, ...ranked.map((r) => r.speedup));
  const order = presets.map((p) => p.id).filter((id) => picked.includes(id));

  return (
    <details className="card disclosure" open={running || results.length > 0}>
      <summary className="disclosure-summary">
        <h3 className="panel-title">{t("cmp.title")}</h3>
        {running && <span className="badge badge-live">{t("compress.live")}</span>}
      </summary>
      <p className="hint">{t("cmp.lead")}</p>
      <div className="chips">
        {presets.map((p) => (
          <button
            key={p.id}
            type="button"
            disabled={running}
            className={picked.includes(p.id) ? "chip chip-on" : "chip"}
            title={p.desc}
            onClick={() => toggle(p.id)}
          >
            {picked.includes(p.id) ? "✓ " : ""}
            {p.name}
          </button>
        ))}
      </div>
      <div className="run-form">
        <label className="field">
          <span className="field-label">{t("cmp.source")}</span>
          <select
            className="input"
            value={source}
            disabled={running}
            onChange={(e) => setSource(e.target.value)}
          >
            {hasFile && <option value="file">{t("cmp.chosenFile")}</option>}
            {KINDS.map((k) => (
              <option key={k} value={k}>
                {t(`dataset.${k}`)}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          <span className="field-label">{t("bench.bandwidth")}</span>
          <select
            className="input"
            value={rate}
            disabled={running}
            onChange={(e) => setRate(Number(e.target.value))}
          >
            {RATES.map((r) => (
              <option key={r} value={r}>
                {r} Mbps
              </option>
            ))}
          </select>
        </label>
      </div>
      <p className="hint">{useFile ? t("cmp.fileNote") : t("cmp.datasetNote")}</p>
      <div className="btn-row">
        {running ? (
          <button className="btn btn-ghost" onClick={() => Backend.CancelBenchmark()}>
            {t("common.cancel")}
          </button>
        ) : (
          <button
            className="btn btn-ghost"
            disabled={picked.length < 2 || presets.length === 0}
            onClick={run}
          >
            {t("cmp.run")}
          </button>
        )}
      </div>
      {picked.length < 2 && <p className="hint">{t("cmp.needTwo")}</p>}

      {(running || results.length > 0) && (
        <div className="run-bars">
          {order.map((id) => {
            const p = presets.find((x) => x.id === id);
            const done = results.find((r) => r.preset === id);
            const pr = progress[id];
            const pct = done
              ? 100
              : pr && pr.bytesTotal > 0
                ? (pr.bytesDone / pr.bytesTotal) * 100
                : 0;
            return (
              <div className="run-bar" key={id}>
                <div className="progress-meta">
                  <span>{p?.name ?? id}</span>
                  <span className="progress-bytes">{pct.toFixed(0)}%</span>
                </div>
                <div className="progress-track">
                  <div
                    className={`progress-fill ${id === BASELINE ? "run-fill-legacy" : "run-fill-adaptive"}`}
                    style={{ width: `${pct}%` }}
                  />
                </div>
              </div>
            );
          })}
        </div>
      )}
      {phase === "error" && error && <p className="error-text">{error}</p>}

      {ranked.length > 0 && (
        <div className="table-wrap">
          <table className="data-table mon-table">
            <thead>
              <tr>
                <th>{t("cmp.preset")}</th>
                <th>{t("cmp.time")}</th>
                <th>MB/s</th>
                <th>{t("cmp.wire")}</th>
                <th>{t("cmp.faster")}</th>
                <th>{t("cmp.saved")}</th>
                <th>SHA-256</th>
              </tr>
            </thead>
            <tbody>
              {ranked.map((r) => (
                <tr key={r.preset} className={r.best ? "ctl-best" : ""}>
                  <td>{r.label}</td>
                  <td>{r.seconds.toFixed(2)} s</td>
                  <td>{r.mbps.toFixed(2)}</td>
                  <td>{formatBytes(r.wireBytes)}</td>
                  <td>
                    <span className="cmp-x">{r.speedup.toFixed(2)}×</span>
                    <span className="proof-bar cmp-bar">
                      <span style={{ width: `${(r.speedup / maxX) * 100}%` }} />
                    </span>
                  </td>
                  <td>{r.savedPct}%</td>
                  <td>{r.hashOk ? "✓" : "✗"}</td>
                </tr>
              ))}
            </tbody>
          </table>
          <p className="source-note">
            {ranked[0].truncated ? `${t("cmp.truncated")} ` : ""}
            {t("bench.runNote")}
          </p>
        </div>
      )}
    </details>
  );
}
