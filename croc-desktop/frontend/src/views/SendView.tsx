import { useEffect, useRef, useState } from "react";
import { App as Backend, formatBytes, onEvent } from "../api";
import { TransferModel } from "../useTransfer";
import { useT } from "../i18n";
import { StartBusyError, startRecovering } from "../startRecovering";
import { isLocalRelayError, switchToPublicRelay } from "../relayError";
import ActionBar from "../components/ActionBar";
import DropZone from "../components/DropZone";
import CodeDisplay from "../components/CodeDisplay";
import RingProgress from "../components/RingProgress";
import LiveSpeedChart from "../components/LiveSpeedChart";
import TransferTopology from "../components/TransferTopology";
import CompressionPanel from "../components/CompressionPanel";
import TechniquePicker from "../components/live/TechniquePicker";
import ComparePanel from "../components/live/ComparePanel";
import LiveDetails from "../components/live/LiveDetails";
import { MonitorState, emptyMonitor } from "../monitor";
import ProcessLog from "../components/live/ProcessLog";
import { useProcessSteps } from "../useProcessSteps";
import { deriveRates } from "../compression";
import { etaSeconds, formatEta } from "../live";
import type { ProcessStep, Technique, TechniqueAdvice } from "../api";
import { createAdviceLoader, nextAuto } from "../autotech";
import { FileRow } from "../components/FileRow";

function errMsg(e: unknown): string {
  if (e instanceof Error) return e.message;
  return String(e);
}

