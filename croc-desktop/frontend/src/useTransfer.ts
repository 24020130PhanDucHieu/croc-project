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
  /** connecting, while the tailnet path is still being brought up */
  warming: boolean;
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
  warming: boolean;
}

export const initialTransfer: TransferData = {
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
  warming: false,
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

/**
 * beginTransfer applies the start call's result to the model. The backend
 * emits its events synchronously with the start call, and a transfer that
 * fails or is cancelled within milliseconds sends its terminal event before the
 * call's promise resolves. Those early events are the truth: anything already
 * past "idle" is kept, never rolled back to "connecting" (which no further
 * event would ever clear). Callers reset the model before starting so a stale
 * state from an earlier transfer cannot be mistaken for an early event.
 */
export function beginTransfer(
  prev: TransferData,
  direction: Direction,
  code: string
): TransferData {
  if (prev.phase === "idle") return { ...initialTransfer, direction, code, phase: "connecting" };
  return { ...prev, direction, code };
}

/**
 * applyState folds a backend state into the model. "tailnet-warming" is shown
 * as a flavour of connecting (a flag), so every place that reasons about the
 * phase keeps working unchanged.
 */
export function applyState(prev: TransferData, state: TransferStateName): TransferData {
  if (state === "tailnet-warming") return { ...prev, phase: "connecting", warming: true };
  return { ...prev, phase: state, warming: false };
}

// useTransfer subscribes to the backend transfer events once, at the app
// root. Only one transfer can run at a time, so this is a single global
// model shared by the Send and Receive views.
export function useTransfer(): TransferModel {
  const [t, setT] = useState<TransferData>(initialTransfer);

  useEffect(() => {
    const offs = [
      onEvent<TransferStateName>("transfer:state", (state) => setT((p) => applyState(p, state))),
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

  const begin = useCallback(
    (direction: Direction, code: string) => setT((p) => beginTransfer(p, direction, code)),
    []
  );
  const clearAccept = useCallback(() => setT((p) => ({ ...p, accept: null })), []);
  const clearOverwrite = useCallback(() => setT((p) => ({ ...p, overwrite: null })), []);
  const reset = useCallback(() => setT(initialTransfer), []);

  return { ...t, begin, clearAccept, clearOverwrite, reset };
}
