import { useCallback, useEffect, useState } from "react";
import { ProcessStep, onEvent } from "./api";

const MAX_STEPS = 100;

/**
 * Collects the pipeline steps the backend narrates while a transfer runs
 * (unpacking before a send, restoring after a receive). clear() starts a new run.
 */
export function useProcessSteps(): { steps: ProcessStep[]; clear: () => void } {
  const [steps, setSteps] = useState<ProcessStep[]>([]);
  useEffect(
    () =>
      onEvent<ProcessStep>("process:step", (s) =>
        setSteps((prev) => [...prev.slice(-(MAX_STEPS - 1)), s])
      ),
    []
  );
  const clear = useCallback(() => setSteps([]), []);
  return { steps, clear };
}
