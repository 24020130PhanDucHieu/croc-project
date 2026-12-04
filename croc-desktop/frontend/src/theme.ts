// Theme application: resolves the Settings theme ("system" | "light" |
// "dark") onto the document root so the CSS token overrides in
// tokens.css ([data-theme="dark"]) take effect.

import { Settings } from "./api";

const media =
  typeof window !== "undefined" && window.matchMedia
    ? window.matchMedia("(prefers-color-scheme: dark)")
    : null;
let current: Settings["theme"] = "system";

/** fired on window whenever applyTheme changes what is on screen */
export const THEME_APPLIED = "croc:theme-applied";

/** resolve a Settings theme to the applied one; unset defaults to dark */
export function resolveTheme(theme: Settings["theme"] | "" | undefined, osDark: boolean) {
  if (theme === "light") return "light";
  if (theme === "system") return osDark ? "dark" : "light";
  return "dark";
}

export function applyTheme(theme: Settings["theme"]) {
  current = theme;
  document.documentElement.dataset.theme = resolveTheme(theme, media?.matches ?? true);
  window.dispatchEvent(new Event(THEME_APPLIED));
}

/** the theme currently on screen */
export function appliedTheme(): "light" | "dark" {
  return document.documentElement.dataset.theme === "light" ? "light" : "dark";
}

// re-resolve on OS theme changes while in "system" mode
media?.addEventListener("change", () => applyTheme(current));

/** the Settings value to show for a stored theme: unset is applied as dark */
export function normalizeTheme(theme: Settings["theme"] | "" | undefined): Settings["theme"] {
  return theme === "light" || theme === "system" || theme === "dark" ? theme : "dark";
}

/**
 * Returns a function that saves a theme with read-modify-write, one save at a
 * time, so rapid toggles are applied in order and the last one wins.
 */
export function createThemeSaver<S extends { theme: string }>(
  get: () => Promise<S>,
  save: (s: S) => Promise<void>
): (theme: S["theme"]) => Promise<void> {
  let queue: Promise<void> = Promise.resolve();
  return (theme) => {
    const run = queue.then(async () => {
      const s = await get();
      await save({ ...s, theme });
    });
    queue = run.catch(() => {}); // a failed save must not block later ones
    return run;
  };
}
