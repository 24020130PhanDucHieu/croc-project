import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Sample, formatRate } from "../compression";
import { laneModel, shouldAnimate } from "../topology";
import type { Phase, Direction } from "../useTransfer";
import { codecColor } from "./CodecBar";
import { useT } from "../i18n";
import { useLaneRates } from "../useMonitor";

const DATA_LANES = 4;
const PER_LANE = 6;
// coordinates in "along" (sender → receiver) and "across" (lane) space
const ACROSS = 168;

interface Geo {
  along: number;
  node: number;
  relayAt: number;
  laneStart: number;
  laneEnd: number;
}

/** horizontal on wide containers; a shorter vertical stack on narrow ones */
function geometry(vertical: boolean): Geo {
  const along = vertical ? 300 : 720;
  const node = vertical ? 50 : 112;
  return { along, node, relayAt: along / 2, laneStart: node, laneEnd: along - node };
}

function laneOffsets(): number[] {
  // control lane first, then the four data lanes
  const n = DATA_LANES + 1;
  const gap = (ACROSS - 40) / (n - 1);
  return Array.from({ length: n }, (_, i) => 20 + i * gap);
}

function reducedMotion(): boolean {
  return (
    typeof window !== "undefined" &&
    !!window.matchMedia?.("(prefers-reduced-motion: reduce)").matches
  );
}

/**
 * Sender → relay → receiver with one control lane and four data lanes.
 * Packets run at a speed derived from the real delivered rate and are
 * coloured by the codecs chosen in the last interval; data lanes thin out by
 * wire ÷ raw. croc reports totals, so the split over lanes is a visual model.
 */
