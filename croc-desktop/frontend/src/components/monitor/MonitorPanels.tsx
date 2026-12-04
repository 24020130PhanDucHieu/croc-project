import { useEffect, useMemo, useRef, useState } from "react";
import { formatBytes } from "../../api";
import { formatRate } from "../../compression";
import { MonitorState, formatDecision } from "../../monitor";
import { useT } from "../../i18n";

const STAGE_ORDER = [
  "connecting",
  "waiting",
  "pake",
  "key-confirm",
  "ip-exchange",
  "file-info",
  "recipient-ready",
  "transferring",
  "closing",
  "finished",
  "error",
];

/** Panel 1: protocol steps with their offsets from the first one. */
export function ProtocolTimeline({ m }: { m: MonitorState }) {
  const t = useT();
  const stages = [...m.stages].sort((a, b) => a.atNanos - b.atNanos);
  if (stages.length === 0) return <p className="hint">{t("mon.noStages")}</p>;
  const t0 = stages[0].atNanos;
  const span = Math.max(1, stages[stages.length - 1].atNanos - t0);
  return (
    <div className="timeline">
      <div className="timeline-track">
        {stages.map((s) => (
          <div
            key={s.name}
            className={`timeline-dot ${s.name === "error" ? "timeline-dot-err" : ""}`}
            style={{ left: `${((s.atNanos - t0) / span) * 100}%` }}
            title={`${t(`stage.${s.name}`)} · +${((s.atNanos - t0) / 1e6).toFixed(1)} ms`}
          />
        ))}
      </div>
      <ol className="timeline-list">
        {stages.map((s, i) => {
          const dt = i > 0 ? (s.atNanos - stages[i - 1].atNanos) / 1e6 : 0;
          return (
            <li key={s.name} className={s.name === "error" ? "timeline-err" : ""}>
              <span className="timeline-name">{t(`stage.${s.name}`)}</span>
              <span className="timeline-desc">{t(`stageDesc.${s.name}`)}</span>
              <span className="timeline-at">+{((s.atNanos - t0) / 1e6).toFixed(1)} ms</span>
              <span className="timeline-dt">{i > 0 ? `Δ ${dt.toFixed(1)} ms` : ""}</span>
            </li>
          );
        })}
      </ol>
      <p className="hint">
        {t("mon.stagesNote", {
          missing: STAGE_ORDER.filter((n) => !stages.some((s) => s.name === n) && n !== "error")
            .length,
        })}
      </p>
    </div>
  );
}

function Spark({ values, max }: { values: number[]; max: number }) {
  if (values.length < 2 || max <= 0) return <span className="spark-empty" />;
  const w = 120;
  const h = 26;
  const d = values
    .map(
      (v, i) =>
        `${i ? "L" : "M"}${((i / (values.length - 1)) * w).toFixed(1)},${(h - (v / max) * (h - 2) - 1).toFixed(1)}`
    )
    .join(" ");
  return (
    <svg className="spark" viewBox={`0 0 ${w} ${h}`} preserveAspectRatio="none" aria-hidden="true">
      <path d={d} />
    </svg>
  );
}

/** Panel 2: measured counters of every data connection. */
export function ConnectionsPanel({ m }: { m: MonitorState }) {
  const t = useT();
  const last = m.connSeries[m.connSeries.length - 1];
  const series = (i: number) => m.connSeries.slice(-60).map((p) => p.bps[i] ?? 0);
  const max = Math.max(1, ...m.connSeries.slice(-60).flatMap((p) => p.bps));
  const totalBytes = m.conns.reduce((a, c) => a + c.bytes, 0);
  const totalChunks = m.conns.reduce((a, c) => a + c.chunks, 0);
  if (m.conns.length === 0) return <p className="hint">{t("mon.noData")}</p>;
  return (
    <div className="table-wrap">
      <table className="data-table mon-table">
        <thead>
          <tr>
            <th>{t("mon.conn")}</th>
            <th>{t("mon.bytes")}</th>
            <th>{t("mon.chunks")}</th>
            <th>{t("mon.share")}</th>
            <th>{t("mon.rateNow")}</th>
            <th>{t("mon.avgSend")}</th>
            <th>{t("mon.trend")}</th>
          </tr>
        </thead>
        <tbody>
          {m.conns.map((c, i) => (
            <tr key={c.index}>
              <td>#{c.index + 1}</td>
              <td>{formatBytes(c.bytes)}</td>
              <td>{c.chunks}</td>
              <td>{totalBytes > 0 ? `${((c.bytes / totalBytes) * 100).toFixed(0)}%` : "—"}</td>
              <td>{last ? formatRate(last.bps[i] ?? 0) : "—"}</td>
              <td>
                {c.chunks > 0 && c.sendNanos > 0
                  ? `${(c.sendNanos / c.chunks / 1000).toFixed(0)} µs`
                  : "—"}
              </td>
              <td>
                <Spark values={series(i)} max={max} />
              </td>
            </tr>
          ))}
          <tr className="mon-total">
            <td>{t("mon.total")}</td>
            <td>{formatBytes(totalBytes)}</td>
            <td>{totalChunks}</td>
            <td>100%</td>
            <td>{last ? formatRate(last.bps.reduce((a, b) => a + b, 0)) : "—"}</td>
            <td />
            <td />
          </tr>
        </tbody>
      </table>
      <p className="hint">{t(m.side === "receive" ? "mon.connNoteRecv" : "mon.connNoteSend")}</p>
    </div>
  );
}

