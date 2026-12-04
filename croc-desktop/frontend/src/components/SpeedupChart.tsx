import { groupByKind } from "../benchmark";
import { useT } from "../i18n";

export interface ChartRow {
  kind: string;
  rateMbps: number;
  speedup: number;
  detail?: string;
}

/**
 * Grouped bars of a speedup (×) per dataset and bandwidth, with the 1.0×
 * "no change" line. Bars are HTML so labels stay legible at any width.
 */
export default function SpeedupChart({ rows, ariaLabel }: { rows: ChartRow[]; ariaLabel: string }) {
  const t = useT();
  if (rows.length === 0) return null;
  const top = Math.max(2, Math.ceil(Math.max(...rows.map((r) => r.speedup)) * 2) / 2);
  const pct = (v: number) => `${Math.min(100, (v / top) * 100)}%`;
  const groups = groupByKind(rows);
  return (
    <figure className="speedup-chart" aria-label={ariaLabel}>
      <div className="speedup-plot">
        {groups.map((g) => (
          <div className="speedup-group" key={g.kind}>
            <div className="speedup-bars">
              <div className="speedup-ref" style={{ bottom: pct(1) }} />
              {g.rows.map((r) => {
                const cls =
                  r.speedup >= 1.05
                    ? "speedup-bar speedup-up"
                    : r.speedup <= 0.95
                      ? "speedup-bar speedup-down"
                      : "speedup-bar speedup-flat";
                return (
                  <div
                    className="speedup-col"
                    key={r.rateMbps}
                    title={`${t(`dataset.${r.kind}`)} · ${r.rateMbps} Mbps · ${r.speedup.toFixed(2)}×${
                      r.detail ? ` · ${r.detail}` : ""
                    }`}
                  >
                    <span className="speedup-val" style={{ bottom: pct(r.speedup) }}>
                      {r.speedup.toFixed(2)}
                    </span>
                    <div className={cls} style={{ height: pct(r.speedup) }} />
                  </div>
                );
              })}
            </div>
            <div className="speedup-rates">
              {g.rows.map((r) => (
                <span key={r.rateMbps}>{r.rateMbps}</span>
              ))}
            </div>
            <span className="speedup-kind">{t(`dataset.${g.kind}`)}</span>
          </div>
        ))}
      </div>
      <figcaption className="hint">{t("bench.chartAxis")}</figcaption>
    </figure>
  );
}
