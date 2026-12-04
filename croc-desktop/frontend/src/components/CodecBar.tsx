import { CODEC_ORDER, codecShares } from "../compression";
import { useT } from "../i18n";

export function codecColor(codec: string): string {
  return CODEC_ORDER.includes(codec) ? `var(--color-codec-${codec})` : "var(--color-codec-other)";
}

export function useCodecLabel() {
  const t = useT();
  return (codec: string) => {
    const key = `codec.${codec}`;
    const label = t(key);
    return label === key ? codec : label;
  };
}

/** Stacked bar of raw bytes per codec, with an optional legend. */
export default function CodecBar({
  mix,
  legend = true,
  compact = false,
}: {
  mix: Record<string, number> | undefined | null;
  legend?: boolean;
  compact?: boolean;
}) {
  const label = useCodecLabel();
  const shares = codecShares(mix);
  if (shares.length === 0) return null;
  const summary = shares.map((s) => `${label(s.codec)} ${Math.round(s.share * 100)}%`).join(", ");
  return (
    <div className={compact ? "codec-bar codec-bar-compact" : "codec-bar"}>
      <div className="codec-track" role="img" aria-label={summary}>
        {shares.map((s) => (
          <span
            key={s.codec}
            className="codec-seg"
            style={{ flexGrow: s.share, background: codecColor(s.codec) }}
            title={`${label(s.codec)} · ${(s.share * 100).toFixed(1)}%`}
          />
        ))}
      </div>
      {legend && (
        <ul className="codec-legend">
          {shares.map((s) => (
            <li key={s.codec}>
              <span className="codec-swatch" style={{ background: codecColor(s.codec) }} />
              <span className="codec-name">{label(s.codec)}</span>
              <span className="codec-pct">{Math.round(s.share * 100)}%</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