export default function SendView({
  transfer,
  monitor = emptyMonitor(),
}: {
  transfer: TransferModel;
  monitor?: MonitorState;
}) {
  const [tech, setTech] = useState<Technique>({
    adaptive: true,
    entropySkip: true,
    backoff: true,
    zstdBest: true,
    pipeline: false,
  });
  // automatic mode picks the techniques from the files; any hand choice ends it
  const [auto, setAuto] = useState(true);
  const [analysed, setAnalysed] = useState<{
    paths: string[];
    advice: TechniqueAdvice | null;
  }>({ paths: [], advice: null });
  const adviceLoader = useRef(createAdviceLoader((p) => Backend.AnalyzeForTechnique(p)));
  const changeTech = (t: Technique) => {
    setAuto(nextAuto(auto, "manual"));
    adviceLoader.current.cancel();
    setTech(t);
  };
  const process = useProcessSteps();
  const [mode, setMode] = useState<"files" | "text">("files");
  const [paths, setPaths] = useState<string[]>([]);
  // waiting for the backend while the answer on screen is for other files
  const analyzing = auto && paths.length > 0 && analysed.paths !== paths;
  const advice = analysed.paths === paths ? analysed.advice : null;
  useEffect(() => {
    const loader = adviceLoader.current;
    if (!auto) {
      loader.cancel();
      return;
    }
    loader.load(paths, (a) => {
      setAnalysed({ paths, advice: a });
      if (a) setTech({ ...a.tech, repack: Boolean(a.repack) });
    });
    return () => loader.cancel();
  }, [auto, paths]);
  const [text, setText] = useState("");
  const [startError, setStartError] = useState<string | null>(null);
  const [relayDown, setRelayDown] = useState(false);
  const [starting, setStarting] = useState(false);
  const t = useT();

  const active = transfer.direction === "send" && transfer.phase !== "idle";
  const nothingToSend = mode === "files" ? paths.length === 0 : text.trim() === "";

  // native file drops arrive as paths from the backend
  useEffect(() => {
    return onEvent<string[]>("files:dropped", (dropped) => {
      setPaths((p) => Array.from(new Set([...p, ...dropped])));
    });
  }, []);

  const addFiles = async () => {
    const picked = await Backend.PickFiles();
    if (picked?.length) setPaths((p) => Array.from(new Set([...p, ...picked])));
  };
  const addFolder = async () => {
    const dir = await Backend.PickDirectory();
    if (dir) setPaths((p) => (p.includes(dir) ? p : [...p, dir]));
  };
  const removePath = (path: string) => setPaths((p) => p.filter((x) => x !== path));

  // folder icons: resolve which picked paths are directories
  const [dirSet, setDirSet] = useState<Set<string>>(new Set());
  useEffect(() => {
    let live = true;
    Backend.PathsIsDir(paths)
      .then((dirs) => live && setDirSet(new Set(dirs)))
      .catch(() => {});
    return () => {
      live = false;
    };
  }, [paths]);

  const start = async () => {
    setStartError(null);
    setRelayDown(false);
    setStarting(true);
    try {
      // nothing on screen but the backend still busy = a leftover transfer
      const leftover = transfer.phase === "idle";
      transfer.reset(); // a stale state from the last transfer must not look like an early event
      process.clear();
      const code = await startRecovering(
        () => (mode === "files" ? Backend.StartSendWith(paths, tech) : Backend.StartSendText(text)),
        () => Backend.CancelTransfer(),
        () => Backend.IsTransferRunning(),
        { canRecover: leftover }
      );
      transfer.begin("send", code);
    } catch (e) {
      if (isLocalRelayError(e)) {
        setRelayDown(true);
        setStartError(t("relay.localDown"));
      } else {
        setStartError(e instanceof StartBusyError ? t("start.busy") : errMsg(e));
      }
    } finally {
      setStarting(false);
    }
  };

  const startOver = () => {
    transfer.reset();
    setPaths([]);
    setText("");
    setStartError(null);
  };

  if (active) {
    return (
      <div className="view">
        <h2 className="view-title">{t("send.title")}</h2>
        <CodeDisplay code={transfer.code} />
        <StatusCard
          transfer={transfer}
          monitor={monitor}
          analysis={advice?.steps}
          steps={process.steps}
          onCancel={() => Backend.CancelTransfer()}
        />
        {(transfer.phase === "done" ||
          transfer.phase === "error" ||
          transfer.phase === "cancelled") && (
          <div className="btn-row">
            <button className="btn btn-primary" onClick={startOver}>
              {t("send.another")}
            </button>
            {transfer.phase === "done" && (
              <button className="btn btn-ghost" disabled={starting} onClick={start}>
                {t(mode === "files" ? "send.sendAgainFiles" : "send.sendAgainText")}
              </button>
            )}
          </div>
        )}
      </div>
    );
  }

  return (
    <div className="view">
      <h2 className="view-title">{t("send.title")}</h2>
      <div className="segmented">
        <button
          className={mode === "files" ? "segment segment-active" : "segment"}
          onClick={() => setMode("files")}
        >
          {t("send.files")}
        </button>
        <button
          className={mode === "text" ? "segment segment-active" : "segment"}
          onClick={() => setMode("text")}
        >
          {t("send.text")}
        </button>
      </div>

      {mode === "files" ? (
        <>
          <DropZone>
            <div className="dropzone-inner">
              <svg
                className="dropzone-glyph"
                width="30"
                height="30"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="M12 3v12" />
                <path d="m7 10 5 5 5-5" />
                <path d="M4 19h16" />
              </svg>
              <p>{t("send.dropzone")}</p>
              <p className="hint">{t("send.or")}</p>
              <div className="btn-row">
                <button className="btn btn-ghost" onClick={addFiles}>
                  {t("send.chooseFiles")}
                </button>
                <button className="btn btn-ghost" onClick={addFolder}>
                  {t("send.chooseFolder")}
                </button>
              </div>
            </div>
          </DropZone>
          {paths.length > 0 && (
            <div className="file-list file-rows">
              {paths.map((p) => (
                <FileRow
                  key={p}
                  name={p}
                  path={p}
                  isDir={dirSet.has(p)}
                  onRemove={() => removePath(p)}
                />
              ))}
            </div>
          )}
        </>
      ) : (
        <>
          <textarea
            className="text-input"
            placeholder={t("send.textPlaceholder")}
            value={text}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) =>
              e.key === "Enter" && (e.ctrlKey || e.metaKey) && text.trim() && start()
            }
            rows={6}
          />
          <p className="hint">{t("send.textLimit")}</p>
        </>
      )}

      {mode === "files" && (
        <TechniquePicker
          value={tech}
          onChange={changeTech}
          auto={auto}
          onAutoChange={setAuto}
          advice={advice}
          analyzing={analyzing}
        />
      )}
      {mode === "files" && monitor.chunks.length === 0 && monitor.stages.length === 0 && (
        <ProcessLog
          analysis={advice?.steps}
          title={t("plog.titleWhy")}
          live={process.steps}
          analyzing={analyzing}
        />
      )}
      {mode === "files" && <ComparePanel paths={paths} />}

      {startError && <p className="error-text">{startError}</p>}
      {relayDown && (
        <div className="btn-row btn-row-start">
          <button
            className="btn btn-ghost btn-sm"
            onClick={async () => {
              try {
                await switchToPublicRelay(Backend);
                setRelayDown(false);
                setStartError(t("relay.switched"));
              } catch (e) {
                setStartError(errMsg(e));
              }
            }}
          >
            {t("relay.usePublic")}
          </button>
        </div>
      )}

      <ActionBar
        hint={
          starting || !nothingToSend
            ? undefined
            : t(mode === "files" ? "action.needFiles" : "action.needText")
        }
        primary={
          <button
            className="btn btn-primary btn-lg"
            disabled={starting || nothingToSend}
            onClick={start}
          >
            {starting
              ? t("send.starting")
              : mode === "files"
                ? t("send.sendFiles")
                : t("send.sendText")}
          </button>
        }
      />
    </div>
  );
}

