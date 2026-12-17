import { useCallback, useEffect, useRef, useState } from "react";
import { formatBytes } from "../../api";
import {
  CHUNK_CODECS,
  CHUNK_PAGE_SIZE,
  ChunkRow,
  clampPage,
  exportChunkLog,
  fetchChunkPage,
  fetchDecisionBySeq,
  fmtMicros,
  pageCount,
  ratioPct,
  resolvePage,
  tagKey,
} from "../../chunkLog";
import { Decision } from "../../api";
import { costRows, decisionToItem } from "../../processLog";
import type { ChunkLogPageResult } from "../../../bindings/croc-desktop/models";
import { useT } from "../../i18n";
import { codecColor } from "../CodecBar";
import LogPager from "./LogPager";

/** the decision in force for a chunk: title, reason, cost table with the winner highlighted */
function DecisionDetail({ seq }: { seq: number }) {
  const t = useT();
  const [d, setD] = useState<Decision | null | undefined>(undefined);
  useEffect(() => {
    let live = true;
    setD(undefined);
    if (!seq) {
      setD(null);
      return;
    }
    fetchDecisionBySeq(seq)
      .then((r) => live && setD(r.found && r.decision ? r.decision : null))
      .catch(() => live && setD(null));
    return () => {
      live = false;
    };
  }, [seq]);
  if (d === undefined) return <p className="hint">…</p>;
  if (!d) return <p className="hint">{t("clog.noDecision")}</p>;
  const item = decisionToItem(d);
  const rows = costRows(d);
  return (
    <div className="ctab-detail">
      <p className="ctab-detail-title">
        {item.title} <span className="hint">{t("clog.decisionAt", { n: d.chunk })}</span>
      </p>
      {item.detail && <p className="hint">{item.detail}</p>}
      {rows.length > 0 && (
        <dl className="plog-rows ctab-costs" aria-label={t("clog.costTable")}>
          {rows.map((r) => (
            <div key={r.label} className={r.best ? "plog-kv plog-kv-best" : "plog-kv"}>
              <dt>{r.label}</dt>
              <dd>{r.value}</dd>
            </div>
          ))}
        </dl>
      )}
    </div>
  );
}

function ChunkLine({ c, open, onToggle }: { c: ChunkRow; open: boolean; onToggle: () => void }) {
  const t = useT();
  const tk = tagKey(c.tag);
  const ratio = c.raw > 0 ? Math.min(1, c.wire / c.raw) : 1;
  return (
    <li className={open ? "ctab-item ctab-open" : "ctab-item"}>
      <button type="button" className="ctab-row" aria-expanded={open} onClick={onToggle}>
        <span className="ctab-seq">#{c.seq}</span>
        <span className="ctab-codec">
          <span className="codec-swatch" style={{ background: codecColor(c.codec) }} />
          {c.codec}
        </span>
        <span className="ctab-bytes ctab-hide-xs">
          {formatBytes(c.raw)} → {formatBytes(c.wire)}
        </span>
        <span className="ctab-ratio" title={`${ratioPct(c.raw, c.wire)}`}>
          <span className="ctab-bar">
            <span style={{ width: `${ratio * 100}%`, background: codecColor(c.codec) }} />
          </span>
          {ratioPct(c.raw, c.wire)}
        </span>
        <span className="ctab-time ctab-hide-xs">{fmtMicros(c.encUs)}</span>
        <span className="ctab-time">{fmtMicros(c.sendUs)}</span>
        <span className="ctab-ent ctab-hide-s">{c.entropy >= 0 ? `H ${c.entropy.toFixed(2)}` : "-"}</span>
        <span className="ctab-tag">{tk && <span className="ctab-tagchip">{t(tk)}</span>}</span>
      </button>
      {open && <DecisionDetail seq={c.decisionSeq ?? 0} />}
    </li>
  );
}

/**
 * Every chunk of the current send, 100 per page, fetched from the backend log
 * (not the 2000-chunk live window). While the transfer runs the view follows
 * the newest page; moving off the last page stops following.
 */
