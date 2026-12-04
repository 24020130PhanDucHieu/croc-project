import { formatRate } from "../../compression";
import { MonitorState } from "../../monitor";
import { useT } from "../../i18n";
import { codecColor } from "../CodecBar";

const W = 640;
const H = 180;
const PAD_R = 70;
const PAD_T = 8;
const PAD_B = 18;

/**
 * Panel 3: the cost model the controller decides with. One line per codec
 * (estimated µs per raw byte, lower is better) and the dashed "send stored"
 * line; whichever is lowest is chosen.
 */
export default function ControllerPanel({ m }: { m: MonitorState }) {
  const t = useT();
  if (m.side === "receive") return <p className="hint">{t("mon.noControllerRecv")}</p>;
  const c = m.controller;
  if (!c) return <p className="hint">{t("mon.noController")}</p>;
  const pts = m.costSeries;
  const codecs = [...new Set(pts.flatMap((p) => Object.keys(p.costs)))];
  const all = pts.flatMap((p) => [p.stored, ...Object.values(p.costs)]).filter((v) => v > 0);
  const top = all.length ? Math.max(...all) * 1.15 : 1;
  const t0 = pts.length ? pts[0].t : 0;
  const span = Math.max(1, pts.length ? pts[pts.length - 1].t - t0 : 1);
  const x = (tt: number) => ((tt - t0) / span) * (W - PAD_R);
  const y = (v: number) => PAD_T + (1 - v / top) * (H - PAD_T - PAD_B);
  const path = (get: (i: number) => number | undefined) => {
    let d = "";
    let pen = false;
    pts.forEach((p, i) => {
      const v = get(i);
      if (v === undefined || !(v > 0)) {
        pen = false;
        return;
      }
      d += `${pen ? "L" : "M"}${x(p.t).toFixed(1)},${y(v).toFixed(1)} `;
      pen = true;
    });
    return d;
  };
  const us = (v: number) => `${(v * 1e6).toFixed(3)} µs/B`;
  return (
    <div className="ctl">
      {pts.length > 1 ? (
        <figure className="ctl-chart">
          <svg
            viewBox={`0 0 ${W} ${H}`}
            preserveAspectRatio="none"
            role="img"
            aria-label={t("mon.costChart")}
          >
            {[0.25, 0.5, 0.75].map((f) => (
              <g key={f}>
                <line className="live-grid" x1={0} x2={W - PAD_R} y1={y(top * f)} y2={y(top * f)} />
                <text className="live-axis" x={W - PAD_R + 6} y={y(top * f) + 3}>
                  {us(top * f)}
                </text>
              </g>
            ))}
            <path d={path((i) => pts[i].stored)} className="ctl-stored" />
            {codecs.map((k) => (
              <path
                key={k}
                d={path((i) => pts[i].costs[k])}
                fill="none"
                stroke={codecColor(k)}
                strokeWidth={2}
                vectorEffect="non-scaling-stroke"
              />
            ))}
          </svg>
          <figcaption className="live-legend">
            <span>
              <i className="ctl-legend-stored" />
              stored
            </span>
            {codecs.map((k) => (
              <span key={k}>
                <i style={{ background: codecColor(k) }} />
                {k}
              </span>
            ))}
            <span>{t("mon.lowerBetter")}</span>
          </figcaption>
        </figure>
      ) : (
        <p className="hint">{t("live.waiting")}</p>
      )}

      <div className="table-wrap">
        <table className="data-table mon-table">
          <thead>
            <tr>
              <th>{t("mon.codec")}</th>
              <th>{t("mon.ratio")}</th>
              <th>{t("mon.speed")}</th>
              <th>{t("mon.cost")}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <tr className={c.best === "stored" ? "ctl-best" : ""}>
              <td>{t("codec.stored")}</td>
              <td>1.000</td>
              <td>—</td>
              <td>{c.storedCost > 0 ? us(c.storedCost) : "—"}</td>
              <td>{c.best === "stored" ? `◀ ${t("mon.chosen")}` : ""}</td>
            </tr>
            {(c.candidates ?? []).map((k) => (
              <tr key={k.codec} className={c.best === k.codec ? "ctl-best" : ""}>
                <td>
                  <span className="codec-swatch" style={{ background: codecColor(k.codec) }} />{" "}
                  {k.codec}
                </td>
                <td>{k.measured ? k.ratio.toFixed(3) : "—"}</td>
                <td>{k.measured ? formatRate(k.speed) : "—"}</td>
                <td>{k.measured ? us(k.cost) : t("mon.notMeasured")}</td>
                <td>{c.best === k.codec ? `◀ ${t("mon.chosen")}` : ""}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <dl className="kv kv-inline">
        <div>
          <dt>{t("mon.link")}</dt>
          <dd>{formatRate(c.link)}</dd>
        </div>
        <div>
          <dt>{t("mon.probeMult")}</dt>
          <dd>×{c.probeMult}</dd>
        </div>
        <div>
          <dt>{t("mon.storedRun")}</dt>
          <dd>{c.storedRun}</dd>
        </div>
        <div>
          <dt>α (EWMA)</dt>
          <dd>{c.config?.Alpha}</dd>
        </div>
        <div>
          <dt>{t("mon.entropySkip")}</dt>
          <dd>{c.config?.EntropySkip} bit/B</dd>
        </div>
        <div>
          <dt>{t("mon.probeEvery")}</dt>
          <dd>
            {c.config?.ProbeEvery} × ≤{c.config?.ProbeBackoffMax}
          </dd>
        </div>
        <div>
          <dt>{t("mon.ratioJump")}</dt>
          <dd>{c.config?.RatioJump}</dd>
        </div>
        <div>
          <dt>{t("mon.refreshEvery")}</dt>
          <dd>{c.config?.RefreshEvery}</dd>
        </div>
      </dl>
      <p className="hint">{t("mon.costFormula")}</p>
    </div>
  );
}