/** Panel 6: how the session is protected, and negotiated features. */
export function SecurityPanel({ m }: { m: MonitorState }) {
  const t = useT();
  const s = m.security;
  if (!s) return <p className="hint">{t("mon.noData")}</p>;
  const rows: [string, string][] = [
    [t("mon.pake"), s.pake],
    [t("mon.curve"), s.curve],
    [t("mon.kdf"), s.kdf],
    [t("mon.keyConfirm"), s.keyConfirm],
    [t("mon.cipher"), s.cipher],
    [t("mon.keyBits"), s.keyBits ? `${s.keyBits} bit` : "—"],
    [t("mon.hash"), s.hash],
    [
      t("mon.chunkSize"),
      m.chunkSize ? `${m.chunkSize / 1024} KiB + 8 B ${t("mon.position")}` : "—",
    ],
  ];
  return (
    <>
      <dl className="kv">
        {rows.map(([k, v]) => (
          <div key={k}>
            <dt>{k}</dt>
            <dd>{v || "—"}</dd>
          </div>
        ))}
      </dl>
      <span className="panel-label">{t("mon.features")}</span>
      <div className="chips">
        {Object.entries(m.features).map(([k, on]) => (
          <span key={k} className={on ? "feature feature-on" : "feature"}>
            {on ? "●" : "○"} {k}
          </span>
        ))}
      </div>
    </>
  );
}

const KINDS = ["switch", "measure", "probe", "probe-result", "entropy", "jump", "refresh", "link"];

/** Panel 4: the controller's decisions, filterable by kind. */
export function DecisionLog({ m }: { m: MonitorState }) {
  const t = useT();
  const [off, setOff] = useState<Set<string>>(new Set());
  const [follow, setFollow] = useState(true);
  const box = useRef<HTMLDivElement>(null);
  const shown = useMemo(() => m.decisions.filter((d) => !off.has(d.kind)), [m.decisions, off]);
  useEffect(() => {
    if (follow && box.current) box.current.scrollTop = box.current.scrollHeight;
  }, [shown, follow]);
  if (m.side === "receive") return <p className="hint">{t("mon.noControllerRecv")}</p>;
  const counts = (k: string) => m.decisions.filter((d) => d.kind === k).length;
  return (
    <>
      <div className="chips">
        {KINDS.map((k) => (
          <button
            key={k}
            type="button"
            className={off.has(k) ? "chip" : "chip chip-on"}
            onClick={() =>
              setOff((s) => {
                const n = new Set(s);
                if (n.has(k)) n.delete(k);
                else n.add(k);
                return n;
              })
            }
          >
            {k} · {counts(k)}
          </button>
        ))}
        <label className="check chip-follow">
          <input type="checkbox" checked={follow} onChange={(e) => setFollow(e.target.checked)} />
          {t("mon.follow")}
        </label>
      </div>
      <div className="console" ref={box}>
        {shown.length === 0 ? (
          <p className="hint">{t("mon.noDecisions")}</p>
        ) : (
          shown.map((d) => (
            <div key={d.seq} className={`console-line console-${d.kind}`}>
              {formatDecision(d)}
            </div>
          ))
        )}
      </div>
      <p className="hint">{t("mon.decisionsNote", { n: m.decisions.length })}</p>
    </>
  );
}
