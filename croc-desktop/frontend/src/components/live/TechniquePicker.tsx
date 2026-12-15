import { useEffect, useState } from "react";
import { App as Backend, formatBytes, Technique, TechniqueAdvice, TechniquePreset } from "../../api";
import { TECHNIQUE_KEYS } from "../../live";
import { useT } from "../../i18n";
import { estimateSend, formatRepackSaving } from "../../autotech";

const FALLBACK: Technique = {
  adaptive: true,
  entropySkip: true,
  backoff: true,
  zstdBest: true,
  pipeline: false,
  repack: false,
};


const ICON_PATHS: Record<string, string> = {
  adaptive: "M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0M14 4v4M8 10v4M16 16v4",
  entropySkip: "M3 12h4l2-6 4 12 2-6h6",
  backoff: "M12 7v5l3 2M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18Z",
  zstdBest: "M13 2 4 14h7l-1 8 9-12h-7l1-8Z",
  pipeline: "M4 7h10l-3-3m3 3-3 3M20 17H10l3-3m-3 3 3 3",
  repack: "M21 8 12 3 3 8m18 0-9 5m9-5v8l-9 5m0-8L3 8m9 5v8M3 8v8l9 5",
};

function TechIcon({ name }: { name: string }) {
  return (
    <svg
      className="tmod-icon"
      viewBox="0 0 24 24"
      width="18"
      height="18"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={ICON_PATHS[name] ?? ICON_PATHS.adaptive} />
    </svg>
  );
}

const same = (a: Technique, b: Technique) => TECHNIQUE_KEYS.every((k) => a[k] === b[k]);

/**
 * Chooses which compression techniques this transfer uses: a preset or each
 * switch on its own. Switching everything off is croc's own behaviour, so the
 * same file can be sent both ways and compared.
 */
