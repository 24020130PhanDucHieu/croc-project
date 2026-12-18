import { useEffect, useMemo, useState } from "react";
import { App as Backend, RecordedBenchmarks, formatBytes } from "../api";
import { compareRun, finalSpeedups, groupByKind } from "../benchmark";
import { BenchmarkModel } from "../useBenchmark";
import { useT } from "../i18n";
import SpeedupChart from "../components/SpeedupChart";
import CodecBar from "../components/CodecBar";
import ScenarioPanel from "./ScenarioPanel";
import { ScenarioModel } from "../useScenario";

const KINDS = ["text", "log", "alt", "mixed", "random", "zip"];
const RATES = [1, 10, 50, 100];
const SIZES = [4, 8, 16, 32];

function RunBar({
  label,
  done,
  total,
  variant,
}: {
  label: string;
  done: number;
  total: number;
  variant: "legacy" | "adaptive";
}) {
  const pct = total > 0 ? Math.min(100, (done / total) * 100) : 0;
  return (
    <div className="run-bar">
      <div className="progress-meta">
        <span>{label}</span>
        <span className="progress-bytes">{pct.toFixed(0)}%</span>
      </div>
      <div className="progress-track">
        <div className={`progress-fill run-fill-${variant}`} style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}

function RecordedSection({ data }: { data: RecordedBenchmarks }) {
  const t = useT();
  const [showTable, setShowTable] = useState(false);
  const rows = useMemo(() => finalSpeedups(data.final), [data]);
  const lit = useMemo(
    () => ({
      backoff: data.literature.filter((r) => r.technique === "backoff-entropy"),
      best: data.literature.filter((r) => r.technique === "zstd-best"),
    }),
    [data]
  );
  return (
    <>
      <section className="card">
        <header className="panel-head">
          <h3 className="panel-title">{t("bench.recordedTitle")}</h3>
        </header>
        <p className="hint">{t("bench.recordedHint")}</p>
        <SpeedupChart
          rows={rows.map((r) => ({
            ...r,
            detail: `${r.stockMBps} → ${r.adaptiveMBps} MB/s`,
          }))}
          ariaLabel={t("bench.recordedTitle")}
        />
        <button className="btn btn-ghost btn-sm" onClick={() => setShowTable((v) => !v)}>
          {showTable ? t("bench.hideTable") : t("bench.showTable")}
        </button>
        {showTable && (
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>{t("bench.colDataset")}</th>
                  <th>Mbps</th>
                  <th>{t("bench.colStock")}</th>
                  <th>{t("bench.colAdaptive")}</th>
                  <th>×</th>
                  <th>{t("bench.colWire")}</th>
                  <th>{t("bench.colReps")}</th>
                </tr>
              </thead>
              <tbody>
                {groupByKind(rows).flatMap((g) =>
                  g.rows.map((r) => (
                    <tr key={`${r.kind}-${r.rateMbps}`}>
                      <td>{t(`dataset.${r.kind}`)}</td>
                      <td>{r.rateMbps}</td>
                      <td>{r.stockMBps.toFixed(2)}</td>
                      <td>{r.adaptiveMBps.toFixed(2)}</td>
                      <td
                        className={
                          r.speedup >= 1.05 ? "cell-up" : r.speedup <= 0.95 ? "cell-down" : ""
                        }
                      >
                        {r.speedup.toFixed(2)}×
                      </td>
                      <td>{r.wireRatio.toFixed(2)}</td>
                      <td>{r.reps}</td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        )}
        <p className="source-note">
          {t("bench.source")} <code>{data.sources[0]}</code>
        </p>
      </section>

      <section className="card">
        <header className="panel-head">
          <h3 className="panel-title">{t("bench.litTitle")}</h3>
        </header>
        <p className="hint">{t("bench.litHint")}</p>
        <div className="lit-grid">
          <div>
            <h4 className="lit-head">{t("bench.litBackoff")}</h4>
            <p className="hint">{t("bench.litBackoffSub")}</p>
            <SpeedupChart rows={lit.backoff} ariaLabel={t("bench.litBackoff")} />
          </div>
          <div>
            <h4 className="lit-head">{t("bench.litBest")}</h4>
            <p className="hint">{t("bench.litBestSub")}</p>
            <SpeedupChart rows={lit.best} ariaLabel={t("bench.litBest")} />
          </div>
        </div>
        <p className="source-note">
          {t("bench.source")} <code>{data.sources.slice(1).join(", ")}</code>
        </p>
      </section>
    </>
  );
}

function RunSection({ bench }: { bench: BenchmarkModel }) {
  const t = useT();
  const [kind, setKind] = useState("text");
  const [rate, setRate] = useState(10);
  const [size, setSize] = useState(8);
  const running = bench.phase === "running";
  const cmp = compareRun(bench.results);
  const p = bench.params;

  return (
    <section className="card">
      <header className="panel-head">
        <h3 className="panel-title">{t("bench.runTitle")}</h3>
        {running && <span className="badge badge-live">{t("compress.live")}</span>}
      </header>
      <p className="hint">{t("bench.runHint")}</p>
      <div className="run-form">
        <label className="field">
          <span className="field-label">{t("bench.dataset")}</span>
          <select
            className="input"
            value={kind}
            disabled={running}
            onChange={(e) => setKind(e.target.value)}
          >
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
        <label className="field">
          <span className="field-label">{t("bench.size")}</span>
          <select
            className="input"
            value={size}
            disabled={running}
            onChange={(e) => setSize(Number(e.target.value))}
          >
            {SIZES.map((s) => (
              <option key={s} value={s}>
                {s} MB
              </option>
            ))}
          </select>
        </label>
      </div>
      <p className="hint">{t("bench.estimate", { s: Math.round((size * 8 * 2) / rate) + 4 })}</p>
      <div className="btn-row btn-row-start">
        {running ? (
          <button className="btn btn-ghost" onClick={bench.cancel}>
            {t("common.cancel")}
          </button>
        ) : (
          <button className="btn btn-primary" onClick={() => bench.run(kind, rate, size)}>
            {t("bench.run")}
          </button>
        )}
      </div>

      {(running || bench.results.length > 0) && (
        <div className="run-bars">
          {(["legacy", "adaptive"] as const).map((v) => {
            const pr = bench.progress[v];
            const finished = bench.results.find((r) => r.variant === v);
            return (
              <RunBar
                key={v}
                variant={v}
                label={t(`bench.variant.${v}`)}
                done={finished ? 1 : (pr?.bytesDone ?? 0)}
                total={finished ? 1 : (pr?.bytesTotal ?? 0)}
              />
            );
          })}
        </div>
      )}

      {bench.phase === "error" && bench.error && <p className="error-text">{bench.error}</p>}

      {cmp && p && (
        <div className="result-card">
          <div className="result-head">
            <span className="result-title">
              {t("bench.resultTitle", {
                dataset: t(`dataset.${p.kind}`),
                rate: p.rateMbps,
                size: p.sizeMB,
              })}
            </span>
            <span className={cmp.bothHashOk ? "badge badge-ok" : "badge badge-err"}>
              {cmp.bothHashOk ? t("bench.hashOk") : t("bench.hashBad")}
            </span>
          </div>
          <div className="stats-grid">
            <div className="stat stat-accent">
              <span className="stat-label">{t("bench.faster")}</span>
              <span className="stat-value">{cmp.speedup.toFixed(2)}×</span>
              <span className="stat-sub">
                {cmp.legacy.seconds.toFixed(2)} s → {cmp.adaptive.seconds.toFixed(2)} s
              </span>
            </div>
            <div className="stat">
              <span className="stat-label">{t("bench.throughput")}</span>
              <span className="stat-value">{cmp.adaptive.mbps.toFixed(2)}</span>
              <span className="stat-sub">
                MB/s · {t("bench.variant.legacy")} {cmp.legacy.mbps.toFixed(2)}
              </span>
            </div>
            <div className="stat">
              <span className="stat-label">{t("bench.wireSaved")}</span>
              <span className="stat-value">{cmp.savedPct}%</span>
              <span className="stat-sub">
                {formatBytes(cmp.legacy.wireBytes)} → {formatBytes(cmp.adaptive.wireBytes)}
              </span>
            </div>
          </div>
          {cmp.adaptive.codecMix && (
            <div className="panel-block">
              <span className="panel-label">{t("bench.adaptiveMix")}</span>
              <CodecBar mix={cmp.adaptive.codecMix} />
            </div>
          )}
          <p className="source-note">{t("bench.runNote")}</p>
        </div>
      )}
    </section>
  );
}

export default function BenchmarkView({
  bench,
  scenario,
}: {
  bench: BenchmarkModel;
  scenario: ScenarioModel;
}) {
  const t = useT();
  const [data, setData] = useState<RecordedBenchmarks | null>(null);
  const [loadError, setLoadError] = useState(false);
  useEffect(() => {
    Backend.GetRecordedBenchmarks()
      .then(setData)
      .catch(() => setLoadError(true));
  }, []);
  return (
    <div className="view view-wide">
      <h2 className="view-title">{t("bench.title")}</h2>
      <p className="view-lead">{t("bench.lead")}</p>
      <RunSection bench={bench} />
      <ScenarioPanel scenario={scenario} />
      {data ? (
        <RecordedSection data={data} />
      ) : (
        loadError && <p className="hint">{t("bench.unavailable")}</p>
      )}
    </div>
  );
}