export default function ChunkLogTable({ active }: { active: boolean }) {
  const t = useT();
  const [codec, setCodec] = useState("");
  const [page, setPage] = useState(0);
  const [follow, setFollow] = useState(true);
  const [data, setData] = useState<ChunkLogPageResult | null>(null);
  const [note, setNote] = useState("");
  const [openSeq, setOpenSeq] = useState<number | null>(null);
  const pageRef = useRef(page);
  pageRef.current = page;

  const reqRef = useRef(0);
  const load = useCallback(async () => {
    const req = ++reqRef.current;
    try {
      let res = await fetchChunkPage(clampPage(pageRef.current, 1e9) * CHUNK_PAGE_SIZE, CHUNK_PAGE_SIZE, codec);
      if (req !== reqRef.current) return; // a newer request superseded this one
      const target = resolvePage(pageRef.current, res.filtered, CHUNK_PAGE_SIZE, follow);
      if (target !== pageRef.current) {
        pageRef.current = target;
        setPage(target);
        res = await fetchChunkPage(target * CHUNK_PAGE_SIZE, CHUNK_PAGE_SIZE, codec);
        if (req !== reqRef.current) return;
      }
      setData(res);
    } catch (e) {
      if (req === reqRef.current) setNote(String((e as Error)?.message ?? e));
    }
  }, [codec, follow]);

  useEffect(() => {
    void load();
    if (!active) return;
    const id = window.setInterval(() => void load(), 1000);
    return () => window.clearInterval(id);
  }, [load, active, page]);

  const pages = pageCount(data?.filtered ?? 0, CHUNK_PAGE_SIZE);
  const from = data && data.filtered > 0 ? data.offset + 1 : 0;
  const to = data ? data.offset + data.rows.length : 0;
  const move = (p: number) => {
    const c = clampPage(p, pages);
    setPage(c);
    setFollow(c === pages - 1 && active);
  };
  const doExport = async () => {
    try {
      setNote(t("clog.exported", { path: await exportChunkLog() }));
    } catch (e) {
      setNote(String((e as Error)?.message ?? e));
    }
  };

  if (!data || data.total === 0) return <p className="hint">{t("mon.noData")}</p>;
  return (
    <div className="stream">
      <div className="inspector-filters">
        <select
          className="input"
          value={codec}
          aria-label={t("mon.allCodecs")}
          onChange={(e) => {
            setCodec(e.target.value);
            setPage(0);
            setFollow(active);
          }}
        >
          <option value="">{t("mon.allCodecs")}</option>
          {CHUNK_CODECS.map((k) => (
            <option key={k} value={k}>
              {k}
            </option>
          ))}
        </select>
        <span className="hint">{t("clog.showing", { from, to, total: data.filtered })}</span>
        {active && (
          <label className="hint pager-follow">
            <input type="checkbox" checked={follow} onChange={(e) => (e.target.checked ? (setFollow(true), setPage(pages - 1)) : setFollow(false))} />{" "}
            {t("clog.follow")}
          </label>
        )}
        <button className="btn btn-ghost btn-sm" onClick={doExport}>
          {t("clog.export")}
        </button>
      </div>
      {data.truncated && <p className="warn-text">{t("clog.truncated", { n: data.total, d: data.dropped })}</p>}
      <div className="ctab" role="log" aria-live="off">
        <div className="ctab-row ctab-head" aria-hidden="true">
          <span className="ctab-seq">{t("clog.col.chunk")}</span>
          <span>{t("clog.col.codec")}</span>
          <span className="ctab-bytes ctab-hide-xs">{t("clog.col.bytes")}</span>
          <span className="ctab-ratio">{t("clog.col.ratio")}</span>
          <span className="ctab-time ctab-hide-xs">{t("clog.col.compress")}</span>
          <span className="ctab-time">{t("clog.col.send")}</span>
          <span className="ctab-ent ctab-hide-s">{t("clog.col.entropy")}</span>
          <span className="ctab-tag" />
        </div>
        {data.rows.length === 0 && <p className="hint">{t("clog.noMatch")}</p>}
        <ul className="ctab-list">
          {data.rows.map((c) => (
            <ChunkLine key={c.seq} c={c as ChunkRow} open={openSeq === c.seq} onToggle={() => setOpenSeq(openSeq === c.seq ? null : c.seq)} />
          ))}
        </ul>
      </div>
      <LogPager page={clampPage(page, pages)} pages={pages} onPage={move} />
      {note && <p className="hint">{note}</p>}
    </div>
  );
}
