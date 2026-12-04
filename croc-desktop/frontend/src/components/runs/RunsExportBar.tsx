import { useState } from "react";
import { App as Backend } from "../../api";
import { useT } from "../../i18n";

/** Exports the selected runs (all runs when nothing is selected). */
export default function RunsExportBar({
  selected,
  total,
  onCleared,
}: {
  selected: Set<string>;
  total: number;
  onCleared: () => void;
}) {
  const t = useT();
  const [msg, setMsg] = useState<string | null>(null);
  const [error, setError] = useState(false);
  const ids = [...selected];
  const scope =
    selected.size > 0
      ? t("runs.export.selected", { n: selected.size })
      : t("runs.export.all", { n: total });
  const run = async (fn: (ids: string[]) => Promise<string>) => {
    setMsg(null);
    try {
      setError(false);
      setMsg(t("mon.saved", { path: await fn(ids) }));
    } catch (e) {
      setError(true);
      setMsg(e instanceof Error ? e.message : String(e));
    }
  };
  const clearAll = async () => {
    if (!window.confirm(t("runs.confirmClear"))) return;
    await Backend.ClearRuns().catch(() => {});
    onCleared();
  };
  return (
    <>
      <p className="hint">{t("runs.export.lead", { scope })}</p>
      <div className="btn-row btn-row-start">
        <button
          className="btn btn-primary"
          disabled={total === 0}
          onClick={() => run(Backend.ExportRunsReport)}
        >
          {t("runs.export.report")}
        </button>
        <button
          className="btn btn-ghost"
          disabled={total === 0}
          onClick={() => run(Backend.ExportRunsCSV)}
        >
          CSV
        </button>
        <button
          className="btn btn-ghost"
          disabled={total === 0}
          onClick={() => run(Backend.ExportRunsJSON)}
        >
          JSON
        </button>
        <button
          className="btn btn-ghost"
          onClick={() => Backend.OpenExportFolder().catch(() => {})}
        >
          {t("runs.export.openFolder")}
        </button>
        <button
          className="btn btn-ghost btn-danger btn-push"
          disabled={total === 0}
          onClick={clearAll}
        >
          {t("runs.clearAll")}
        </button>
      </div>
      <p className="hint">{t("runs.export.note")}</p>
      {msg && <p className={error ? "error-text" : "source-note"}>{msg}</p>}
    </>
  );
}
