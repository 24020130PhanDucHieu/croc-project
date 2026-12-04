import { useCallback, useEffect, useState } from "react";
import { App as Backend, HistoryItem, formatBytes, onEvent } from "../api";
import { FileRow } from "../components/FileRow";
import CodecBar from "../components/CodecBar";
import { formatRate } from "../compression";
import { useT } from "../i18n";

// file names rendered per entry before collapsing into "…and N more"
const MAX_SHOWN = 5;

export default function HistoryView() {
  const [items, setItems] = useState<HistoryItem[] | null>(null);
  const t = useT();

  const load = useCallback(() => {
    Backend.GetHistory()
      .then((h) => setItems(h ?? []))
      .catch(() => setItems([]));
  }, []);

  useEffect(() => {
    load();
    // refresh when a transfer reaches any terminal state
    const offs = [
      onEvent("transfer:done", load),
      onEvent("transfer:error", load),
      onEvent<string>("transfer:state", (s) => {
        if (s === "cancelled") load();
      }),
    ];
    return () => offs.forEach((off) => off());
  }, [load]);

  const clear = async () => {
    await Backend.ClearHistory();
    load();
  };

  return (
    <div className="view">
      <div className="history-head">
        <h2 className="view-title">{t("history.title")}</h2>
        {items && items.length > 0 && (
          <button className="btn btn-ghost btn-sm" onClick={clear}>
            {t("history.clear")}
          </button>
        )}
      </div>
      {items === null ? (
        <p className="hint">{t("common.loading")}</p>
      ) : items.length === 0 ? (
        <p className="hint">{t("history.empty")}</p>
      ) : (
        <ul className="history-list">
          {items.map((item) => (
            <HistoryRow key={item.id} item={item} />
          ))}
        </ul>
      )}
    </div>
  );
}

function HistoryRow({ item }: { item: HistoryItem }) {
  const t = useT();
  const when = new Date(item.time).toLocaleString(undefined, {
    dateStyle: "medium",
    timeStyle: "short",
  });
  const extra = (item.totalFiles ?? 0) - Math.min(item.files?.length ?? 0, MAX_SHOWN);
  return (
    <li className="history-item">
      <div className="history-top">
        <span className={`history-arrow history-arrow-${item.direction}`}>
          {item.direction === "send" ? "↑" : "↓"}
        </span>
        <span className="history-verb">
          {item.direction === "send" ? t("history.sent") : t("history.received")}
        </span>
        {item.isText ? (
          <span className="history-size">{t("history.text")}</span>
        ) : (
          item.totalSize != null &&
          item.totalSize > 0 && <span className="history-size">{formatBytes(item.totalSize)}</span>
        )}
        <span className={`history-status history-status-${item.status}`}>
          {t(`history.status.${item.status}`)}
        </span>
        <time className="history-time" dateTime={item.time}>
          {when}
        </time>
      </div>
      {item.error && <p className="error-text">{item.error}</p>}
      {item.compression && item.status === "completed" && (
        <HistoryCompression c={item.compression} />
      )}
      {item.isText && item.text && <pre className="received-text history-text">{item.text}</pre>}
      {item.files && item.files.length > 0 && (
        <div className="file-list history-files file-rows">
          {item.files.slice(0, MAX_SHOWN).map((f, i) => (
            <FileRow key={i} name={f.name} path={f.path} size={f.size} />
          ))}
          {extra > 0 && <div className="file-more">{t("history.andMore", { n: extra })}</div>}
        </div>
      )}
      {item.dir && item.status === "completed" && (
        <p className="hint break-all">{t("receive.savedTo", { dir: item.dir })}</p>
      )}
    </li>
  );
}

function HistoryCompression({ c }: { c: NonNullable<HistoryItem["compression"]> }) {
  const t = useT();
  const adaptive = c.rawBytes > 0 && c.wireBytes > 0;
  const saved = adaptive ? Math.max(0, Math.round((1 - c.wireBytes / c.rawBytes) * 100)) : null;
  return (
    <div className="history-compress">
      <div className="history-compress-facts">
        <span>{formatRate(c.bytesPerSec)}</span>
        <span>{(c.durationMs / 1000).toFixed(1)} s</span>
        {adaptive ? (
          <>
            <span>
              {t("history.savedOnWire")} <strong>{saved}%</strong>
            </span>
            <span>
              {formatBytes(c.rawBytes)} → {formatBytes(c.wireBytes)}
            </span>
          </>
        ) : (
          <span>{t("history.noAdaptive")}</span>
        )}
      </div>
      {adaptive && <CodecBar mix={c.codecMix} compact legend={false} />}
    </div>
  );
}
