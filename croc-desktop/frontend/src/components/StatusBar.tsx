import { useEffect, useState } from "react";
import { AppStrict } from "../api";
import { deriveRates, formatRate } from "../compression";
import { THEME_APPLIED, appliedTheme, applyTheme, createThemeSaver } from "../theme";
import { TransferModel } from "../useTransfer";
import { BenchmarkModel } from "../useBenchmark";
import { useT } from "../i18n";

// strict calls: if the settings cannot be read, save nothing rather than
// writing defaults over the user's relay and folder settings; saves run one
// at a time so the last toggle wins
const saveTheme = createThemeSaver(AppStrict.GetSettings, AppStrict.SaveSettings);

function SunMoon({ dark }: { dark: boolean }) {
  const common = {
    width: 16,
    height: 16,
    viewBox: "0 0 24 24",
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.8,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
    "aria-hidden": true as const,
  };
  return dark ? (
    <svg {...common}>
      <path d="M20 14.5A8 8 0 0 1 9.5 4 8 8 0 1 0 20 14.5Z" />
    </svg>
  ) : (
    <svg {...common}>
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4" />
    </svg>
  );
}

/** Sticky top bar: where you are, what is running, and the theme switch. */
export default function StatusBar({
  title,
  transfer,
  bench,
  onOpen,
}: {
  title: string;
  transfer: TransferModel;
  bench: BenchmarkModel;
  onOpen: (tab: "send" | "receive" | "benchmark") => void;
}) {
  const t = useT();
  const [dark, setDark] = useState(() =>
    typeof document === "undefined" ? true : appliedTheme() === "dark"
  );
  useEffect(() => {
    const sync = () => setDark(appliedTheme() === "dark");
    window.addEventListener(THEME_APPLIED, sync);
    return () => window.removeEventListener(THEME_APPLIED, sync);
  }, []);
  const live =
    transfer.phase === "connecting" ||
    transfer.phase === "waiting" ||
    transfer.phase === "transferring";
  const rate = deriveRates(transfer.samples).effectiveBps;

  const toggleTheme = async () => {
    const next = appliedTheme() === "dark" ? "light" : "dark";
    applyTheme(next);
    window.dispatchEvent(new CustomEvent("croc:theme", { detail: next }));
    try {
      await saveTheme(next);
    } catch {
      /* backend unreachable: the switch still applies for this session */
    }
  };

  return (
    <header className="statusbar">
      <span className="statusbar-crumb">
        croc / <strong>{title}</strong>
      </span>
      <span className="statusbar-spacer" />
      {live && transfer.direction && (
        <button
          type="button"
          className="pill pill-live"
          onClick={() => onOpen(transfer.direction!)}
          title={t("status.openTransfer")}
        >
          <span className="beacon beacon-live" />
          {transfer.direction === "send" ? t("app.send") : t("app.receive")}
          {transfer.phase === "transferring" && rate > 0 ? ` · ${formatRate(rate)}` : ""}
        </button>
      )}
      {bench.phase === "running" && (
        <button type="button" className="pill pill-live" onClick={() => onOpen("benchmark")}>
          <span className="beacon beacon-live" />
          {t("app.benchmark")}
        </button>
      )}
      <button
        type="button"
        className="icon-btn"
        onClick={toggleTheme}
        aria-label={dark ? t("status.toLight") : t("status.toDark")}
        title={dark ? t("status.toLight") : t("status.toDark")}
      >
        <SunMoon dark={!dark} />
      </button>
    </header>
  );
}
