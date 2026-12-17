import { ReactNode, useEffect, useMemo, useRef, useState } from "react";
import { ChunkRecord, Decision, ProcessStep } from "../../api";
import { useT } from "../../i18n";
import { LOG_FILTERS, LogCategory, LogItem, buildLog, filterLog } from "../../processLog";

const ICON_PATHS: Record<LogCategory, string> = {
  analyze: "M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14ZM21 21l-4.3-4.3",
  repack: "M21 8 12 3 3 8m18 0-9 5m9-5v8l-9 5m0-8L3 8m9 5v8M3 8v8l9 5",
  codec: "M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M14 4v4M8 10v4M16 16v4",
  entropy: "M3 12h4l2-6 4 12 2-6h6",
  chunk: "M4 7h16M4 12h16M4 17h10",
};

function Icon({ category }: { category: LogCategory }) {
  return (
    <svg
      viewBox="0 0 24 24"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={ICON_PATHS[category]} />
    </svg>
  );
}

export function Row({ item }: { item: LogItem }) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const expandable = Boolean(item.rows?.length);
  const body = (
    <>
      <span className={`plog-icon plog-icon-${item.category}`}>
        <Icon category={item.category} />
      </span>
      <span className="plog-main">
        <span className="plog-title">{item.title}</span>
        {item.detail && <span className="plog-detail">{item.detail}</span>}
      </span>
      {item.meta && <span className="plog-meta">{item.meta}</span>}
      {expandable && (
        <span className="plog-chev" aria-hidden="true">
          {open ? "−" : "+"}
        </span>
      )}
    </>
  );
  return (
    <li className={`plog-row plog-${item.level}`}>
      {expandable ? (
        <button
          type="button"
          className="plog-head"
          aria-expanded={open}
          aria-label={`${item.title}: ${t("plog.expand")}`}
          onClick={() => setOpen(!open)}
        >
          {body}
        </button>
      ) : (
        <div className="plog-head plog-head-static">{body}</div>
      )}
      {expandable && open && (
        <dl className="plog-rows">
          {item.rows!.map((r) => (
            <div key={r.label} className={r.best ? "plog-kv plog-kv-best" : "plog-kv"}>
              <dt>{r.label}</dt>
              <dd>{r.value}</dd>
            </div>
          ))}
        </dl>
      )}
    </li>
  );
}

/**
 * One timeline of how the transfer was prepared and run: the automatic
 * analysis, unpack/restore of zip files, and the controller's live choices
 * (entropy checks, cost table, chosen codec). Rows with a table expand.
 */
export default function ProcessLog({
  analysis,
  live,
  decisions,
  chunks,
  analyzing = false,
  title,
  bare = false,
  chunkPager,
  manual = false,
}: {
  analysis?: ProcessStep[];
  live?: ProcessStep[];
  decisions?: Decision[];
  chunks?: ChunkRecord[];
  analyzing?: boolean;
  title?: string;
  /** no card chrome, for use inside another panel */
  bare?: boolean;
  /** full paged chunk log, shown under the "Từng chunk" chip */
  chunkPager?: ReactNode;
  /** automatic mode is off: say the technique set was chosen by hand */
  manual?: boolean;
}) {
  const t = useT();
  const [filter, setFilter] = useState<"all" | LogCategory>("all");
  const items = useMemo(() => {
    const base = buildLog(analysis, live, decisions, chunks);
    if (!manual) return base;
    const note: LogItem = { id: "manual", category: "analyze", level: "info", title: t("plog.manual"), detail: t("plog.manualWhy") };
    return [note, ...base];
  }, [analysis, live, decisions, chunks, manual, t]);
  const shown = useMemo(() => filterLog(items, filter), [items, filter]);
  const box = useRef<HTMLUListElement>(null);
  const stick = useRef(true);
  useEffect(() => {
    const el = box.current;
    if (el && stick.current) el.scrollTop = el.scrollHeight;
  }, [shown.length]);
  return (
    <section className={bare ? "plog plog-bare" : "card plog"} aria-label={title ?? t("plog.title")}>
      {!bare && (
        <header className="panel-head">
          <h3 className="panel-title">{title ?? t("plog.title")}</h3>
          <span className="badge">{t("plog.count", { n: String(items.length) })}</span>
        </header>
      )}
      <div className="plog-filters" role="group" aria-label={t("plog.filter")}>
        {LOG_FILTERS.filter((f) => f === "all" || (f === "chunk" && chunkPager) || items.some((i) => i.category === f)).map((f) => (
          <button
            key={f}
            type="button"
            className={filter === f ? "plog-chip plog-chip-on" : "plog-chip"}
            aria-pressed={filter === f}
            onClick={() => setFilter(f)}
          >
            {t(`plog.f.${f}`)}
          </button>
        ))}
      </div>
      {filter === "chunk" && chunkPager ? (
        chunkPager
      ) : shown.length === 0 ? (
        <p className="hint plog-empty" aria-live="polite">
          {analyzing ? t("tech.auto.analyzing") : t("plog.empty")}
        </p>
      ) : (
        <ul
          ref={box}
          className="plog-list"
          role="log"
          aria-live="off"
          onScroll={(e) => {
            const el = e.currentTarget;
            stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 24;
          }}
        >
          {shown.map((it) => (
            <Row key={it.id} item={it} />
          ))}
        </ul>
      )}
    </section>
  );
}
