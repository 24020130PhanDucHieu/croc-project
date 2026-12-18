import { deriveRates, formatRate } from "../compression";
import { TransferModel } from "../useTransfer";
import { BenchmarkModel } from "../useBenchmark";
import { ScenarioModel } from "../useScenario";
import { useT } from "../i18n";

/** Sticky top bar: where you are, what is running. */
export default function StatusBar({
  title,
  transfer,
  bench,
  scenario,
  onOpen,
}: {
  title: string;
  transfer: TransferModel;
  bench: BenchmarkModel;
  scenario: ScenarioModel;
  onOpen: (tab: "send" | "receive" | "benchmark") => void;
}) {
  const t = useT();
  const live =
    transfer.phase === "connecting" ||
    transfer.phase === "waiting" ||
    transfer.phase === "transferring";
  const rate = deriveRates(transfer.samples).effectiveBps;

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
      {(bench.phase === "running" || scenario.phase === "running") && (
        <button type="button" className="pill pill-live" onClick={() => onOpen("benchmark")}>
          <span className="beacon beacon-live" />
          {t("app.benchmark")}
        </button>
      )}
    </header>
  );
}
