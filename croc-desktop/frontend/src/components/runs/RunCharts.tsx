import { useEffect, useMemo, useState } from "react";
import { App as Backend, RunRecord, SeriesPoint, formatBytes } from "../../api";
import { speedupMap } from "../../runs";
import { useT } from "../../i18n";
import CodecBar from "../CodecBar";

const COLORS = [
  "var(--color-accent)",
  "var(--color-codec-zstd-best)",
  "var(--color-codec-huffman)",
  "var(--color-ok)",
  "var(--color-codec-zstd)",
  "var(--color-error)",
  "var(--color-codec-s2)",
  "var(--color-codec-other)",
];

const label = (r: RunRecord) => `${r.techniqueName} · ${r.fileName}`;

/** horizontal bars: one per run, scaled to the largest value */
function Bars({
  runs,
  value,
  fmt,
  title,
}: {
  runs: RunRecord[];
  value: (r: RunRecord) => number;
  fmt: (v: number) => string;
  title: string;
}) {
  const max = Math.max(1e-9, ...runs.map(value));
  return (
    <figure className="runbars" aria-label={title}>
      <figcaption className="panel-label">{title}</figcaption>
      {runs.map((r, i) => (
        <div className="runbar" key={r.id} title={label(r)}>
          <span className="runbar-label">{label(r)}</span>
          <span className="runbar-track">
            <span
              style={{ width: `${(value(r) / max) * 100}%`, background: COLORS[i % COLORS.length] }}
            />
          </span>
          <span className="runbar-val">{fmt(value(r))}</span>
        </div>
      ))}
    </figure>
  );
}

/** raw vs wire bytes: two stacked thin bars per run */
function RawWire({ runs }: { runs: RunRecord[] }) {
  const t = useT();
  const max = Math.max(1, ...runs.map((r) => Math.max(r.rawBytes, r.wireBytes)));
  return (
    <figure className="runbars" aria-label={t("runs.chart.bytes")}>
      <figcaption className="panel-label">{t("runs.chart.bytes")}</figcaption>
      {runs.map((r) => (
        <div className="runbar runbar-2" key={r.id} title={label(r)}>
          <span className="runbar-label">{label(r)}</span>
          <span className="runbar-pair">
            <span className="runbar-track">
              <span
                style={{
                  width: `${(r.rawBytes / max) * 100}%`,
                  background: "var(--color-codec-stored)",
                }}
              />
            </span>
            <span className="runbar-track">
              <span
                style={{
                  width: `${(r.wireBytes / max) * 100}%`,
                  background: "var(--color-accent)",
                }}
              />
            </span>
          </span>
          <span className="runbar-val">
            {formatBytes(r.rawBytes)} → {formatBytes(r.wireBytes)}
          </span>
        </div>
      ))}
      <figcaption className="live-legend">
        <span>
          <i style={{ background: "var(--color-codec-stored)" }} />
          {t("runs.chart.raw")}
        </span>
        <span>
          <i style={{ background: "var(--color-accent)" }} />
          {t("runs.chart.wire")}
        </span>
      </figcaption>
    </figure>
  );
}

const W = 640;
const H = 200;
const PAD = { l: 8, r: 64, t: 10, b: 20 };

