import { useId } from "react";
import { Sample, formatRate } from "../compression";
import { speedSeries } from "../speedSeries";
import { useT } from "../i18n";

const W = 600;
const H = 150;
const PAD_L = 0;
const PAD_R = 64;
const PAD_T = 10;
const PAD_B = 16;

/**
 * Live throughput: delivered file bytes/s as a glowing area, bytes/s on the
 * wire as a dashed line. The gap between them is what compression buys.
 */
export default function LiveSpeedChart({ samples }: { samples: Sample[] }) {
  const t = useT();
  const gid = useId().replace(/:/g, "");
  const pts = speedSeries(samples);
  if (pts.length < 2) {
    return (
      <div className="live-chart">
        <span className="panel-label">{t("live.title")}</span>
        <p className="hint">{t("live.waiting")}</p>
      </div>
    );
  }
  const t0 = pts[0].t;
  const t1 = pts[pts.length - 1].t;
  const span = Math.max(1, t1 - t0);
  const peak = Math.max(1, ...pts.map((p) => Math.max(p.effective, p.wire)));
  const top = peak * 1.15;
  const x = (tt: number) => PAD_L + ((tt - t0) / span) * (W - PAD_L - PAD_R);
  const y = (v: number) => PAD_T + (1 - v / top) * (H - PAD_T - PAD_B);
  const line = (key: "effective" | "wire") =>
    pts.map((p, i) => `${i ? "L" : "M"}${x(p.t).toFixed(1)},${y(p[key]).toFixed(1)}`).join(" ");
  const eff = line("effective");
  const area = `${eff} L${x(t1).toFixed(1)},${H - PAD_B} L${x(t0).toFixed(1)},${H - PAD_B} Z`;
  const last = pts[pts.length - 1];
  const grid = [0.25, 0.5, 0.75].map((f) => top * f);
  return (
    <div className="live-chart">
      <span className="panel-label">{t("live.title")}</span>
      <svg
        viewBox={`0 0 ${W} ${H}`}
        preserveAspectRatio="none"
        role="img"
        aria-label={t("live.aria", {
          effective: formatRate(last.effective),
          wire: formatRate(last.wire),
        })}
      >
        <defs>
          <linearGradient id={`live-area-${gid}`} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--color-accent)" stopOpacity="0.35" />
            <stop offset="100%" stopColor="var(--color-accent)" stopOpacity="0" />
          </linearGradient>
        </defs>
        {grid.map((g) => (
          <g key={g}>
            <line className="live-grid" x1={PAD_L} x2={W - PAD_R} y1={y(g)} y2={y(g)} />
            <text className="live-axis" x={W - PAD_R + 6} y={y(g) + 3}>
              {formatRate(g)}
            </text>
          </g>
        ))}
        <path d={area} fill={`url(#live-area-${gid})`} />
        <path className="live-wire" d={line("wire")} />
        <path className="live-line" d={eff} />
        <circle cx={x(last.t)} cy={y(last.effective)} r={3.5} fill="var(--color-accent)" />
      </svg>
      <div className="live-legend">
        <span>
          <i style={{ background: "var(--color-accent)" }} />
          {t("live.effective")} · <strong>{formatRate(last.effective)}</strong>
        </span>
        <span>
          <i style={{ background: "var(--color-codec-zstd-best)" }} />
          {t("live.wire")} · {formatRate(last.wire)}
        </span>
      </div>
    </div>
  );
}
