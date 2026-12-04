import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { App as Backend, AppStrict, RunRecord, Settings, onEvent } from "../api";
import { MonitorState } from "../monitor";
import { pickForCharts } from "../runs";
import RunsPanel from "../components/runs/RunsPanel";
import RunCharts from "../components/runs/RunCharts";
import RunsExportBar from "../components/runs/RunsExportBar";
import { useT } from "../i18n";
import {
  ConnectionsPanel,
  ProtocolTimeline,
  SecurityPanel,
} from "../components/monitor/MonitorPanels";
import CodecBar from "../components/CodecBar";

function Section({
  id,
  n,
  title,
  sub,
  span = 12,
  children,
}: {
  id: string;
  n: number;
  title: string;
  sub: string;
  span?: 6 | 12;
  children: React.ReactNode;
}) {
  return (
    <section className={`card span-${span}`} id={`mon-${id}`}>
      <header className="panel-head">
        <h3 className="panel-title">
          <span className="mon-num">{n}</span> {title}
        </h3>
      </header>
      <p className="hint">{sub}</p>
      {children}
    </section>
  );
}

/** Panel 7: exports and the per-chunk trace switch. */
function ExportPanel({ hasData }: { hasData: boolean }) {
  const t = useT();
  const [msg, setMsg] = useState<string | null>(null);
  const [settings, setSettings] = useState<Settings | null>(null);
  useEffect(() => {
    AppStrict.GetSettings()
      .then(setSettings)
      .catch(() => setSettings(null));
  }, []);
  const run = async (fn: () => Promise<string>) => {
    setMsg(null);
    try {
      setMsg(t("mon.saved", { path: await fn() }));
    } catch (e) {
      setMsg(e instanceof Error ? e.message : String(e));
    }
  };
  const toggleTrace = async (on: boolean) => {
    if (!settings) return;
    setSettings({ ...settings, traceChunks: on });
    try {
      // read fresh right before saving: other pages may have changed settings
      const fresh = await AppStrict.GetSettings();
      await AppStrict.SaveSettings({ ...fresh, traceChunks: on });
    } catch {
      setSettings(settings);
    }
  };
  return (
    <>
      <div className="btn-row btn-row-start">
        <button
          className="btn btn-primary"
          disabled={!hasData}
          onClick={() => run(Backend.ExportMonitorReport)}
        >
          {t("mon.exportJson")}
        </button>
        <button className="btn btn-ghost" onClick={() => run(Backend.ExportLogs)}>
          {t("mon.exportLog")}
        </button>
      </div>
      <label className="check">
        <input
          type="checkbox"
          disabled={!settings}
          checked={!!settings?.traceChunks}
          onChange={(e) => toggleTrace(e.target.checked)}
        />
        {t("mon.traceToggle")}
      </label>
      <p className="hint">{t("mon.traceNote")}</p>
      {msg && <p className="source-note">{msg}</p>}
    </>
  );
}

function LiveSummary({ m, go }: { m: MonitorState; go: (tab: "send" | "receive") => void }) {
  const t = useT();
  const tab = m.side === "receive" ? "receive" : "send";
  const best = m.controller?.best;
  const mix: Record<string, number> = {};
  for (const c of m.chunks) mix[c.codec] = (mix[c.codec] ?? 0) + c.raw;
  return (
    <>
      <div className="kpi-row">
        <div className="kpi">
          <span className="kpi-label">{t("mon.chunks")}</span>
          <span className="kpi-value">{m.lastChunkSeq}</span>
        </div>
        <div className="kpi">
          <span className="kpi-label">{t("mon.decisionsWord")}</span>
          <span className="kpi-value">{m.decisions.length}</span>
        </div>
        <div className="kpi">
          <span className="kpi-label">{t("mon.chosen")}</span>
          <span className="kpi-value kpi-value-accent">{best ?? "—"}</span>
        </div>
      </div>
      <CodecBar mix={mix} />
      <div className="btn-row btn-row-start">
        <button className="btn btn-primary" onClick={() => go(tab)}>
          {t(tab === "receive" ? "mon.openRecv" : "mon.openSend")}
        </button>
      </div>
    </>
  );
}

