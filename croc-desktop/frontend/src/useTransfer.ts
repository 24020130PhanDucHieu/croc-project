import { useCallback, useEffect, useState } from "react";
import {
  AcceptPayload,
  DonePayload,
  OverwritePayload,
  ProgressPayload,
  TransferStateName,
  onEvent,
} from "./api";
import { Sample, pushSample } from "./compression";

// progress arrives ~every 150 ms; closer samples are merged so rate math never
// divides by a near-zero interval
const SAMPLE_MIN_GAP_MS = 100;

export type Direction = "send" | "receive";

export type Phase = TransferStateName | "idle" | "done" | "error";

export interface TransferModel {
  direction: Direction | null;
  phase: Phase;
  code: string;
  progress: ProgressPayload | null;
  lastProgressAt: number | null;
  accept: AcceptPayload | null;
  overwrite: OverwritePayload | null;
  result: DonePayload | null;
  error: string | null;
  /** progress samples for the live compression panel; kept after done */
  samples: Sample[];
  /** last progress event with stats; kept after done for the summary */
  lastStats: ProgressPayload | null;
  begin: (direction: Direction, code: string) => void;
  clearAccept: () => void;
  clearOverwrite: () => void;
  reset: () => void;
}

interface TransferData {
  direction: Direction | null;
  phase: Phase;
  code: string;
  progress: ProgressPayload | null;
  lastProgressAt: number | null;
  accept: AcceptPayload | null;
  overwrite: OverwritePayload | null;
  result: DonePayload | null;
  error: string | null;
  samples: Sample[];
  lastStats: ProgressPayload | null;
}

const initial: TransferData = {
  direction: null,
  phase: "idle",
  code: "",
  progress: null,
  lastProgressAt: null,
  accept: null,
  overwrite: null,
  result: null,
  error: null,
  samples: [],
  lastStats: null,
};

// toSample turns a progress event into a panel sample. Bytes done accumulate
// across files: when the file changes (its index, or its name) the previous
// file's total is kept. The index matters for two files with one name.
export function toSample(
  prev: Sample | undefined,
  prevEvent: ProgressPayload | null,
  p: ProgressPayload
): Sample {
  const raw = p.rawBytes ?? 0;
  let done = raw;
  if (raw <= 0) {
    const base = prev
      ? prevEvent && prevEvent.filename === p.filename && prevEvent.filesDone === p.filesDone
        ? prev.done - ((prev as SampleWithFile).fileDone ?? 0)
        : prev.done
      : 0;
    done = base + p.bytesDone;
  }
  const s: SampleWithFile = {
    t: Date.now(),
    raw,
    wire: p.wireBytes ?? 0,
    done,
    mix: p.codecMix ?? {},
    fileDone: p.bytesDone,
  };
  return s;
}

type SampleWithFile = Sample & { fileDone: number };

// useTransfer subscribes to the backend transfer events once, at the app
// root. Only one transfer can run at a time, so this is a single global
// model shared by the Send and Receive views.
export function useTransfer(): TransferModel {
  const [t, setT] = useState<TransferData>(initial);

  useEffect(() => {
    const offs = [
      onEvent<TransferStateName>("transfer:state", (state) =>
        setT((p) => ({ ...p, phase: state }))
      ),
      onEvent<ProgressPayload>("transfer:progress", (progress) =>
        setT((p) => ({
          ...p,
          progress,
          lastProgressAt: Date.now(),
          phase: "transferring",
          samples: pushSample(
            p.samples,
            toSample(p.samples[p.samples.length - 1], p.progress ?? null, progress),
            SAMPLE_MIN_GAP_MS
          ),
          lastStats: progress,
        }))
      ),
      onEvent<AcceptPayload>("transfer:accept", (accept) => setT((p) => ({ ...p, accept }))),
      onEvent<OverwritePayload>("transfer:overwrite", (overwrite) =>
        setT((p) => ({ ...p, overwrite }))
      ),
      onEvent<DonePayload>("transfer:done", (result) =>
        setT((p) => ({ ...p, result, phase: "done", progress: null, lastProgressAt: null }))
      ),
      onEvent<string>("transfer:error", (error) => setT((p) => ({ ...p, error, phase: "error" }))),
    ];
    return () => offs.forEach((off) => off());
  }, []);

  const begin = useCallback((direction: Direction, code: string) => {
    setT((p) => {
      // The backend emits its first state (e.g. "waiting" for a send)
      // synchronously with the start call, and over the server-mode HTTP+WS
      // transport that event can land before the call's promise resolves.
      // Don't regress an already-live phase back to "connecting".
      const live = p.phase === "connecting" || p.phase === "waiting" || p.phase === "transferring";
      return { ...initial, direction, code, phase: live ? p.phase : "connecting" };
    });
  }, []);
  const clearAccept = useCallback(() => setT((p) => ({ ...p, accept: null })), []);
  const clearOverwrite = useCallback(() => setT((p) => ({ ...p, overwrite: null })), []);
  const reset = useCallback(() => setT(initial), []);

  return { ...t, begin, clearAccept, clearOverwrite, reset };
}
