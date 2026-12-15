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
  return (
    <section className="card technique" aria-label={t("tech.title")}>
      <header className="panel-head">
        <h3 className="panel-title">{t("tech.title")}</h3>
        <span className="badge">
          {auto ? t("tech.auto") : active ? active.name : t("tech.custom")}
        </span>
      </header>
      <p className="hint">{t("tech.lead")}</p>
      <div className="chips">
        <button
          type="button"
          className={auto ? "chip chip-on" : "chip"}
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
            className={active?.id === p.id ? "chip chip-on" : "chip"}
            title={p.desc}
            onClick={() => onChange(p.tech)}
          >
            {p.name}
          </button>
        ))}
      </div>
      {auto && (
        <p className="hint technique-advice" aria-live="polite">
          {analyzing ? t("tech.auto.analyzing") : advice ? advice.reason : t("tech.auto.waiting")}
        </p>
      )}
      {auto && !analyzing && estimate && (
        <p className="hint technique-estimate">
          {t("tech.estimate", {
            raw: formatBytes(estimate.rawBytes),
            wire: formatBytes(estimate.wireBytes),
            pct: String(estimate.savedPct),
          })}
          {estimate.seconds !== null && estimate.rawSeconds !== null
            ? " " +
              t("tech.estimateTime", {
                t1: estimate.seconds.toFixed(1),
                t0: estimate.rawSeconds.toFixed(1),
              })
            : ""}
        </p>
      )}
      {repackSaving && (
        <p className="hint technique-repack">
          {t("tech.repackSaving", { saving: repackSaving })}
        </p>
      )}
      <div className="technique-repack-toggle">
        <label className="check">
          <input
            type="checkbox"
            checked={Boolean(value.repack)}
            onChange={(e) => set("repack", e.target.checked)}
          />
          <span className="technique-name">{t("tech.repack")}</span>
        </label>
        <span className="technique-desc">{t("tech.repack.desc")}</span>
      </div>
      <details className="disclosure-inline" key={auto ? "auto" : "manual"} open={!auto}>
        <summary>{t("tech.customize")}</summary>
        <ul className="technique-list">
          {TECHNIQUE_KEYS.map((k) => (
            <li key={k} className={dependent(k) ? "technique-off" : ""}>
              <label className="check">
                <input
                  type="checkbox"
                  checked={value[k]}
                  disabled={dependent(k)}
                  onChange={(e) => set(k, e.target.checked)}
                />
                <span className="technique-name">{t(`tech.${k}`)}</span>
              </label>
              <span className="technique-desc">{t(`tech.${k}.desc`)}</span>
            </li>
          ))}
        </ul>
        {!value.adaptive && <p className="hint">{t("tech.legacyNote")}</p>}
      </details>
    </section>
  );
}

export { FALLBACK as DEFAULT_TECHNIQUE };
