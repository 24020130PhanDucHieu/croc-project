import { useEffect, useState } from "react";
import { App as Backend, AppInfo, AppStrict, Settings } from "../api";
import ActionBar from "../components/ActionBar";
import { applyTheme, normalizeTheme } from "../theme";
import { availableLanguages, setLanguage, useT } from "../i18n";

const CURVES = ["p256", "p384", "p521", "siec", "ed25519"];
const HASHES = ["xxhash", "imohash", "md5", "highway"];

// display names for the language select, keyed by locale file name
const languageNames: Record<string, string> = {
  en: "English",
  "zh-CN": "简体中文",
  "zh-TW": "繁體中文",
  es: "Español",
  fr: "Français",
  de: "Deutsch",
  ja: "日本語",
  vi: "Tiếng Việt",
};

/** one labelled text input of the settings form */
function TextField({
  label,
  value,
  onChange,
  placeholder,
  type,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  type?: "password";
}) {
  return (
    <label className="field">
      <span className="field-label">{label}</span>
      <input
        className="input"
        type={type}
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </label>
  );
}

export default function SettingsView() {
  const t = useT();
  const [s, setS] = useState<Settings | null>(null);
  const [info, setInfo] = useState<AppInfo | null>(null);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    // an unset theme is applied as dark; show it as such
    Backend.GetSettings().then((v) =>
      setS({ ...v, theme: normalizeTheme(v.theme), language: v.language || "vi" })
    );
    Backend.GetAppInfo()
      .then(setInfo)
      .catch(() => setInfo(null));
  }, []);

  // keep the theme field in step with the status-bar switch, so saving
  // settings later does not undo it
  useEffect(() => {
    const onTheme = (e: Event) => {
      const next = (e as CustomEvent<Settings["theme"]>).detail;
      setS((prev) => (prev ? { ...prev, theme: next } : prev));
    };
    window.addEventListener("croc:theme", onTheme);
    return () => window.removeEventListener("croc:theme", onTheme);
  }, []);

  if (!s) return <div className="view" />;

  const update = <K extends keyof Settings>(key: K, value: Settings[K]) => {
    setS({ ...s, [key]: value });
    setSaved(false);
  };

  const browseDir = async () => {
    const dir = await Backend.PickDirectory();
    if (dir) update("downloadDir", dir);
  };

  const save = async () => {
    setError(null);
    try {
      // the Monitor tab owns traceChunks: keep its current value
      const fresh = await AppStrict.GetSettings().catch(() => null);
      await Backend.SaveSettings({ ...s, traceChunks: fresh?.traceChunks ?? s.traceChunks });
      applyTheme(s.theme);
      setLanguage(s.language);
      setSaved(true);
      setTimeout(() => setSaved(false), 1500);
    } catch (e) {
      setError(String(e));
    }
  };

  const relaySummary =
    [s.relayAddress, s.relayAddress6].filter((x) => x && x.trim()).join(" · ") || "—";

  return (
    <div className="view">
      <h2 className="view-title">{t("settings.title")}</h2>

      <section className="settings-section" aria-labelledby="settings-about">
        <h3 id="settings-about" className="settings-section-title">
          {t("settings.about")}
        </h3>
        <dl className="settings-meta">
          <div className="settings-meta-row">
            <dt>{t("settings.version")}</dt>
            <dd>
              <code>{info?.version ?? "…"}</code>
            </dd>
          </div>
          <div className="settings-meta-row">
            <dt>{t("settings.crocVersion")}</dt>
            <dd>
              <code>{info?.crocVersion ?? "…"}</code>
            </dd>
          </div>
          <div className="settings-meta-row">
            <dt>{t("settings.relayActive")}</dt>
            <dd className="settings-meta-relay" title={relaySummary}>
              {s.relayAddress?.trim() ? (
                <code>{s.relayAddress.trim()}</code>
              ) : (
                <span className="hint">—</span>
              )}
              {s.relayAddress6?.trim() ? (
                <code className="settings-meta-relay6">{s.relayAddress6.trim()}</code>
              ) : null}
            </dd>
          </div>
          {info?.defaultRelay ? (
            <div className="settings-meta-row">
              <dt>{t("settings.relayDefault")}</dt>
              <dd className="settings-meta-relay">
                <code>{info.defaultRelay}</code>
                {info.defaultRelay6 ? (
                  <code className="settings-meta-relay6">{info.defaultRelay6}</code>
                ) : null}
              </dd>
            </div>
          ) : null}
        </dl>
      </section>

      <section className="settings-section" aria-labelledby="settings-connection">
        <h3 id="settings-connection" className="settings-section-title">
          {t("settings.groupConnection")}
        </h3>
        <p className="hint settings-section-hint">{t("settings.relayHint")}</p>
        <div className="grid-2">
          <TextField
            label={t("settings.relayV4")}
            value={s.relayAddress}
            onChange={(v) => update("relayAddress", v)}
          />
          <TextField
            label={t("settings.relayV6")}
            value={s.relayAddress6}
            onChange={(v) => update("relayAddress6", v)}
          />
          <TextField
            label={t("settings.relayPassword")}
            type="password"
            value={s.relayPassword}
            onChange={(v) => update("relayPassword", v)}
          />
          <TextField
            label={t("settings.ip")}
            placeholder={t("settings.ipPlaceholder")}
            value={s.ip}
            onChange={(v) => update("ip", v)}
          />
          <TextField
            label={t("settings.socks5")}
            placeholder={t("settings.proxyPlaceholder")}
            value={s.socks5}
            onChange={(v) => update("socks5", v)}
          />
          <TextField
            label={t("settings.httpProxy")}
            placeholder={t("settings.proxyPlaceholder")}
            value={s.httpProxy}
            onChange={(v) => update("httpProxy", v)}
          />
        </div>
      </section>

      <section className="settings-section" aria-labelledby="settings-transfer">
        <h3 id="settings-transfer" className="settings-section-title">
          {t("settings.groupTransfer")}
        </h3>
        <label className="field">
          <span className="field-label">{t("settings.downloadDir")}</span>
          <div className="input-row">
            <input
              className="input"
              value={s.downloadDir}
              onChange={(e) => update("downloadDir", e.target.value)}
            />
            <button className="btn btn-ghost" onClick={browseDir}>
              {t("common.browse")}
            </button>
          </div>
        </label>
        <label className="field">
          <span className="field-label">{t("settings.engine")}</span>
          <select
            className="input"
            value={s.compressEngine || "desktop"}
            onChange={(e) => update("compressEngine", e.target.value)}
          >
            {["desktop", "adapt-v1", "adapt-v2", "adapt-v2-bundle"].map((id) => (
              <option key={id} value={id}>
                {t(`scn.variant.${id}`)}
              </option>
            ))}
          </select>
          <span className="hint">{t("settings.engineHint")}</span>
        </label>
        <div className="grid-2">
          <TextField
            label={t("settings.exclude")}
            placeholder={t("settings.excludePlaceholder")}
            value={s.exclude}
            onChange={(v) => update("exclude", v)}
          />
          <TextField
            label={t("settings.throttle")}
            placeholder={t("settings.throttlePlaceholder")}
            value={s.throttleUpload}
            onChange={(v) => update("throttleUpload", v)}
          />
        </div>
        <div className="checks">
          {(
            [
              ["onlyLocal", t("settings.onlyLocal")],
              ["disableLocal", t("settings.disableLocal")],
              ["noCompress", t("settings.noCompress")],
              ["overwrite", t("settings.overwrite")],
              ["forceResend", t("settings.forceResend")],
              ["zipFolder", t("settings.zipFolder")],
            ] as [keyof Settings, string][]
          ).map(([key, label]) => (
            <label className="check" key={key}>
              <input
                type="checkbox"
                checked={Boolean(s[key])}
                onChange={(e) => update(key, e.target.checked as never)}
              />
              <span>{label}</span>
            </label>
          ))}
        </div>
      </section>

      <section className="settings-section" aria-labelledby="settings-appearance">
        <h3 id="settings-appearance" className="settings-section-title">
          {t("settings.groupAppearance")}
        </h3>
        <div className="grid-2">
          <label className="field">
            <span className="field-label">{t("settings.language")}</span>
            <select
              className="input"
              value={s.language}
              onChange={(e) => update("language", e.target.value)}
            >
              <option value="system">{t("settings.langSystem")}</option>
              {availableLanguages.map((l) => (
                <option key={l} value={l}>
                  {languageNames[l] ?? l}
                </option>
              ))}
            </select>
          </label>
        </div>
      </section>

      <details className="settings-section disclosure-inline">
        <summary>{t("settings.groupAdvanced")}</summary>
        <div className="grid-2">
          <label className="field">
            <span className="field-label">{t("settings.curve")}</span>
            <select
              className="input"
              value={s.curve}
              onChange={(e) => update("curve", e.target.value)}
            >
              {CURVES.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span className="field-label">{t("settings.hash")}</span>
            <select
              className="input"
              value={s.hashAlgorithm}
              onChange={(e) => update("hashAlgorithm", e.target.value)}
            >
              {HASHES.map((h) => (
                <option key={h} value={h}>
                  {h}
                </option>
              ))}
            </select>
          </label>
        </div>
      </details>

      {error && <p className="error-text">{error}</p>}

      <ActionBar
        primary={
          <button className="btn btn-primary btn-lg" onClick={save}>
            {saved ? t("settings.saved") : t("settings.save")}
          </button>
        }
      />
    </div>
  );
}
