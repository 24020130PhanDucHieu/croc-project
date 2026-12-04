import { useCallback, useEffect, useState } from "react";
import { App as Backend, BenchProgress, BenchResult, onEvent } from "./api";

export type BenchPhase = "idle" | "running" | "done" | "error";

export interface BenchmarkModel {
  phase: BenchPhase;
  progress: Partial<Record<"legacy" | "adaptive", BenchProgress>>;
  results: BenchResult[];
  error: string | null;
  params: { kind: string; rateMbps: number; sizeMB: number } | null;
  run: (kind: string, rateMbps: number, sizeMB: number) => Promise<void>;
  cancel: () => void;
}

// useBenchmark lives at the app root (like useTransfer) so a run keeps its
// progress and results while the user switches tabs.
export function useBenchmark(): BenchmarkModel {
  const [phase, setPhase] = useState<BenchPhase>("idle");
  const [progress, setProgress] = useState<BenchmarkModel["progress"]>({});
  const [results, setResults] = useState<BenchResult[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [params, setParams] = useState<BenchmarkModel["params"]>(null);

  useEffect(() => {
    const offs = [
      onEvent<BenchProgress>("bench:progress", (p) =>
        setProgress((prev) => ({ ...prev, [p.variant]: p }))
      ),
      onEvent<BenchResult>("bench:result", (r) =>
        setResults((prev) => [...prev.filter((x) => x.variant !== r.variant), r])
      ),
      onEvent<BenchResult[]>("bench:done", () => setPhase("done")),
      onEvent<string>("bench:error", (e) => {
        setError(e);
        setPhase("error");
      }),
    ];
    return () => offs.forEach((off) => off());
  }, []);

  const run = useCallback(async (kind: string, rateMbps: number, sizeMB: number) => {
    setError(null);
    setResults([]);
    setProgress({});
    setParams({ kind, rateMbps, sizeMB });
    setPhase("running");
    try {
      await Backend.RunQuickBenchmark(kind, rateMbps, sizeMB);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setPhase("error");
    }
  }, []);

  const cancel = useCallback(() => {
    Backend.CancelBenchmark().catch(() => {});
  }, []);

  return { phase, progress, results, error, params, run, cancel };
}
