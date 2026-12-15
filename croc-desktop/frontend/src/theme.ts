// Theme application: resolves the Settings theme ("system" | "light" |
// "dark") onto the document root so the CSS token overrides in
// tokens.css ([data-theme="dark"]) take effect.

import { Settings } from "./api";


/** fired on window whenever applyTheme changes what is on screen */
export const THEME_APPLIED = "croc:theme-applied";

/** the app is light-only: every stored value (including the old "dark") shows light */
export function resolveTheme(_theme?: Settings["theme"] | "", _osDark?: boolean): "light" {
  return "light";
}

export function applyTheme(theme: Settings["theme"]) {
  document.documentElement.dataset.theme = resolveTheme(theme);
  window.dispatchEvent(new Event(THEME_APPLIED));
}

/** the theme currently on screen */
export function appliedTheme(): "light" | "dark" {
  return document.documentElement.dataset.theme === "light" ? "light" : "dark";
}


/** the Settings value to store: always light */
export function normalizeTheme(_theme?: Settings["theme"] | ""): Settings["theme"] {
  return "light";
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