/** speed over time of the chosen runs, one line each */
function SpeedOverlay({
  runs,
  series,
}: {
  runs: RunRecord[];
  series: Record<string, SeriesPoint[]>;
}) {
  const t = useT();
  const lines = runs.filter((r) => (series[r.id]?.length ?? 0) > 1);
  const maxT = Math.max(1, ...lines.flatMap((r) => series[r.id].map((p) => p.t)));
  const maxV = Math.max(1, ...lines.flatMap((r) => series[r.id].map((p) => p.eff)));
  const x = (v: number) => PAD.l + (v / maxT) * (W - PAD.l - PAD.r);
  const y = (v: number) => H - PAD.b - (v / maxV) * (H - PAD.t - PAD.b);
  return (
    <figure className="runbars" aria-label={t("runs.chart.speed")}>
      <figcaption className="panel-label">{t("runs.chart.speed")}</figcaption>
      {lines.length === 0 ? (
        <p className="hint">{t("runs.chart.noSeries")}</p>
      ) : (
        <svg viewBox={`0 0 ${W} ${H}`} preserveAspectRatio="none" className="run-speed" role="img">
          {[0.25, 0.5, 0.75, 1].map((f) => (
            <g key={f}>
              <line
                className="live-grid"
                x1={PAD.l}
                x2={W - PAD.r}
                y1={y(maxV * f)}
                y2={y(maxV * f)}
              />
              <text className="live-axis" x={W - PAD.r + 6} y={y(maxV * f) + 3}>
                {((maxV * f) / 1e6).toFixed(1)} MB/s
              </text>
            </g>
          ))}
          {lines.map((r, i) => (
            <polyline
              key={r.id}
              fill="none"
              stroke={COLORS[runs.indexOf(r) % COLORS.length]}
              strokeWidth={2}
              vectorEffect="non-scaling-stroke"
              points={series[r.id]
                .map((p) => `${x(p.t).toFixed(1)},${y(p.eff).toFixed(1)}`)
                .join(" ")}
              opacity={i === lines.length - 1 ? 1 : 0.85}
            />
          ))}
          <text className="live-axis" x={PAD.l} y={H - 4}>
            0 s
          </text>
          <text className="live-axis" x={W - PAD.r} y={H - 4} textAnchor="end">
            {(maxT / 1000).toFixed(1)} s
          </text>
        </svg>
      )}
      <figcaption className="live-legend">
        {runs.map((r, i) => (
          <span key={r.id}>
            <i style={{ background: COLORS[i % COLORS.length] }} />
            {label(r)}
          </span>
        ))}
      </figcaption>
    </figure>
  );
}

/** Charts and the speed-up table for the chosen runs. */
export default function RunCharts({ runs, allRuns }: { runs: RunRecord[]; allRuns: RunRecord[] }) {
  const t = useT();
  const [series, setSeries] = useState<Record<string, SeriesPoint[]>>({});
  const ids = runs.map((r) => r.id).join(",");
  useEffect(() => {
    let live = true;
    Promise.all(
      runs.map((r) =>
        Backend.GetRun(r.id)
          .then((full) => [r.id, full.series ?? []] as const)
          .catch(() => [r.id, [] as SeriesPoint[]] as const)
      )
    ).then((pairs) => live && setSeries(Object.fromEntries(pairs)));
    return () => {
      live = false;
    };
    // ids stands in for the list of runs
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [ids]);
  const sp = useMemo(() => speedupMap(allRuns), [allRuns]);

  if (runs.length === 0) return <p className="hint">{t("runs.chart.none")}</p>;
  return (
    <div className="run-charts">
      <Bars
        runs={runs}
        title={t("runs.chart.time")}
        value={(r) => r.durationMs / 1000}
        fmt={(v) => `${v.toFixed(1)} s`}
      />
      <RawWire runs={runs} />
      <SpeedOverlay runs={runs} series={series} />
      <figure className="runbars">
        <figcaption className="panel-label">{t("runs.chart.mix")}</figcaption>
        {runs.map((r) => (
          <div key={r.id} className="runmix">
            <span className="runbar-label">{label(r)}</span>
            {r.codecMix && Object.keys(r.codecMix).length > 0 ? (
              <CodecBar mix={r.codecMix} compact legend={false} />
            ) : (
              <span className="hint">{t("runs.chart.noMix")}</span>
            )}
          </div>
        ))}
      </figure>
      <figure className="runbars">
        <figcaption className="panel-label">{t("runs.chart.speedup")}</figcaption>
        <table className="data-table mon-table">
          <thead>
            <tr>
              <th className="l">{t("runs.col.technique")}</th>
              <th className="l">{t("runs.col.file")}</th>
              <th>{t("runs.col.duration")}</th>
              <th>{t("runs.col.faster")}</th>
            </tr>
          </thead>
          <tbody>
            {runs.map((r) => {
              const x = sp.get(r.id);
              return (
                <tr key={r.id}>
                  <td className="l">{r.techniqueName}</td>
                  <td className="l">{r.fileName}</td>
                  <td>{(r.durationMs / 1000).toFixed(1)} s</td>
                  <td
                    className={
                      x !== undefined && x > 1.05
                        ? "cell-up"
                        : x !== undefined && x < 0.95
                          ? "cell-down"
                          : ""
                    }
                  >
                    {x !== undefined ? `${x.toFixed(2)}×` : t("runs.chart.noBaseline")}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        <p className="hint">{t("runs.chart.speedupNote")}</p>
      </figure>
    </div>
  );
}
