import { useCallback, useEffect, useRef, useState } from "react";
import {
  DECISION_KINDS,
  TERMINAL_PAGE_SIZE,
  TerminalPage,
  clampPage,
  exportDecisionLog,
  fetchTerminalPage,
  fmtClock,
  kindColor,
  pageCount,
  resolvePage,
} from "../../chunkLog";
import { useT } from "../../i18n";
import LogPager from "./LogPager";

/**
 * Controller decisions as a terminal log: one line per event, text exactly as the
 * backend writes it to the .log file. Search, kind filter, 200 lines per page,
 * follows the tail while the transfer runs.
 */
export default function DecisionTerminal({ active }: { active: boolean }) {
  const t = useT();
  const [kind, setKind] = useState("");
  const [input, setInput] = useState("");
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(0);
  const [follow, setFollow] = useState(true);
  const [data, setData] = useState<TerminalPage | null>(null);
  const [note, setNote] = useState("");
  const pageRef = useRef(page);
  pageRef.current = page;
  const box = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const id = window.setTimeout(() => {
      setQuery(input.trim());
      setPage(0);
    }, 250);
    return () => window.clearTimeout(id);
  }, [input]);

  const reqRef = useRef(0);
  const load = useCallback(async () => {
    const req = ++reqRef.current;
    try {
      let res = await fetchTerminalPage(clampPage(pageRef.current, 1e9) * TERMINAL_PAGE_SIZE, TERMINAL_PAGE_SIZE, kind, query);
      if (req !== reqRef.current) return; // a newer request superseded this one
      const target = resolvePage(pageRef.current, res.filtered, TERMINAL_PAGE_SIZE, follow);
      if (target !== pageRef.current) {
        pageRef.current = target;
        setPage(target);
        res = await fetchTerminalPage(target * TERMINAL_PAGE_SIZE, TERMINAL_PAGE_SIZE, kind, query);
        if (req !== reqRef.current) return;
      }
      setData(res);
    } catch {
      /* keep the last page on a transient error */
    }
  }, [kind, query, follow]);

  useEffect(() => {
    void load();
    if (!active) return;
    const id = window.setInterval(() => void load(), 1000);
    return () => window.clearInterval(id);
  }, [load, active, page]);

  useEffect(() => {
    const el = box.current;
    if (el && follow) el.scrollTop = el.scrollHeight;
  }, [data, follow]);

  const pages = pageCount(data?.filtered ?? 0, TERMINAL_PAGE_SIZE);
  const move = (p: number) => {
    const c = clampPage(p, pages);
    setPage(c);
    setFollow(c === pages - 1 && active);
  };
  const copy = async () => {
    const text = (data?.lines ?? []).map((l) => `${fmtClock(l.atMs)}  #${l.chunk}  ${l.kind}  ${l.text}`).join("\n");
    try {
      await navigator.clipboard.writeText(text);
      setNote(t("term.copied", { n: data?.lines.length ?? 0 }));
    } catch (e) {
      setNote(String((e as Error)?.message ?? e));
    }
  };
  const download = async () => {
    try {
      setNote(t("clog.exported", { path: await exportDecisionLog() }));
    } catch (e) {
      setNote(String((e as Error)?.message ?? e));
    }
  };

  if (!data || data.total === 0) return <p className="hint">{t("mon.noData")}</p>;
  const from = data.filtered > 0 ? data.offset + 1 : 0;
  const to = data.offset + data.lines.length;
  return (
    <div className="term">
      <div className="term-bar">
        <input
          className="input term-search"
          type="search"
          value={input}
          placeholder={t("term.search")}
          aria-label={t("term.search")}
          onChange={(e) => setInput(e.target.value)}
        />
        <select
          className="input"
          value={kind}
          aria-label={t("clog.kind")}
          onChange={(e) => {
            setKind(e.target.value);
            setPage(0);
            setFollow(active);
          }}
        >
          <option value="">{t("plog.f.all")}</option>
          {DECISION_KINDS.map((k) => (
            <option key={k} value={k}>
              {t(`dec.k.${k}`)}
            </option>
          ))}
        </select>
        {active && (
          <label className="hint pager-follow">
            <input type="checkbox" checked={follow} onChange={(e) => (e.target.checked ? (setFollow(true), setPage(pages - 1)) : setFollow(false))} />{" "}
            {t("clog.follow")}
          </label>
        )}
        <button className="btn btn-ghost btn-sm" onClick={copy}>
          {t("term.copy")}
        </button>
        <button className="btn btn-ghost btn-sm" onClick={download}>
          {t("term.download")}
        </button>
      </div>
      <p className="hint term-count">{t("term.showing", { from, to, total: data.filtered })}</p>
      {data.truncated && <p className="warn-text">{t("clog.truncated", { n: data.total, d: data.dropped })}</p>}
      <div className="term-box" ref={box} role="log" aria-live="off" tabIndex={0}>
        {data.lines.length === 0 && <div className="term-empty">{t("clog.noMatch")}</div>}
        {data.lines.map((l) => (
          <div key={l.seq} className="term-line">
            <span className="term-time">{fmtClock(l.atMs)}</span>
            <span className="term-chunk">#{l.chunk}</span>
            <span className="term-kind" style={{ color: kindColor(l.kind) }}>
              {l.kind}
            </span>
            <span className="term-text" style={{ color: kindColor(l.kind) }}>
              {l.text}
            </span>
          </div>
        ))}
      </div>
      <LogPager page={clampPage(page, pages)} pages={pages} onPage={move} />
      {note && <p className="hint">{note}</p>}
    </div>
  );
}
