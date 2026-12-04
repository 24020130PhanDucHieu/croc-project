import { useCallback, useEffect, useState } from "react";
import { App as Backend, HistoryItem, RecordedBenchmarks, formatBytes, onEvent } from "../api";
import { deriveRates, formatRate } from "../compression";
import { bestSpeedups, historyTotals, reloadOnState } from "../dashboard";
import { TransferModel } from "../useTransfer";
import { useT } from "../i18n";
import TransferTopology from "../components/TransferTopology";
import LiveSpeedChart from "../components/LiveSpeedChart";

type Go = (tab: "send" | "receive" | "history" | "benchmark") => void;

function Glyph({ d }: { d: string[] }) {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {d.map((p) => (
        <path key={p} d={p} />
      ))}
    </svg>
  );
}

export default function DashboardView({ transfer, go }: { transfer: TransferModel; go: Go }) {
  const t = useT();
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const [recorded, setRecorded] = useState<RecordedBenchmarks | null>(null);

  const load = useCallback(() => {
    Backend.GetHistory()
      .then((h) => setHistory(h ?? []))
      .catch(() => setHistory([]));
  }, []);

  useEffect(() => {
    load();
    Backend.GetRecordedBenchmarks()
      .then(setRecorded)
      .catch(() => setRecorded(null));
    const offs = [
      onEvent("transfer:done", load),
      onEvent("transfer:error", load),
      onEvent<string>("transfer:state", (st) => reloadOnState(st) && load()),
    ];
    return () => offs.forEach((off) => off());
  }, [load]);

  const totals = historyTotals(history);
  const best = recorded ? bestSpeedups(recorded.final, 3) : [];
  const topX = best.length ? best[0].speedup : 0;
  const live =
    transfer.phase === "connecting" ||
    transfer.phase === "waiting" ||
    transfer.phase === "transferring";
  const rates = deriveRates(transfer.samples);
  const recent = history.slice(0, 4);

  return (
    <div className="view view-wide">
      <h2 className="view-title">{t("dash.title")}</h2>
      <div className="dash">
        <button type="button" className="action-tile span-6" onClick={() => go("send")}>
          <span className="action-glyph">
            <Glyph d={["M12 19V5", "M5 12l7-7 7 7"]} />
          </span>
          <span className="action-title">{t("dash.send")}</span>
          <span className="action-sub">{t("dash.sendSub")}</span>
        </button>
        <button type="button" className="action-tile span-6" onClick={() => go("receive")}>
          <span className="action-glyph">
            <Glyph d={["M12 5v14", "M19 12l-7 7-7-7"]} />
          </span>
          <span className="action-title">{t("dash.receive")}</span>
          <span className="action-sub">{t("dash.receiveSub")}</span>
        </button>

        <section className="card span-12">
          <header className="panel-head">
            <h3 className="panel-title">{t("dash.link")}</h3>
            {live ? (
              <button
                type="button"
                className="badge badge-live"
                onClick={() => transfer.direction && go(transfer.direction)}
              >
                {t("compress.live")} · {formatRate(rates.effectiveBps)}
              </button>
            ) : (
              <span className="badge badge-muted">{t("dash.idle")}</span>
            )}
          </header>
          <TransferTopology
            samples={transfer.samples}
            phase={transfer.phase}
            direction={transfer.direction}
            showTitle={false}
          />
          {transfer.samples.length > 1 && <LiveSpeedChart samples={transfer.samples} />}
        </section>

        <section className="card span-8">
          <header className="panel-head">
            <h3 className="panel-title">{t("dash.totals")}</h3>
          </header>
          <div className="kpi-row kpi-row-quad">
            <div className="kpi">
              <span className="kpi-label">{t("dash.transfers")}</span>
              <span className="kpi-value">{totals.transfers}</span>
            </div>
            <div className="kpi">
              <span className="kpi-label">{t("dash.moved")}</span>
              <span className="kpi-value">{formatBytes(totals.bytes)}</span>
            </div>
            <div className="kpi">
              <span className="kpi-label">{t("dash.saved")}</span>
              <span className="kpi-value kpi-value-accent">{formatBytes(totals.savedBytes)}</span>
            </div>
            <div className="kpi">
              <span className="kpi-label">{t("dash.avgSaved")}</span>
              <span className="kpi-value">
                {totals.avgSavedPct !== null ? `${totals.avgSavedPct}%` : "—"}
              </span>
            </div>
          </div>
          <span className="panel-label">{t("dash.recent")}</span>
          {recent.length === 0 ? (
            <p className="hint">{t("history.empty")}</p>
          ) : (
            <ul className="recent-list">
              {recent.map((it) => {
                const c = it.compression;
                const saved =
                  c && c.rawBytes > 0 && c.wireBytes > 0
                    ? Math.max(0, Math.round((1 - c.wireBytes / c.rawBytes) * 100))
                    : null;
                const name = it.isText
                  ? t("history.text")
                  : (it.files?.[0]?.name ?? formatBytes(it.totalSize ?? 0));
                return (
                  <li key={it.id} className="recent-row">
                    <span
                      className={`beacon ${it.status === "completed" ? "beacon-ok" : it.status === "error" ? "beacon-err" : ""}`}
                    />
                    <span className="recent-name">
                      {it.direction === "send" ? "↑" : "↓"} {name}
                    </span>
                    <span className="recent-meta">
                      {c ? formatRate(c.bytesPerSec) : formatBytes(it.totalSize ?? 0)}
                      {saved !== null && (
                        <>
                          {" · "}
                          <strong>−{saved}%</strong>
                        </>
                      )}
                    </span>
                  </li>
                );
              })}
            </ul>
          )}
          <button type="button" className="link-btn" onClick={() => go("history")}>
            {t("dash.allHistory")} →
          </button>
        </section>

        <section className="card span-4">
          <header className="panel-head">
            <h3 className="panel-title">{t("dash.proof")}</h3>
            <span className="badge">{t("bench.measured")}</span>
          </header>
          {best.length > 0 ? (
            <>
              <p className="hint">{t("dash.proofHint")}</p>
              <ul className="proof-list">
                {best.map((r) => (
                  <li key={`${r.kind}-${r.rateMbps}`} className="proof-row">
                    <span>
                      {t(`dataset.${r.kind}`)} · {r.rateMbps} Mbps
                    </span>
                    <span className="proof-x">{r.speedup.toFixed(2)}×</span>
                    <span className="proof-bar">
                      <span style={{ width: `${(r.speedup / topX) * 100}%` }} />
                    </span>
                  </li>
                ))}
              </ul>
            </>
          ) : (
            <p className="hint">{t("bench.unavailable")}</p>
          )}
          <button type="button" className="link-btn" onClick={() => go("benchmark")}>
            {t("dash.openBench")} →
          </button>
        </section>
      </div>
    </div>
  );
}
