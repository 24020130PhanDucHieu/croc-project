import { useCallback, useEffect, useState } from "react";
import {
  App as Backend,
  BenchProgress,
  ScenarioResult,
  ScenarioStart,
  onEvent,
} from "./api";

export type ScenarioPhase = "idle" | "running" | "done" | "error";

export interface ScenarioParams {
  linkId: string;
  kind: string;
  sizeMB: number;
  variants: string[];
}

export interface ScenarioModel {
  phase: ScenarioPhase;
  /** the variant running now, or null */
  current: string | null;
  progress: Record<string, BenchProgress>;
  results: ScenarioResult[];
  error: string | null;
  params: ScenarioParams | null;
  run: (p: ScenarioParams) => Promise<void>;
  cancel: () => void;
}

// Like useBenchmark, this lives at the app root so a run keeps its progress
// and results while the user switches tabs.
export function useScenario(): ScenarioModel {
  const [phase, setPhase] = useState<ScenarioPhase>("idle");
  const [current, setCurrent] = useState<string | null>(null);
  const [progress, setProgress] = useState<Record<string, BenchProgress>>({});
  const [results, setResults] = useState<ScenarioResult[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [params, setParams] = useState<ScenarioParams | null>(null);

  useEffect(() => {
    const offs = [
      onEvent<ScenarioStart>("scenario:start", (s) => setCurrent(s.variant)),
      onEvent<BenchProgress>("scenario:progress", (p) =>
        setProgress((prev) => ({ ...prev, [p.variant]: p }))
      ),
      onEvent<ScenarioResult>("scenario:result", (r) =>
        setResults((prev) => [...prev.filter((x) => x.variant !== r.variant), r])
      ),
      onEvent<ScenarioResult[]>("scenario:done", () => {
        setCurrent(null);
        setPhase("done");
      }),
      onEvent<string>("scenario:error", (e) => {
        setCurrent(null);
        setError(e);
        setPhase("error");
      }),
    ];
    return () => offs.forEach((off) => off());
  }, []);

  const run = useCallback(async (p: ScenarioParams) => {
    setError(null);
    setResults([]);
    setProgress({});
    setCurrent(null);
    setParams(p);
    setPhase("running");
    try {
      await Backend.RunScenario(p.linkId, p.kind, p.sizeMB, p.variants);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setPhase("error");
    }
  }, []);

  const cancel = useCallback(() => {
    Backend.CancelBenchmark().catch(() => {});
  }, []);

  return { phase, current, progress, results, error, params, run, cancel };
}
