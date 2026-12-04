import { useEffect, useState } from "react";
import { App as Backend, AppStrict, Settings } from "../api";
import { MonitorState } from "../monitor";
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
  return (
    <div className="view view-wide">
      <h2 className="view-title">{t("mon.title")}</h2>
      <p className="view-lead">{t("mon.lead")}</p>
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
            <span className="badge">
              {m.decisions.length} {t("mon.decisionsWord")}
            </span>
          </>
        ) : (
          <p className="hint">{t("mon.empty")}</p>
        )}
      </div>
      <div className="dash">
        <Section id="timeline" n={1} title={t("mon.p1")} sub={t("mon.p1sub")}>
          <ProtocolTimeline m={m} />
        </Section>
        <Section id="conns" n={2} title={t("mon.p2")} sub={t("mon.p2sub")} span={6}>
          <ConnectionsPanel m={m} />
        </Section>
        <Section id="security" n={6} title={t("mon.p6")} sub={t("mon.p6sub")} span={6}>
          <SecurityPanel m={m} />
        </Section>
        <Section id="live" n={3} title={t("mon.liveTitle")} sub={t("mon.liveSub")}>
          <LiveSummary m={m} go={go} />
        </Section>
        <Section id="export" n={7} title={t("mon.p7")} sub={t("mon.p7sub")}>
          <ExportPanel hasData={has} />
        </Section>
      </div>
    </div>
  );
}
