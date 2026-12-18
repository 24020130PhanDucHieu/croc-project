import { useEffect, useMemo, useState } from "react";
import { App as Backend, ScenarioCatalog, ScenarioLink, ScenarioVariant, formatBytes } from "../api";
import { useT } from "../i18n";
import CodecBar from "../components/CodecBar";
import { ScenarioModel } from "../useScenario";
import {
  allHashOk,
  describeRate,
  estimateSeconds,
  isFolderKind,
  needsFolder,
  normalizeMix,
  scenarioRows,
} from "../scenario";

const SIZES = [2, 4, 8, 16];
const DEFAULT_VARIANTS = ["legacy", "adapt-v2"];

/** The backend names are Vietnamese; other languages may supply their own. */
function useNamed() {
  const t = useT();
  return (kind: "link" | "variant", id: string, fallback: string) => {
    const key = `scn.${kind}.${id}`;
    const label = t(key);
    return label === key ? fallback : label;
  };
}

function Bar({ label, pct, live }: { label: string; pct: number; live: boolean }) {
  return (
    <div className="run-bar">
      <div className="progress-meta">
        <span>{label}</span>
        <span className="progress-bytes">{pct.toFixed(0)}%</span>
      </div>
      <div className="progress-track">
        <div
          className={`progress-fill run-fill-adaptive${live ? "" : " run-fill-idle"}`}
          style={{ width: `${pct}%` }}
        />
      </div>
    </div>
  );
}

/**
 * Scenario benchmark: pick an emulated link (rate, latency, changing rate),
 * a dataset and the engines to compare, then see each engine's time, bytes on
 * the wire and integrity check side by side.
 */
