import { useMemo, useState } from "react";
import { App as Backend, RunRecord, formatBytes } from "../../api";
import { SortKey, filterRuns, kpis, sortRuns, speedupMap } from "../../runs";
import { MonitorState } from "../../monitor";
import { useT } from "../../i18n";

export interface RunsPanelProps {
  runs: RunRecord[];
  selected: Set<string>;
  onSelect: (s: Set<string>) => void;
  onChanged: () => void;
  live: MonitorState;
}

const COLUMNS: { key: SortKey | null; label: string }[] = [
  { key: "startedAt", label: "runs.col.time" },
  { key: null, label: "runs.col.source" },
  { key: null, label: "runs.col.file" },
  { key: null, label: "runs.col.technique" },
  { key: "durationMs", label: "runs.col.duration" },
  { key: "mbps", label: "MB/s" },
  { key: "wireBytes", label: "runs.col.wire" },
  { key: "savedPct", label: "runs.col.saved" },
  { key: null, label: "runs.col.faster" },
  { key: null, label: "SHA-256" },
  { key: null, label: "runs.col.note" },
];

function Kpi({ label, value, accent }: { label: string; value: string; accent?: boolean }) {
  return (
    <div className="kpi">
      <span className="kpi-label">{label}</span>
      <span className={accent ? "kpi-value kpi-value-accent" : "kpi-value"}>{value}</span>
    </div>
  );
}

