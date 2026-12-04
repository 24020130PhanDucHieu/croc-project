import { ProgressPayload, formatBytes } from "../api";
import { Sample, codecShares, deriveRates, formatRate, mixDelta } from "../compression";
import { useT } from "../i18n";
import CodecBar, { codecColor, useCodecLabel } from "./CodecBar";

const TIMELINE_COLUMNS = 60;

/** Codec choice per progress interval: one stacked column per sample. */
function CodecTimeline({ samples }: { samples: Sample[] }) {
  const t = useT();
  const label = useCodecLabel();
  const cols: { key: number; mix: Record<string, number> }[] = [];
  const start = Math.max(1, samples.length - TIMELINE_COLUMNS);
  for (let i = start; i < samples.length; i++) {
    const mix = mixDelta(samples[i - 1], samples[i]);
    if (Object.keys(mix).length > 0) cols.push({ key: samples[i].t, mix });
  }
  if (cols.length < 2) return null;
  const w = 100 / TIMELINE_COLUMNS;
  const used = new Set<string>();
  cols.forEach((c) => Object.keys(c.mix).forEach((k) => used.add(k)));
  return (
    <div className="codec-timeline">
      <span className="panel-label">{t("compress.timeline")}</span>
      <svg
        viewBox="0 0 100 24"
        preserveAspectRatio="none"
        role="img"
        aria-label={t("compress.timelineAria", {
          codecs: [...used].map(label).join(", "),
        })}
      >
        {cols.map((c, i) => {
          let y = 0;
          return codecShares(c.mix).map((s) => {
            const h = s.share * 24;
            const rect = (
              <rect
                key={`${c.key}-${s.codec}`}
                x={(TIMELINE_COLUMNS - cols.length + i) * w + w * 0.1}
                y={y}
                width={w * 0.8}
                height={h}
                fill={codecColor(s.codec)}
              />
            );
            y += h;
            return rect;
          });
        })}
      </svg>
      <div className="codec-timeline-axis">
        <span>{t("compress.earlier")}</span>
        <span>{t("compress.now")}</span>
      </div>
    </div>
  );
}

function Stat({ label, value, sub }: { label: string; value: string; sub?: string }) {
  return (
    <div className="stat">
      <span className="stat-label">{label}</span>
      <span className="stat-value">{value}</span>
      {sub && <span className="stat-sub">{sub}</span>}
    </div>
  );
}

/**
 * Live view of the adaptive compression controller: what it delivers, what
 * goes on the wire, which codecs it picks and how that changes over time.
 * Rendered during and after a transfer from the samples useTransfer keeps.
 */
export default function CompressionPanel({
  samples,
  stats,
  live,
}: {
  samples: Sample[];
  stats: ProgressPayload | null;
  live: boolean;
}) {
  const t = useT();
  if (!stats) return null;
  const adaptive = (stats.rawBytes ?? 0) > 0;
  const rates = deriveRates(samples);

  if (!adaptive) {
    return (
      <section className="panel panel-muted" aria-label={t("compress.title")}>
        <header className="panel-head">
          <h3 className="panel-title">{t("compress.title")}</h3>
          <span className="badge badge-muted">{t("compress.inactive")}</span>
        </header>
        <p className="hint">{t("compress.off")}</p>
        {live && rates.effectiveBps > 0 && (
          <div className="stats-grid">
            <Stat label={t("compress.effective")} value={formatRate(rates.effectiveBps)} />
          </div>
        )}
      </section>
    );
  }

  const raw = stats.rawBytes ?? 0;
  const wire = stats.wireBytes ?? 0;
  const ratio = wire > 0 ? raw / wire : null;
  const side = stats.side === "receive" ? t("compress.sideReceive") : t("compress.sideSend");
  const shares = codecShares(stats.codecMix);
  const stored = shares.find((s) => s.codec === "stored")?.share ?? 0;

  return (
    <section className="panel" aria-label={t("compress.title")}>
      <header className="panel-head">
        <h3 className="panel-title">{t("compress.title")}</h3>
        <span className={live ? "badge badge-live" : "badge"}>
          {live ? t("compress.live") : t("compress.final")}
        </span>
      </header>
      <p className="panel-sub">{side}</p>

      <div className="stats-grid">
        <Stat
          label={t("compress.effective")}
          value={live ? formatRate(rates.effectiveBps) : formatBytes(raw)}
          sub={live ? t("compress.effectiveSub") : t("compress.deliveredSub")}
        />
        <Stat
          label={t("compress.wire")}
          value={live ? formatRate(rates.wireBps) : formatBytes(wire)}
          sub={live ? t("compress.wireSub") : t("compress.wireTotalSub")}
        />
        <Stat
          label={t("compress.gain")}
          value={
            (live ? rates.speedup : ratio) !== null
              ? `${(live ? rates.speedup! : ratio!).toFixed(2)}×`
              : "—"
          }
          sub={t("compress.gainSub")}
        />
        <Stat
          label={t("compress.saved")}
          value={rates.savedPct !== null ? `${rates.savedPct}%` : "—"}
          sub={t("compress.savedSub", { raw: formatBytes(raw), wire: formatBytes(wire) })}
        />
      </div>

      <div className="panel-block">
        <span className="panel-label">{t("compress.codecs")}</span>
        <CodecBar mix={stats.codecMix} />
      </div>

      <CodecTimeline samples={samples} />

      <dl className="panel-facts">
        {stats.side !== "receive" && (stats.linkRate ?? 0) > 0 && (
          <div>
            <dt>{t("compress.link")}</dt>
            <dd>{formatRate(stats.linkRate!)}</dd>
          </div>
        )}
        {stats.side !== "receive" && (
          <>
            <div>
              <dt>{t("compress.skips")}</dt>
              <dd>{stats.entropySkips ?? 0}</dd>
            </div>
            <div>
              <dt>{t("compress.probes")}</dt>
              <dd>{stats.probes ?? 0}</dd>
            </div>
          </>
        )}
        <div>
          <dt>{t("compress.storedShare")}</dt>
          <dd>{Math.round(stored * 100)}%</dd>
        </div>
      </dl>
    </section>
  );
}
