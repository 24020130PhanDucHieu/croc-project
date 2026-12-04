import { createContext, useContext, useEffect, useState } from "react";
import { MonitorEvent, onEvent } from "./api";
import { MonitorState, emptyMonitor, mergeSnapshot } from "./monitor";

/** latest measured per-connection rates, shared with the topology view */
export const LaneRatesContext = createContext<number[] | null>(null);

export function useLaneRates(): number[] | null {
  return useContext(LaneRatesContext);
}

// useMonitor lives at the app root so the Monitor tab keeps the whole
// transfer's history no matter when it is opened.
export function useMonitor(): MonitorState {
  const [state, setState] = useState<MonitorState>(emptyMonitor);
  useEffect(
    () => onEvent<MonitorEvent>("monitor:snapshot", (ev) => setState((s) => mergeSnapshot(s, ev))),
    []
  );
  return state;
}