/** KPI strip, filters and the sortable table of every saved run. */
export default function RunsPanel({ runs, selected, onSelect, onChanged, live }: RunsPanelProps) {
  const t = useT();
  const [q, setQ] = useState("");
  const [technique, setTechnique] = useState("");
  const [source, setSource] = useState("");
  const [sortBy, setSortBy] = useState<SortKey>("startedAt");
  const [dir, setDir] = useState<"asc" | "desc">("desc");

  const sp = useMemo(() => speedupMap(runs), [runs]);
  const k = useMemo(() => kpis(runs), [runs]);
  const techniques = useMemo(() => [...new Set(runs.map((r) => r.techniqueName))], [runs]);
  const shown = useMemo(
    () => sortRuns(filterRuns(runs, { q, technique, source }), sortBy, dir),
    [runs, q, technique, source, sortBy, dir]
  );

  const toggle = (id: string) => {
    const next = new Set(selected);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    onSelect(next);
  };
  const header = (key: SortKey | null) => {
    if (!key) return;
    if (sortBy === key) setDir(dir === "asc" ? "desc" : "asc");
    else {
      setSortBy(key);
      setDir("desc");
    }
  };
  const saveNote = async (r: RunRecord, note: string) => {
    if (note === (r.note ?? "")) return;
    try {
      await Backend.SetRunNote(r.id, note);
      onChanged();
    } catch {
      /* the note stays as typed until the next refresh */
    }
  };
  const remove = async (r: RunRecord) => {
    try {
      await Backend.DeleteRun(r.id);
      if (selected.has(r.id)) {
        const next = new Set(selected);
        next.delete(r.id);
        onSelect(next);
      }
      onChanged();
    } catch {
      /* already gone */
    }
  };

  return (
    <>
      <div className="kpi-row">
        <Kpi label={t("runs.kpi.count")} value={String(k.count)} />
        <Kpi label={t("runs.kpi.data")} value={formatBytes(k.totalBytes)} />
        <Kpi
          label={t("runs.kpi.saved")}
          value={k.avgSavedPct !== null ? `${k.avgSavedPct.toFixed(0)}%` : "—"}
          accent
        />
        <Kpi
          label={t("runs.kpi.faster")}
          value={k.avgSpeedup !== null ? `${k.avgSpeedup.toFixed(2)}×` : "—"}
          accent
        />
      </div>
      {k.avgSpeedup === null && runs.length > 0 && (
        <p className="hint">{t("runs.kpi.needBaseline")}</p>
      )}

      {live.active && (
        <p className="runs-live">
          <span className="beacon beacon-live" /> {t("runs.running")}: {live.lastChunkSeq} chunk ·{" "}
          {t("runs.runningNote")}
        </p>
      )}

      <div className="inspector-filters">
        <input
          className="input"
          placeholder={t("runs.search")}
          value={q}
          onChange={(e) => setQ(e.target.value)}
        />
        <select className="input" value={technique} onChange={(e) => setTechnique(e.target.value)}>
          <option value="">{t("runs.allTechniques")}</option>
          {techniques.map((x) => (
            <option key={x} value={x}>
              {x}
            </option>
          ))}
        </select>
        <select className="input" value={source} onChange={(e) => setSource(e.target.value)}>
          <option value="">{t("runs.allSources")}</option>
          <option value="truyền">{t("runs.src.transfer")}</option>
          <option value="so sánh">{t("runs.src.compare")}</option>
        </select>
        <span className="hint">
          {t("runs.shown", { n: shown.length, total: runs.length })}
          {selected.size > 0 && ` · ${t("runs.selected", { n: selected.size })}`}
        </span>
        {selected.size > 0 && (
          <button className="btn btn-ghost btn-sm" onClick={() => onSelect(new Set())}>
            {t("runs.clearSelection")}
          </button>
        )}
      </div>

      {runs.length === 0 ? (
        <p className="hint">{t("runs.empty")}</p>
      ) : (
        <div className="table-wrap runs-table">
          <table className="data-table mon-table">
            <thead>
              <tr>
                <th />
                {COLUMNS.map((c) => (
                  <th
                    key={c.label}
                    className={c.key ? "sortable" : ""}
                    onClick={() => header(c.key)}
                    aria-sort={
                      c.key && sortBy === c.key
                        ? dir === "asc"
                          ? "ascending"
                          : "descending"
                        : undefined
                    }
                  >
                    {c.label.includes(".") ? t(c.label) : c.label}
                    {c.key && sortBy === c.key ? (dir === "asc" ? " ▲" : " ▼") : ""}
                  </th>
                ))}
                <th />
              </tr>
            </thead>
            <tbody>
              {shown.map((r) => {
                const x = sp.get(r.id);
                const when = new Date(r.startedAt).toLocaleString(undefined, {
                  day: "2-digit",
                  month: "2-digit",
                  hour: "2-digit",
                  minute: "2-digit",
                });
                return (
                  <tr key={r.id} className={selected.has(r.id) ? "row-picked" : ""}>
                    <td>
                      <input
                        type="checkbox"
                        checked={selected.has(r.id)}
                        onChange={() => toggle(r.id)}
                        aria-label={t("runs.select")}
                      />
                    </td>
                    <td>{when}</td>
                    <td>
                      {r.source === "so sánh" ? t("runs.src.compare") : t("runs.src.transfer")}
                      {r.side === "receive" ? " ↓" : " ↑"}
                    </td>
                    <td className="l runs-file" title={r.fileName}>
                      {r.fileName}
                    </td>
                    <td className="l">{r.techniqueName}</td>
                    <td>
                      {r.status === "completed"
                        ? `${(r.durationMs / 1000).toFixed(1)} s`
                        : t(`runs.status.${r.status}`)}
                    </td>
                    <td>{r.mbps > 0 ? r.mbps.toFixed(2) : "—"}</td>
                    <td>{r.wireBytes > 0 ? formatBytes(r.wireBytes) : "—"}</td>
                    <td>{r.wireBytes > 0 ? `${r.savedPct.toFixed(0)}%` : "—"}</td>
                    <td
                      className={
                        x !== undefined && x > 1.05
                          ? "cell-up"
                          : x !== undefined && x < 0.95
                            ? "cell-down"
                            : ""
                      }
                    >
                      {x !== undefined ? `${x.toFixed(2)}×` : "—"}
                    </td>
                    <td>{r.hashOk === true ? "✓" : r.hashOk === false ? "✗" : "—"}</td>
                    <td className="l">
                      <input
                        className="runs-note"
                        defaultValue={r.note ?? ""}
                        placeholder="…"
                        maxLength={200}
                        onBlur={(e) => saveNote(r, e.target.value)}
                        aria-label={t("runs.col.note")}
                      />
                    </td>
                    <td>
                      <button
                        className="icon-btn"
                        onClick={() => remove(r)}
                        aria-label={t("runs.delete")}
                        title={t("runs.delete")}
                      >
                        ×
                      </button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </>
  );
}