// StatusCard renders the state of an in-flight transfer (used by Send and
// Receive views).
export function StatusCard({
  transfer,
  monitor = emptyMonitor(),
  analysis,
  steps,
  onCancel,
  doneContent,
}: {
  transfer: TransferModel;
  monitor?: MonitorState;
  analysis?: ProcessStep[];
  steps?: ProcessStep[];
  onCancel: () => void;
  doneContent?: React.ReactNode;
}) {
  const t = useT();
  const cancellable =
    transfer.phase === "connecting" ||
    transfer.phase === "waiting" ||
    transfer.phase === "transferring";

  // re-evaluate the stall hint periodically; the interval callback (not
  // render) is where Date.now() may be read
  const [stalled, setStalled] = useState(false);
  useEffect(() => {
    if (transfer.phase !== "transferring" || transfer.lastProgressAt === null) return;
    const at = transfer.lastProgressAt;
    const t = setInterval(() => setStalled(Date.now() - at > 15000), 5000);
    return () => clearInterval(t);
  }, [transfer.phase, transfer.lastProgressAt]);

  const verifying =
    transfer.phase === "transferring" &&
    transfer.progress !== null &&
    transfer.progress.bytesTotal > 0 &&
    transfer.progress.bytesDone >= transfer.progress.bytesTotal;

  return (
    <div className="card">
      {transfer.phase === "connecting" && <p className="status pulse">{t("status.connecting")}</p>}
      {transfer.phase === "waiting" && (
        <p className="status pulse">
          {transfer.direction === "send" ? t("status.waitingSend") : t("status.waitingReceive")}
        </p>
      )}
      {transfer.phase === "transferring" &&
        (transfer.progress ? (
          <>
            <div className="hero-row">
              <RingProgress
                pct={
                  transfer.progress.bytesTotal > 0
                    ? (transfer.progress.bytesDone / transfer.progress.bytesTotal) * 100
                    : 0
                }
              />
              <div className="hero-meta">
                <span className="hero-file">{transfer.progress.filename}</span>
                <span className="hero-sub">
                  {formatBytes(transfer.progress.bytesDone)} /{" "}
                  {formatBytes(transfer.progress.bytesTotal)}
                  {transfer.progress.filesTotal > 1 &&
                    ` · ${t("progress.fileOfTotal", {
                      done: Math.min(transfer.progress.filesDone + 1, transfer.progress.filesTotal),
                      total: transfer.progress.filesTotal,
                    })}`}
                </span>
                {!verifying && (
                  <span className="hero-sub">
                    {t("live.eta")}:{" "}
                    {formatEta(
                      etaSeconds(
                        transfer.progress.bytesDone,
                        transfer.progress.bytesTotal,
                        deriveRates(transfer.samples).effectiveBps
                      )
                    )}
                  </span>
                )}
                {verifying && <span className="status pulse">{t("status.verifying")}</span>}
              </div>
            </div>
          </>
        ) : (
          <p className="status pulse">{t("status.transferring")}</p>
        ))}
      {transfer.phase === "transferring" && stalled && (
        <p className="hint">{verifying ? t("status.stallVerifying") : t("status.stall")}</p>
      )}
      {transfer.phase === "done" &&
        (doneContent ?? <p className="status status-ok">{t("status.complete")}</p>)}
      {transfer.phase === "error" && <p className="status status-err">{transfer.error}</p>}
      {transfer.phase === "cancelled" && <p className="status">{t("status.cancelled")}</p>}
      {transfer.samples.length > 0 &&
        (transfer.phase === "transferring" ||
          transfer.phase === "done" ||
          transfer.phase === "error") && (
          <>
            <TransferTopology
              samples={transfer.samples}
              phase={transfer.phase}
              direction={transfer.direction}
            />
            <LiveSpeedChart samples={transfer.samples} />
          </>
        )}
      <CompressionPanel
        samples={transfer.samples}
        stats={transfer.lastStats}
        live={transfer.phase === "transferring"}
      />
      <LiveDetails m={monitor} analysis={analysis} steps={steps} />
      {cancellable && (
        <div className="btn-row">
          <button className="btn btn-ghost" onClick={onCancel}>
            {t("common.cancel")}
          </button>
        </div>
      )}
    </div>
  );
}