export default function TechniquePicker({
  value,
  onChange,
  auto,
  onAutoChange,
  advice,
  analyzing = false,
}: {
  value: Technique;
  /** a preset or a single switch chosen by hand (turns automatic mode off) */
  onChange: (t: Technique) => void;
  auto: boolean;
  onAutoChange: (on: boolean) => void;
  advice: TechniqueAdvice | null;
  analyzing?: boolean;
}) {
  const t = useT();
  const estimate = estimateSend(advice);
  const repackSaving = formatRepackSaving(advice?.repackSaving);
  const [presets, setPresets] = useState<TechniquePreset[]>([]);
  useEffect(() => {
    Backend.GetTechniquePresets()
      .then(setPresets)
      .catch(() => setPresets([]));
  }, []);
  const active = auto ? undefined : presets.find((p) => same(p.tech, value));
  const set = (k: keyof Technique, on: boolean) => onChange({ ...value, [k]: on });
  // the switches below the controller only mean something when it is on
  const dependent = (k: keyof Technique) => k !== "adaptive" && !value.adaptive;
  const mode = auto ? t("tech.auto") : active ? active.name : t("tech.custom");
  const modeOn = (id: string) => (id === "auto" ? auto : active?.id === id);
  const module = (k: keyof Technique, disabled = false) => {
    const on = Boolean(value[k]);
    const name = t(`tech.${k}`);
    const desc = t(`tech.${k}.desc`);
    return (
      <li key={k} className={"tmod" + (on ? " tmod-on" : "") + (disabled ? " tmod-off" : "")}>
        <button
          type="button"
          role="switch"
          aria-checked={on}
          aria-label={name}
          aria-describedby={`tdesc-${k}`}
          disabled={disabled}
          className="tmod-btn"
          onClick={() => set(k, !on)}
        >
          <TechIcon name={k} />
          <span className="tmod-name" title={name}>
            {name}
          </span>
          <span className="tmini" aria-hidden="true">
            <span className="tmini-knob" />
          </span>
        </button>
        <span id={`tdesc-${k}`} role="tooltip" className="tmod-tip">
          {desc}
          {k === "repack" && repackSaving ? ` — ${t("tech.repackSaving", { saving: repackSaving })}` : ""}
        </span>
        {k === "repack" && repackSaving && (
          <span className="tmod-gain">~{repackSaving}</span>
        )}
      </li>
    );
  };
  return (
    <section className="card technique tpanel" aria-label={t("tech.title")}>
      <header className="panel-head">
        <h3 className="panel-title">
          {t("tech.title")}
          <span className="tinfo" tabIndex={0} role="note" aria-label={t("tech.lead")} title={t("tech.lead")}>
            i
          </span>
        </h3>
        <span className="badge">{mode}</span>
      </header>
      <div className="tseg" role="group" aria-label={t("tech.title")}>
        <button
          type="button"
          className={modeOn("auto") ? "tseg-btn tseg-on" : "tseg-btn"}
          aria-pressed={auto}
          title={t("tech.auto.desc")}
          onClick={() => onAutoChange(!auto)}
        >
          {t("tech.auto")}
        </button>
        {presets.map((p) => (
          <button
            key={p.id}
            type="button"
            className={modeOn(p.id) ? "tseg-btn tseg-on" : "tseg-btn"}
            aria-pressed={modeOn(p.id)}
            title={p.desc}
            onClick={() => onChange(p.tech)}
          >
            {p.name}
          </button>
        ))}
      </div>
      {auto && (
        <div className="treadout" aria-live="polite">
          {analyzing ? (
            <span className="treadout-msg">{t("tech.auto.analyzing")}</span>
          ) : advice ? (
            <>
              <span className="tcell" title={advice.reason}>
                <b>entropy</b>
                {advice.entropy.toFixed(1)}
              </span>
              {advice.linkMBps > 0 && (
                <span className="tcell">
                  <b>link</b>
                  {advice.linkMBps.toFixed(1)} MB/s
                </span>
              )}
              {estimate && (
                <span className="tcell tcell-hi">
                  <b>wire</b>
                  {formatBytes(estimate.wireBytes)} (-{estimate.savedPct}%)
                </span>
              )}
              {estimate && estimate.seconds !== null && estimate.rawSeconds !== null && (
                <span className="tcell">
                  <b>time</b>
                  {estimate.seconds.toFixed(1)}s / {estimate.rawSeconds.toFixed(1)}s
                </span>
              )}
              <span className="tcell tcell-chain">
                {TECHNIQUE_KEYS.filter((k) => advice.tech[k]).map((k) => (
                  <i key={k}>{k}</i>
                ))}
              </span>
            </>
          ) : (
            <span className="treadout-msg">{t("tech.auto.waiting")}</span>
          )}
        </div>
      )}
      <div className={"thero" + (value.repack ? " thero-on" : "")}>
        <span className="thero-icon" aria-hidden="true">
          <TechIcon name="repack" />
        </span>
        <div className="thero-main">
          <span className="thero-kicker">
            {auto ? "AUTO" : "MANUAL"} · {value.repack ? "ON" : "OFF"}
          </span>
          <strong className="thero-title">{t("tech.repack")}</strong>
          <span className="thero-sub" title={t("tech.repack.desc")}>
            {repackSaving
              ? t("tech.repackSaving", { saving: repackSaving })
              : auto && advice && !analyzing
                ? t("tech.auto.desc")
                : t("tech.repack.desc")}
          </span>
        </div>
        <button
          type="button"
          role="switch"
          aria-checked={Boolean(value.repack)}
          aria-label={t("tech.repack")}
          className="tswitch"
          title={t("tech.repack.desc")}
          onClick={() => set("repack", !value.repack)}
        >
          <span className="tswitch-knob" aria-hidden="true" />
        </button>
      </div>
      <details className="disclosure-inline" key={auto ? "auto" : "manual"} open={!auto}>
        <summary>{t("tech.customize")}</summary>
        <ul className="tgrid">{TECHNIQUE_KEYS.map((k) => module(k, dependent(k)))}</ul>
        {!value.adaptive && <p className="hint">{t("tech.legacyNote")}</p>}
      </details>
    </section>
  );
}

export { FALLBACK as DEFAULT_TECHNIQUE };