export default function MonitorView({
  m,
  go,
}: {
  m: MonitorState;
  go: (tab: "send" | "receive") => void;
}) {
  const t = useT();
  const has = m.chunks.length > 0 || m.stages.length > 0;
  const [runs, setRuns] = useState<RunRecord[]>([]);
  const [pickedIds, setSelected] = useState<Set<string>>(new Set());
  // ids of runs that were deleted or cleared no longer count as selected
  const selected = useMemo(() => {
    const have = new Set(runs.map((r) => r.id));
    return new Set([...pickedIds].filter((id) => have.has(id)));
  }, [pickedIds, runs]);
  const reloadSeq = useRef(0);
  const reload = useCallback(() => {
    const mine = ++reloadSeq.current; // a slower, older response must not overwrite a newer one
    Backend.ListRuns()
      .then((r) => mine === reloadSeq.current && setRuns(r ?? []))
      .catch(() => mine === reloadSeq.current && setRuns([]));
  }, []);
  useEffect(() => {
    reload();
    // a run is saved when a transfer or comparison ends
    const offs = [
      onEvent("transfer:done", reload),
      onEvent("transfer:error", reload),
      onEvent<string>("transfer:state", (st) => st === "cancelled" && reload()),
      onEvent("compare:done", reload),
      onEvent("compare:error", reload),
    ];
    return () => offs.forEach((off) => off());
  }, [reload]);
  // monitor's final snapshot arrives just before the run is saved
  useEffect(() => {
    if (m.final) {
      const id = setTimeout(reload, 400);
      return () => clearTimeout(id);
    }
  }, [m.final, reload]);
  const chartRuns = useMemo(() => pickForCharts(runs, selected, 8), [runs, selected]);

  return (
    <div className="view view-wide">
      <h2 className="view-title">{t("mon.title")}</h2>
      <p className="view-lead">{t("runs.lead")}</p>
      <div className="dash">
        <Section id="runs" n={1} title={t("runs.title")} sub={t("runs.sub")}>
          <RunsPanel
            runs={runs}
            selected={selected}
            onSelect={setSelected}
            onChanged={reload}
            live={m}
          />
        </Section>
        <Section
          id="charts"
          n={2}
          title={t("runs.charts")}
          sub={
            selected.size > 0 ? t("runs.chartsSel", { n: selected.size }) : t("runs.chartsLatest")
          }
        >
          <RunCharts runs={chartRuns} allRuns={runs} />
        </Section>
        <Section id="export-runs" n={3} title={t("runs.export.title")} sub={t("runs.export.sub")}>
          <RunsExportBar
            selected={selected}
            total={runs.length}
            onCleared={() => {
              setSelected(new Set());
              reload();
            }}
          />
        </Section>
      </div>

      <h3 className="view-subtitle">{t("runs.current")}</h3>
      <div className="mon-head">
        {has ? (
          <>
            <span className={m.active ? "badge badge-live" : "badge"}>
              {m.active ? t("compress.live") : t("compress.final")}
            </span>
            <span className="badge">{m.side === "receive" ? t("app.receive") : t("app.send")}</span>
            <span className="badge">{(m.elapsedMs / 1000).toFixed(1)} s</span>
            <span className="badge">
              {m.lastChunkSeq} {t("mon.chunks").toLowerCase()}
            </span>
          </>
        ) : (
          <p className="hint">{t("mon.empty")}</p>
        )}
      </div>
      {has && (
        <div className="dash">
          <Section id="timeline" n={4} title={t("mon.p1")} sub={t("mon.p1sub")}>
            <ProtocolTimeline m={m} />
          </Section>
          <Section id="conns" n={5} title={t("mon.p2")} sub={t("mon.p2sub")} span={6}>
            <ConnectionsPanel m={m} />
          </Section>
          <Section id="security" n={6} title={t("mon.p6")} sub={t("mon.p6sub")} span={6}>
            <SecurityPanel m={m} />
          </Section>
          <Section id="live" n={7} title={t("mon.liveTitle")} sub={t("mon.liveSub")}>
            <LiveSummary m={m} go={go} />
          </Section>
          <Section id="export" n={8} title={t("mon.p7")} sub={t("mon.p7sub")}>
            <ExportPanel hasData={has} />
          </Section>
        </div>
      )}
    </div>
  );
}
