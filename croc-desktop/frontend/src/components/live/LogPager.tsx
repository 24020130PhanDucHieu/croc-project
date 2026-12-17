import { useEffect, useState } from "react";
import { useT } from "../../i18n";
import { clampPage } from "../../chunkLog";

/** First / previous / page box / next / last, shared by the chunk and decision logs. */
export default function LogPager({
  page,
  pages,
  onPage,
}: {
  page: number;
  pages: number;
  onPage: (p: number) => void;
}) {
  const t = useT();
  const [text, setText] = useState(String(page + 1));
  useEffect(() => setText(String(page + 1)), [page]);
  const go = () => onPage(clampPage(Number(text) - 1, pages));
  return (
    <div className="pager" role="group" aria-label={t("clog.pager")}>
      <button className="btn btn-ghost btn-sm" disabled={page <= 0} onClick={() => onPage(0)} aria-label={t("clog.first")}>
        «
      </button>
      <button className="btn btn-ghost btn-sm" disabled={page <= 0} onClick={() => onPage(page - 1)}>
        {t("clog.prev")}
      </button>
      <label className="pager-box">
        {t("clog.page")}
        <input
          className="input pager-input"
          inputMode="numeric"
          value={text}
          onChange={(e) => setText(e.target.value.replace(/\D/g, ""))}
          onBlur={go}
          onKeyDown={(e) => e.key === "Enter" && go()}
          aria-label={t("clog.page")}
        />
        / {pages}
      </label>
      <button
        className="btn btn-ghost btn-sm"
        disabled={page >= pages - 1}
        onClick={() => onPage(page + 1)}
      >
        {t("clog.next")}
      </button>
      <button
        className="btn btn-ghost btn-sm"
        disabled={page >= pages - 1}
        onClick={() => onPage(pages - 1)}
        aria-label={t("clog.last")}
      >
        »
      </button>
    </div>
  );
}
