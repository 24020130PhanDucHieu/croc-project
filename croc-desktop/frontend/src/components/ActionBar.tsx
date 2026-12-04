import type { ReactNode } from "react";

/**
 * The one place a view puts its main action: the primary button on the right,
 * an optional secondary one before it, and a line saying why the primary is
 * unavailable. It stays at the bottom of the scrolling area so the action is
 * never buried under the form.
 */
export default function ActionBar({
  primary,
  secondary,
  hint,
}: {
  primary: ReactNode;
  secondary?: ReactNode;
  hint?: string;
}) {
  return (
    <div className="action-bar">
      {hint && (
        <p className="action-hint" aria-live="polite">
          {hint}
        </p>
      )}
      <div className="action-buttons">
        {secondary}
        {primary}
      </div>
    </div>
  );
}