export default function ScenarioPanel({ scenario }: { scenario: ScenarioModel }) {
  const t = useT();
  const named = useNamed();
  const [catalog, setCatalog] = useState<ScenarioCatalog | null>(null);
  const [loadError, setLoadError] = useState(false);
  const [linkId, setLinkId] = useState("10m");
  const [kind, setKind] = useState("text");
  const [size, setSize] = useState(8);
  const [picked, setPicked] = useState<string[]>(DEFAULT_VARIANTS);

  useEffect(() => {
    Backend.GetScenarios()
      .then(setCatalog)
      .catch(() => setLoadError(true));
  }, []);

  const running = scenario.phase === "running";
  const link: ScenarioLink | undefined = catalog?.links.find((l) => l.id === linkId);
  const chosen: ScenarioVariant[] = useMemo(
    () => (catalog ? catalog.variants.filter((v) => picked.includes(v.id)) : []),
    [catalog, picked]
  );
  const rows = useMemo(() => scenarioRows(scenario.results), [scenario.results]);
  const variantName = (id: string) => {
    const v = catalog?.variants.find((x) => x.id === id);
    return named("variant", id, v?.name ?? id);
  };

  if (!catalog) {
    return (
      <section className="card">
        <header className="panel-head">
          <h3 className="panel-title">{t("scn.title")}</h3>
        </header>
        <p className="hint">{loadError ? t("scn.unavailable") : t("common.loading")}</p>
      </section>
    );
  }

  const toggle = (id: string) =>
    setPicked((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  const bundleWithoutFolder = chosen.some(needsFolder) && !isFolderKind(kind);
  const p = scenario.params;
  const showBars = running || scenario.results.length > 0;
  const barVariants = p ? p.variants : [];

  return (
    <section className="card">
      <header className="panel-head">
        <h3 className="panel-title">{t("scn.title")}</h3>
        {running && <span className="badge badge-live">{t("compress.live")}</span>}
      </header>
      <p className="hint">{t("scn.hint")}</p>
      <div className="run-form">
        <label className="field">
          <span className="field-label">{t("scn.link")}</span>
          <select
            className="input"
            value={linkId}
            disabled={running}
            onChange={(e) => setLinkId(e.target.value)}
          >
            {catalog.links.map((l) => (
              <option key={l.id} value={l.id}>
                {named("link", l.id, l.name)}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          <span className="field-label">{t("bench.dataset")}</span>
          <select
            className="input"
            value={kind}
            disabled={running}
            onChange={(e) => setKind(e.target.value)}
          >
            {catalog.kinds.map((k) => (
              <option key={k} value={k}>
                {t(`dataset.${k}`)}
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
      {link && (
        <p className="hint scn-link-note">
          <strong>{describeRate(link)}</strong>
          {link.rttMs > 0 ? ` · RTT ${link.rttMs} ms` : ""}
          {" — "}
          {t(`scn.linkDesc.${link.id}`) === `scn.linkDesc.${link.id}`
            ? link.desc
            : t(`scn.linkDesc.${link.id}`)}
        </p>
      )}

      <fieldset className="scn-variants" disabled={running}>
        <legend className="field-label">{t("scn.variants")}</legend>
        <div className="check-grid">
          {catalog.variants.map((v) => (
            <label key={v.id} className="check" title={v.desc}>
              <input type="checkbox" checked={picked.includes(v.id)} onChange={() => toggle(v.id)} />
              {named("variant", v.id, v.name)}
            </label>
          ))}
        </div>
      </fieldset>
      {bundleWithoutFolder && <p className="hint">{t("scn.bundleNeedsFolder")}</p>}
      {link && chosen.length > 0 && (
        <p className="hint">
          {t("bench.estimate", { s: estimateSeconds(link, kind, size, chosen) })}
        </p>
      )}

      <div className="btn-row btn-row-start">
        {running ? (
          <button className="btn btn-ghost" onClick={scenario.cancel}>
            {t("common.cancel")}
          </button>
        ) : (
          <button
            className="btn btn-primary"
            disabled={chosen.length === 0}
            onClick={() =>
              scenario.run({
                linkId,
                kind,
                sizeMB: size,
                variants: catalog.variants.filter((v) => picked.includes(v.id)).map((v) => v.id),
              })
            }
          >
            {t("bench.run")}
          </button>
        )}
      </div>

      {showBars && (
        <div className="run-bars">
          {barVariants.map((id) => {
            const finished = scenario.results.some((r) => r.variant === id);
            const pr = scenario.progress[id];
            const pct = finished
              ? 100
              : pr && pr.bytesTotal > 0
                ? Math.min(100, (pr.bytesDone / pr.bytesTotal) * 100)
                : 0;
            return <Bar key={id} label={variantName(id)} pct={pct} live={scenario.current === id} />;
          })}
        </div>
      )}

      {scenario.phase === "error" && scenario.error && (
        <p className="error-text">{scenario.error}</p>
      )}

      {rows.length > 0 && p && (
        <div className="result-card">
          <div className="result-head">
            <span className="result-title">
              {t("scn.resultTitle", {
                link: named("link", p.linkId, link?.name ?? p.linkId),
                dataset: t(`dataset.${p.kind}`),
                size: p.sizeMB,
              })}
            </span>
            <span className={allHashOk(scenario.results) ? "badge badge-ok" : "badge badge-err"}>
              {allHashOk(scenario.results) ? t("bench.hashOk") : t("bench.hashBad")}
            </span>
          </div>
          <div className="table-wrap">
            <table className="data-table">
              <thead>
                <tr>
                  <th>{t("scn.colVariant")}</th>
                  <th>{t("scn.colSeconds")}</th>
                  <th>MB/s</th>
                  <th>×</th>
                  <th>{t("scn.colWire")}</th>
                  <th>{t("bench.wireSaved")}</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((r) => (
                  <tr key={r.result.variant} className={r.fastest ? "row-best" : ""}>
                    <td>
                      {variantName(r.result.variant)}
                      {!r.result.hashOk && <span className="badge badge-err">{t("bench.hashBad")}</span>}
                    </td>
                    <td>{r.result.seconds.toFixed(2)}</td>
                    <td>{r.result.mbps.toFixed(2)}</td>
                    <td
                      className={
                        r.speedup >= 1.05 ? "cell-up" : r.speedup <= 0.95 ? "cell-down" : ""
                      }
                    >
                      {r.speedup.toFixed(2)}×
                    </td>
                    <td>{formatBytes(r.result.wireBytes)}</td>
                    <td>{r.savedPct}%</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {rows.map(
            (r) =>
              r.result.codecMix && (
                <div className="panel-block" key={`mix-${r.result.variant}`}>
                  <span className="panel-label">{variantName(r.result.variant)}</span>
                  <CodecBar mix={normalizeMix(r.result.codecMix)} compact />
                </div>
              )
          )}
          <p className="source-note">
            {t("scn.note", { files: scenario.results[0].files, size: formatBytes(scenario.results[0].sizeBytes) })}
          </p>
        </div>
      )}
    </section>
  );
}