export default function TransferTopology({
  samples,
  phase,
  direction,
  showTitle = true,
}: {
  samples: Sample[];
  phase: Phase;
  direction: Direction | null;
  /** off when the surrounding card already carries the same heading */
  showTitle?: boolean;
}) {
  const t = useT();
  const wrap = useRef<HTMLDivElement>(null);
  const [vertical, setVertical] = useState(false);
  const packetRefs = useRef<(SVGCircleElement | null)[]>([]);
  const model = laneModel(samples, phase);
  const offsets = laneOffsets();

  useLayoutEffect(() => {
    const el = wrap.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(([e]) => setVertical(e.contentRect.width < 520));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  // map (along, across) to svg (x, y)
  const P = (a: number, c: number) => (vertical ? { x: c, y: a } : { x: a, y: c });
  const g = geometry(vertical);
  const W = vertical ? ACROSS : g.along;
  const H = vertical ? g.along : ACROSS;

  const animate = model.state === "active" && model.packetsPerSec > 0;
  const speedRef = useRef(0);
  // measured per-connection rates (Monitor) let each lane move at its own
  // speed; without them all four lanes share the total
  const laneRates = useLaneRates();
  const measured = !!laneRates && laneRates.some((r) => r > 0);
  const pps = model.packetsPerSec;
  const laneSpeedRef = useRef<number[]>([1, 1, 1, 1]);
  const laneKey = measured ? laneRates!.map((r) => r.toFixed(0)).join(",") : "";
  useEffect(() => {
    speedRef.current = pps;
    if (measured && laneRates) {
      const sum = laneRates.reduce((a, b) => a + b, 0) || 1;
      laneSpeedRef.current = [0, 1, 2, 3].map((i) =>
        Math.min(3, ((laneRates[i] ?? 0) / sum) * DATA_LANES)
      );
    } else {
      laneSpeedRef.current = [1, 1, 1, 1];
    }
    // laneKey stands in for laneRates' content
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [pps, laneKey, measured]);

  useEffect(() => {
    const circles = packetRefs.current;
    const hideAll = () => circles.forEach((c) => c && c.setAttribute("opacity", "0"));
    if (!animate || reducedMotion()) {
      hideAll();
      return;
    }
    let raf = 0;
    let idle = 0;
    const pos = [0, 0, 0, 0]; // distance travelled per lane, in "packet spacings"
    let last = performance.now();
    const geo = geometry(vertical);
    const len = geo.laneEnd - geo.laneStart;
    const spacing = len / PER_LANE;
    const tick = (now: number) => {
      const dt = Math.min(0.1, (now - last) / 1000);
      last = now;
      const run = shouldAnimate({
        active: true,
        pps: speedRef.current,
        hidden: document.hidden,
        // a view in a hidden tab (display: none) has no offsetParent
        onScreen: !!wrap.current && wrap.current.offsetParent !== null,
        reduced: false,
      });
      if (!run) {
        // nothing visible to move: check again later instead of every frame
        idle = window.setTimeout(() => {
          last = performance.now();
          raf = requestAnimationFrame(tick);
        }, 500);
        return;
      }
      {
        for (let lane = 0; lane < DATA_LANES; lane++) {
          pos[lane] += dt * speedRef.current * laneSpeedRef.current[lane];
        }
        for (let lane = 0; lane < DATA_LANES; lane++) {
          for (let j = 0; j < PER_LANE; j++) {
            const c = circles[lane * PER_LANE + j];
            if (!c) continue;
            // stagger lanes so packets do not march in lockstep
            const u = (((pos[lane] + j + lane * 0.37) % PER_LANE) + PER_LANE) % PER_LANE;
            const a = geo.laneStart + u * spacing;
            const p = P(a, offsets[lane + 1]);
            c.setAttribute("cx", p.x.toFixed(1));
            c.setAttribute("cy", p.y.toFixed(1));
            c.setAttribute("opacity", "1");
          }
        }
      }
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => {
      cancelAnimationFrame(raf);
      clearTimeout(idle);
    };
    // P depends on `vertical`; offsets are constant
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [animate, vertical]);

  const laneWidth = 6 * model.narrowing;
  const sendLabel = direction === "receive" ? t("topo.peer") : t("topo.you");
  const recvLabel = direction === "receive" ? t("topo.you") : t("topo.peer");

  // a node spans [start, start + g.node] along the path and the full lane band across
  const node = (start: number, label: string, sub: string, cls: string) => {
    const p = P(start, 4);
    const w = vertical ? ACROSS - 8 : g.node;
    const h = vertical ? g.node : ACROSS - 8;
    return (
      <g className={`topo-node ${cls}`}>
        <rect x={p.x} y={p.y} width={w} height={h} rx={12} />
        <text x={p.x + w / 2} y={p.y + h / 2 - 4} textAnchor="middle">
          {label}
        </text>
        {sub && (
          <text className="topo-node-sub" x={p.x + w / 2} y={p.y + h / 2 + 12} textAnchor="middle">
            {sub}
          </text>
        )}
      </g>
    );
  };

  return (
    <div className={`topo topo-${model.state}`} ref={wrap}>
      {showTitle && <span className="panel-label">{t("topo.title")}</span>}
      <svg
        viewBox={`0 0 ${W} ${H}`}
        role="img"
        aria-label={t("topo.aria", { rate: formatRate(model.rawBps), lanes: DATA_LANES })}
      >
        {offsets.map((c, i) => {
          const a = P(g.laneStart, c);
          const b = P(g.laneEnd, c);
          const control = i === 0;
          return (
            <g key={i}>
              {!control && model.narrowing < 1 && (
                <line
                  x1={a.x}
                  y1={a.y}
                  x2={b.x}
                  y2={b.y}
                  stroke="var(--color-rule)"
                  strokeWidth={6}
                  strokeLinecap="round"
                  opacity={0.5}
                />
              )}
              <line
                className={control ? "topo-lane topo-lane-control" : "topo-lane"}
                x1={a.x}
                y1={a.y}
                x2={b.x}
                y2={b.y}
                strokeWidth={control ? 1.5 : Math.max(1.5, laneWidth)}
              />
            </g>
          );
        })}
        {Array.from({ length: DATA_LANES * PER_LANE }, (_, k) => {
          const codec = model.colors.length ? model.colors[k % model.colors.length] : "";
          return (
            <circle
              key={k}
              ref={(el) => {
                packetRefs.current[k] = el;
              }}
              r={3.2}
              opacity={0}
              fill={codec ? codecColor(codec) : "var(--color-accent)"}
              style={{ filter: "drop-shadow(0 0 4px var(--color-glow))" }}
            />
          );
        })}
        {node(0, sendLabel, formatRate(model.rawBps), "topo-node-send")}
        {node(
          g.relayAt - g.node / 2,
          t("topo.relay"),
          model.narrowing < 1
            ? `${formatRate(model.wireBps)} ${t("topo.onWire")}`
            : `${DATA_LANES} × TCP`,
          "topo-node-relay"
        )}
        {node(g.along - g.node, recvLabel, formatRate(model.rawBps), "topo-node-recv")}
      </svg>
      <p className="topo-note">
        {model.narrowing < 1
          ? t("topo.narrowing", {
              pct: Math.round((1 - model.narrowing) * 100),
              wire: formatRate(model.wireBps),
            })
          : t("topo.noCompression")}{" "}
        {measured ? t("topo.measuredNote") : t("topo.modelNote")}
      </p>
    </div>
  );
}
