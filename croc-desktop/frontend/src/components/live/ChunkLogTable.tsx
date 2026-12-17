import { useCallback, useEffect, useRef, useState } from "react";
import { formatBytes } from "../../api";
import { CHUNK_CODECS, CHUNK_PAGE_SIZE, exportChunkLog, fetchChunkPage, pageCount, clampPage } from "../../chunkLog";
import type { ChunkLogPageResult } from "../../../bindings/croc-desktop/models";
import { useT } from "../../i18n";
import { codecColor } from "../CodecBar";
import LogPager from "./LogPager";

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
  const pageRef = useRef(page);
  pageRef.current = page;

  const load = useCallback(async () => {
    try {
      let res = await fetchChunkPage(pageRef.current * CHUNK_PAGE_SIZE, CHUNK_PAGE_SIZE, codec);
      const pages = pageCount(res.filtered, CHUNK_PAGE_SIZE);
      if (follow && pageRef.current !== pages - 1) {
        pageRef.current = pages - 1;
        setPage(pages - 1);
        res = await fetchChunkPage((pages - 1) * CHUNK_PAGE_SIZE, CHUNK_PAGE_SIZE, codec);
      }
      setData(res);
    } catch (e) {
      setNote(String((e as Error)?.message ?? e));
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
      <div className="stream-box" role="log" aria-live="off">
        {data.rows.map((c) => {
          const ratio = c.raw > 0 ? c.wire / c.raw : 1;
          return (
            <div key={c.seq} className="stream-row clog-row">
              <span className="stream-seq">#{c.seq}</span>
              <span className="stream-codec">
                <span className="codec-swatch" style={{ background: codecColor(c.codec) }} />
                {c.codec}
              </span>
              <span className="stream-bar" title={`${(ratio * 100).toFixed(0)}%`}>
                <span style={{ width: `${Math.min(100, ratio * 100)}%`, background: codecColor(c.codec) }} />
              </span>
              <span className="stream-bytes">
                {formatBytes(c.raw)} → {formatBytes(c.wire)}
              </span>
              <span className="stream-meta">{c.entropy >= 0 ? `H ${c.entropy.toFixed(2)}` : ""}</span>
              <span className="stream-meta">{`${c.encUs}+${c.sendUs} µs`}</span>
            </div>
          );
        })}
      </div>
      <LogPager page={clampPage(page, pages)} pages={pages} onPage={move} />
      {note && <p className="hint">{note}</p>}
    </div>
  );
}
