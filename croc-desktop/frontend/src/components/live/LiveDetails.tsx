import { useMemo, useState } from "react";
import { formatBytes } from "../../api";
import { MonitorState } from "../../monitor";
import { techniqueChips, visibleChunks } from "../../live";
import { useT } from "../../i18n";
import { codecColor } from "../CodecBar";
import ControllerPanel from "../monitor/ControllerPanel";
import { ProcessStep } from "../../api";
import ChunkLogTable from "./ChunkLogTable";
import DecisionTerminal from "./DecisionTerminal";
import ProcessLog from "./ProcessLog";

const ROWS = 80;

/** Live chunk-by-chunk stream: newest first, pausable, filterable by codec. */
function ChunkStream({ m }: { m: MonitorState }) {
  const t = useT();
  const [codec, setCodec] = useState("");
  const [frozen, setFrozen] = useState<MonitorState | null>(null);
  const src = frozen ?? m;
  const codecs = useMemo(() => [...new Set(src.chunks.map((c) => c.codec))], [src.chunks]);
  const rows = useMemo(() => visibleChunks(src.chunks, codec, ROWS), [src.chunks, codec]);
  const recv = m.side === "receive";
  if (m.chunks.length === 0) return <p className="hint">{t("mon.noData")}</p>;
  return (
    <div className="stream">
      <div className="inspector-filters">
        <button className="btn btn-ghost btn-sm" onClick={() => setFrozen(frozen ? null : m)}>
          {frozen ? t("live.resume") : t("live.pause")}
        </button>
        <select className="input" value={codec} onChange={(e) => setCodec(e.target.value)}>
          <option value="">{t("mon.allCodecs")}</option>
          {codecs.map((k) => (
            <option key={k} value={k}>
              {k}
            </option>
          ))}
        </select>
        <span className="hint">
          {t("mon.chunksShown", { n: rows.length, total: src.lastChunkSeq })}
          {frozen && ` · ${t("live.paused")}`}
        </span>
      </div>
      <div className="stream-box" role="log" aria-live="off">
        {rows.map((c) => {
          const ratio = c.raw > 0 ? c.wire / c.raw : 1;
          return (
            <div key={c.seq} className="stream-row">
              <span className="stream-seq">#{c.seq}</span>
              <span className="stream-conn">{c.conn + 1}</span>
              <span className="stream-codec">
                <span className="codec-swatch" style={{ background: codecColor(c.codec) }} />
                {c.codec}
              </span>
              <span className="stream-bar" title={`${(ratio * 100).toFixed(0)}%`}>
                <span
                  style={{
                    width: `${Math.min(100, ratio * 100)}%`,
                    background: codecColor(c.codec),
                  }}
                />
              </span>
              <span className="stream-bytes">
                {formatBytes(c.raw)} → {formatBytes(c.wire)}
              </span>
              <span className="stream-meta">
                {c.entropy >= 0 ? `H ${c.entropy.toFixed(2)}` : ""}
              </span>
              <span className="stream-meta">
                {recv ? `${c.decodeUs} µs` : `${c.compressUs}+${c.sendUs} µs`}
              </span>
            </div>
          );
        })}
      </div>
    </div>
  );
}

type Tab = "chunks" | "log" | "controller" | "decisions";

/**
 * Detail panel under a running transfer, shared by the Send and Receive tabs:
 * the techniques in use and three live views (chunks, controller, decisions).
 */
export default function LiveDetails({
  m,
  analysis,
  steps,
}: {
  m: MonitorState;
  analysis?: ProcessStep[];
  steps?: ProcessStep[];
}) {
  const t = useT();
  const recvSide = m.side === "receive";
  const [tab, setTab] = useState<Tab>(recvSide ? "chunks" : "log");
  if (m.chunks.length === 0 && m.stages.length === 0) return null;
  const chips = m.techniques ? techniqueChips(m.techniques) : [];
  const tabs: Tab[] = recvSide ? ["chunks"] : ["log", "decisions", "controller"];
  return (
    <section className="panel live-details" aria-label={t("live.details")}>
      <header className="panel-head">
        <h3 className="panel-title">{t("live.details")}</h3>
        <span className={m.active ? "badge badge-live" : "badge"}>
          {m.active ? t("compress.live") : t("compress.final")}
        </span>
      </header>
      {chips.length > 0 && m.side !== "receive" && (
        <div className="chips live-chips" aria-label={t("tech.title")}>
          {chips.map((c) => (
            <span key={c.key} className={c.on ? "feature feature-on" : "feature"}>
              {c.on ? "●" : "○"} {t(`tech.${c.key}`)}
            </span>
          ))}
        </div>
      )}
      {m.side === "receive" && <p className="hint">{t("live.recvNote")}</p>}
      <div className="segmented" role="tablist">
        {tabs.map((x) => (
          <button
            key={x}
            role="tab"
            aria-selected={tab === x}
            className={tab === x ? "segment segment-active" : "segment"}
            onClick={() => setTab(x)}
          >
            {t(`live.tab.${x}`)}
          </button>
        ))}
      </div>
      {tab === "chunks" && <ChunkStream m={m} />}
      {tab === "controller" && <ControllerPanel m={m} />}
      {tab === "log" && (
        <ProcessLog
          bare
          analysis={analysis}
          live={steps}
          decisions={m.decisions}
          chunkPager={<ChunkLogTable active={m.active} />}
        />
      )}
      {tab === "decisions" && <DecisionTerminal active={m.active} />}
    </section>
  );
}
