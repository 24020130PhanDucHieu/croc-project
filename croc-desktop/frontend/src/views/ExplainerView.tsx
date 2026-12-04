import { useEffect, useState } from "react";
import { App as Backend, ControllerFacts, ProtocolFacts, RecordedBenchmarks } from "../api";
import { MonitorState } from "../monitor";
import { buildSections } from "../explainer";
import { useT } from "../i18n";

/** [codec][position][data] → AES-256-GCM, drawn to scale-ish */
function FrameDiagram() {
  const t = useT();
  return (
    <svg
      className="exp-diagram"
      viewBox="0 0 640 96"
      role="img"
      aria-label={t("exp.chunking.title")}
    >
      <g className="exp-box exp-box-accent">
        <rect x="4" y="18" width="70" height="40" rx="6" />
        <text x="39" y="43" textAnchor="middle">
          codec
        </text>
      </g>
      <g className="exp-box">
        <rect x="80" y="18" width="110" height="40" rx="6" />
        <text x="135" y="43" textAnchor="middle">
          vị trí 8 B
        </text>
      </g>
      <g className="exp-box">
        <rect x="196" y="18" width="300" height="40" rx="6" />
        <text x="346" y="43" textAnchor="middle">
          dữ liệu file ≤ 32 KiB (đã mã hóa bằng codec)
        </text>
      </g>
      <path className="exp-arrow" d="M502 38 H548" markerEnd="url(#exp-arrowhead)" />
      <g className="exp-box exp-box-accent">
        <rect x="552" y="18" width="84" height="40" rx="6" />
        <text x="594" y="43" textAnchor="middle">
          AES-GCM
        </text>
      </g>
      <text className="exp-caption" x="4" y="84">
        1 B
      </text>
      <defs>
        <marker
          id="exp-arrowhead"
          viewBox="0 0 10 10"
          refX="9"
          refY="5"
          markerWidth="6"
          markerHeight="6"
          orient="auto"
        >
          <path d="M0 0 L10 5 L0 10 z" className="exp-arrowhead" />
        </marker>
      </defs>
    </svg>
  );
}

/** chunk → entropy check → cost model → codec → encrypt → 4 connections */
function FlowDiagram() {
  const steps = ["chunk", "entropy cao?", "mô hình chi phí", "codec", "AES-GCM", "4 × TCP"];
  return (
    <div className="exp-flow" aria-hidden="true">
      {steps.map((s, i) => (
        <span key={s} className="exp-flow-step">
          {s}
          {i < steps.length - 1 && <span className="exp-flow-arrow">→</span>}
        </span>
      ))}
    </div>
  );
}

export default function ExplainerView({
  m,
  openMonitor,
}: {
  m: MonitorState;
  openMonitor: (panel: string) => void;
}) {
  const t = useT();
  const [facts, setFacts] = useState<ProtocolFacts | null>(null);
  const [ctl, setCtl] = useState<ControllerFacts | null>(null);
  const [rec, setRec] = useState<RecordedBenchmarks | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    Promise.all([Backend.GetProtocolFacts(), Backend.GetControllerConfig()])
      .then(([f, c]) => {
        setFacts(f);
        setCtl(c);
      })
      .catch(() => setFailed(true));
    Backend.GetRecordedBenchmarks()
      .then(setRec)
      .catch(() => setRec(null));
  }, []);

  if (!facts || !ctl) {
    return (
      <div className="view view-wide">
        <h2 className="view-title">{t("exp.title")}</h2>
        <p className="hint">{failed ? t("exp.unavailable") : t("common.loading")}</p>
      </div>
    );
  }
  const sections = buildSections(facts, ctl, rec, m);
  return (
    <div className="view view-wide">
      <h2 className="view-title">{t("exp.title")}</h2>
      <p className="view-lead">{t("exp.lead")}</p>
      <nav className="exp-toc">
        {sections.map((s, i) => (
          <a key={s.id} href={`#exp-${s.id}`}>
            {i + 1}. {t(`exp.${s.id}.title`)}
            {s.active && <span className="beacon beacon-live" />}
          </a>
        ))}
      </nav>
      {sections.map((s, i) => (
        <section key={s.id} id={`exp-${s.id}`} className="card exp-section">
          <header className="panel-head">
            <h3 className="panel-title">
              <span className="mon-num">{i + 1}</span> {t(`exp.${s.id}.title`)}
            </h3>
            {s.active ? (
              <span className="badge badge-live">{t("exp.activeNow")}</span>
            ) : (
              <span className="badge badge-muted">{t("exp.idle")}</span>
            )}
          </header>
          <p>{t(`exp.${s.id}.what`)}</p>
          <p className="hint">{t(`exp.${s.id}.why`)}</p>
          {s.id === "chunking" && <FrameDiagram />}
          {s.id === "controller" && <FlowDiagram />}
          {s.formula && <pre className="exp-formula">{s.formula}</pre>}
          <div className="exp-grid">
            <div>
              <span className="panel-label">{t("exp.params")}</span>
              <dl className="kv">
                {s.params.map((p) => (
                  <div key={p.labelKey + p.value}>
                    <dt>{t(p.labelKey)}</dt>
                    <dd>{p.value}</dd>
                  </div>
                ))}
              </dl>
              <p className="source-note">{t("exp.fromCode")}</p>
            </div>
            <div>
              <span className="panel-label">{t("exp.evidence")}</span>
              {s.evidence.length > 0 && (
                <dl className="kv">
                  {s.evidence.map((e) => (
                    <div key={e.labelKey + e.value}>
                      <dt>
                        {t(e.labelKey)}
                        <span className={`exp-src exp-src-${e.source}`}>
                          {t(`exp.src.${e.source}`)}
                        </span>
                      </dt>
                      <dd>{e.value}</dd>
                    </div>
                  ))}
                </dl>
              )}
              {s.evidence.some((e) => e.ref) && (
                <p className="source-note">
                  {t("bench.source")}{" "}
                  <code>
                    {s.evidence
                      .filter((e) => e.ref)
                      .map((e) => e.ref)
                      .join("; ")}
                  </code>
                </p>
              )}
              {s.noteKey && <p className="hint">{t(s.noteKey)}</p>}
            </div>
          </div>
          <div className="exp-foot">
            {s.refs.length > 0 && (
              <span className="source-note">
                {t("exp.refs")}: {s.refs.join(" · ")}
              </span>
            )}
            <button type="button" className="link-btn" onClick={() => openMonitor(s.panel)}>
              {t("exp.seeInMonitor")} →
            </button>
          </div>
        </section>
      ))}
    </div>
  );
}
