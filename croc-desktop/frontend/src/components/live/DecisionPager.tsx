import { useCallback, useEffect, useRef, useState } from "react";
import { Decision } from "../../api";
import { DECISION_KINDS, DECISION_PAGE_SIZE, clampPage, fetchDecisionPage, pageCount } from "../../chunkLog";
import type { DecisionLogPageResult } from "../../../bindings/croc-desktop/models";
import { useT } from "../../i18n";
import { decisionToItem } from "../../processLog";
import { Row } from "./ProcessLog";
import LogPager from "./LogPager";

/**
 * Every decision the controller made, as readable cards (title, reason,
 * expandable cost table) instead of one dark text wall. Newest page is
 * followed while the transfer runs.
 */
export default function DecisionPager({ active }: { active: boolean }) {
  const t = useT();
  const [kind, setKind] = useState("");
  const [page, setPage] = useState(0);
  const [follow, setFollow] = useState(true);
  const [data, setData] = useState<DecisionLogPageResult | null>(null);
  const pageRef = useRef(page);
  pageRef.current = page;

  const load = useCallback(async () => {
    try {
      let res = await fetchDecisionPage(pageRef.current * DECISION_PAGE_SIZE, DECISION_PAGE_SIZE, kind);
      const pages = pageCount(res.filtered, DECISION_PAGE_SIZE);
      if (follow && pageRef.current !== pages - 1) {
        pageRef.current = pages - 1;
        setPage(pages - 1);
        res = await fetchDecisionPage((pages - 1) * DECISION_PAGE_SIZE, DECISION_PAGE_SIZE, kind);
      }
      setData(res);
    } catch {
      /* keep the last page on a transient error */
    }
  }, [kind, follow]);

  useEffect(() => {
    void load();
    if (!active) return;
    const id = window.setInterval(() => void load(), 1000);
    return () => window.clearInterval(id);
  }, [load, active, page]);

  const pages = pageCount(data?.filtered ?? 0, DECISION_PAGE_SIZE);
  const move = (p: number) => {
    const c = clampPage(p, pages);
    setPage(c);
    setFollow(c === pages - 1 && active);
  };
  if (!data || data.total === 0) return <p className="hint">{t("mon.noData")}</p>;
  const from = data.filtered > 0 ? data.offset + 1 : 0;
  return (
    <div className="stream">
      <div className="plog-filters" role="group" aria-label={t("clog.kind")}>
        {["", ...DECISION_KINDS].map((k) => (
          <button
            key={k || "all"}
            type="button"
            className={kind === k ? "plog-chip plog-chip-on" : "plog-chip"}
            aria-pressed={kind === k}
            onClick={() => {
              setKind(k);
              setPage(0);
              setFollow(active);
            }}
          >
            {k ? t(`dec.k.${k}`) : t("plog.f.all")}
          </button>
        ))}
      </div>
      <p className="hint">{t("clog.decShowing", { from, to: data.offset + data.rows.length, total: data.filtered })}</p>
      {data.truncated && <p className="warn-text">{t("clog.truncated", { n: data.total, d: data.dropped })}</p>}
      <ul className="plog-list" role="log" aria-live="off">
        {data.rows.map((d) => (
          <Row key={d.seq} item={decisionToItem(d as unknown as Decision)} />
        ))}
      </ul>
      <LogPager page={clampPage(page, pages)} pages={pages} onPage={move} />
    </div>
  );
}
