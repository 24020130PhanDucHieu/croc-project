import { useMemo, useState } from "react";
import { ChunkRecord, Decision, formatBytes } from "../../api";
import { MonitorState, formatDecision, histograms } from "../../monitor";
import { useT } from "../../i18n";
import { codecColor } from "../CodecBar";

const ROWS = 200;

function Bars({ values, labels, aria }: { values: number[]; labels: string[]; aria: string }) {
  const max = Math.max(1, ...values);
  return (
    <div className="hist" role="img" aria-label={aria}>
      {values.map((v, i) => (
        <div key={i} className="hist-col" title={`${labels[i]}: ${v}`}>
          <div className="hist-bar" style={{ height: `${(v / max) * 100}%` }} />
          <span className="hist-label">{i % 2 === 0 ? labels[i] : ""}</span>
        </div>
      ))}
    </div>
  );
}

/** the decision in force when a chunk was sent: the last one at or before it */
function contextFor(c: ChunkRecord, decisions: Decision[]): Decision | undefined {
  let found: Decision | undefined;
  for (const d of decisions) {
    if (d.chunk <= c.seq) found = d;
    else break;
  }
  return found;
}

/** Panel 5: the most recent chunks, why they were encoded as they were. */
export default function ChunkInspector({ m }: { m: MonitorState }) {
  const t = useT();
  const [codec, setCodec] = useState("");
  const [conn, setConn] = useState(-1);
  const [picked, setPicked] = useState<ChunkRecord | null>(null);
  const codecs = useMemo(() => [...new Set(m.chunks.map((c) => c.codec))], [m.chunks]);
  const rows = useMemo(
    () =>
      m.chunks
        .filter((c) => (!codec || c.codec === codec) && (conn < 0 || c.conn === conn))
        .slice(-ROWS)
        .reverse(),
    [m.chunks, codec, conn]
  );
  const h = useMemo(() => histograms(m.chunks), [m.chunks]);
  if (m.chunks.length === 0) return <p className="hint">{t("mon.noData")}</p>;
  const ctx = picked ? contextFor(picked, m.decisions) : undefined;
  const recv = m.side === "receive";
  return (
    <div className="inspector">
      <div className="inspector-hists">
        <div>
          <span className="panel-label">{t("mon.entropyHist")}</span>
          <Bars
            values={h.entropy}
            labels={h.entropy.map((_, i) => (i / 2).toFixed(0))}
            aria={t("mon.entropyHist")}
          />
          {h.unmeasured > 0 && <p className="hint">{t("mon.unmeasured", { n: h.unmeasured })}</p>}
        </div>
        <div>
          <span className="panel-label">{t("mon.ratioHist")}</span>
          <Bars
            values={h.ratio}
            labels={h.ratio.map((_, i) => (i === 10 ? "≥1" : (i / 10).toFixed(1)))}
            aria={t("mon.ratioHist")}
          />
        </div>
      </div>

      <div className="inspector-filters">
        <select className="input" value={codec} onChange={(e) => setCodec(e.target.value)}>
          <option value="">{t("mon.allCodecs")}</option>
          {codecs.map((k) => (
            <option key={k} value={k}>
              {k}
            </option>
          ))}
        </select>
        <select className="input" value={conn} onChange={(e) => setConn(Number(e.target.value))}>
          <option value={-1}>{t("mon.allConns")}</option>
          {[0, 1, 2, 3].map((i) => (
            <option key={i} value={i}>
              #{i + 1}
            </option>
          ))}
        </select>
        <span className="hint">
          {t("mon.chunksShown", { n: rows.length, total: m.lastChunkSeq })}
          {m.missedChunks > 0 && ` · ${t("mon.missed", { n: m.missedChunks })}`}
        </span>
      </div>

      <div className="table-wrap inspector-table">
        <table className="data-table mon-table">
          <thead>
            <tr>
              <th>#</th>
              <th>{t("mon.conn")}</th>
              <th>{t("mon.codec")}</th>
              <th>{t("mon.raw")}</th>
              <th>{t("mon.wire")}</th>
              <th>{t("mon.ratio")}</th>
              <th>{t("mon.entropy")}</th>
              <th>{recv ? t("mon.decodeUs") : t("mon.compressUs")}</th>
              {!recv && <th>{t("mon.sendUs")}</th>}
            </tr>
          </thead>
          <tbody>
            {rows.map((c) => (
              <tr
                key={c.seq}
                className={picked?.seq === c.seq ? "row-picked" : ""}
                onClick={() => setPicked(c)}
              >
                <td>{c.seq}</td>
                <td>#{c.conn + 1}</td>
                <td>
                  <span className="codec-swatch" style={{ background: codecColor(c.codec) }} />{" "}
                  {c.codec}
                </td>
                <td>{formatBytes(c.raw)}</td>
                <td>{formatBytes(c.wire)}</td>
                <td>{c.raw > 0 ? (c.wire / c.raw).toFixed(3) : "—"}</td>
                <td>{c.entropy >= 0 ? c.entropy.toFixed(2) : "—"}</td>
                <td>{recv ? c.decodeUs : c.compressUs}</td>
                {!recv && <td>{c.sendUs}</td>}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {picked && (
        <div className="inspector-detail">
          <strong>
            {t("mon.chunk")} #{picked.seq}
          </strong>{" "}
          · {t("mon.offset")} {formatBytes(picked.pos)} · {picked.codec} · {formatBytes(picked.raw)}{" "}
          → {formatBytes(picked.wire)}
          {picked.entropy >= 0 && ` · H ${picked.entropy.toFixed(3)} bit/B`}
          <p className="hint">
            {recv
              ? t("mon.whyRecv")
              : picked.entropy >= 7.9
                ? t("mon.whyEntropy")
                : ctx
                  ? `${t("mon.whyContext")} ${formatDecision(ctx)}`
                  : t("mon.whyNone")}
          </p>
        </div>
      )}
    </div>
  );
}
