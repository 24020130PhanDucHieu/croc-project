# Mission Control GUI Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (inline) to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace croc-desktop's visual design with a dark "Mission Control" look and a Sidebar + Dashboard layout that puts the adaptive-compression evidence front and centre, keeping every existing feature and backend call.

**Architecture:** Frontend only (`croc-desktop/frontend/src`). New design tokens and a rewritten stylesheet split by area; a new app shell (sidebar, top status bar, mobile bottom bar) and a new default **Dashboard** view; a live speed chart built from the samples `useTransfer` already keeps; existing views restyled onto the new system. Go backend, bindings and event names are unchanged.

**Tech Stack:** React + TypeScript + Vite, plain CSS with tokens, inline SVG charts (no new runtime dependency), vitest, eslint/prettier, Playwright MCP for visual checks.

**Spec:** User choices 2026-12-03: style = "Mission Control (tối, kỹ thuật)", layout = "Sidebar + Dashboard". Features to keep: everything in the current app (Send, Receive incl. QR/camera, History, Benchmark incl. in-app A/B run, Logs, Relay, Settings incl. theme + language, live compression panel). Previous plan: `docs/superpowers/plans/2026-12-03-gui-proof-of-improvements.md`.

## Global Constraints

- Dark is the default theme; Light remains selectable in Settings and must stay readable (a light variant of the same tokens). "System" follows the OS.
- Every colour/size/motion value comes from `tokens.css`; components never hard-code colours.
- Works from 360 px (bottom bar) to wide desktop; no horizontal page scroll; respects `prefers-reduced-motion`.
- No new npm runtime dependencies; fonts stay the bundled Space Grotesk / Inter / JetBrains Mono.
- All visible strings through i18n (`en.json` + `vi.json`, vi covers every en key — existing test).
- Backup every edited file to `.superpowers/sdd/2026-12-03-mission-control/backup/` first (no git history).
- Disk is nearly full (~0.8 GB): no extra builds beyond `npm run build` and one `go build` of the exe; run `go clean -cache` before the exe build.

## Review Focus

- Live transfer with no adaptive stats (stock peer / compression off): dashboard and live chart show plain speed, no NaN/0×.
- Switching tabs mid-transfer or mid-benchmark keeps state (views stay mounted).
- Light theme and 360 px width on every view, including modals (accept/overwrite) and camera scan.
- Keyboard: Esc still cancels; focus rings visible on dark; sidebar navigable by Tab.
- Long file names / long code phrases / Vietnamese labels do not overflow cards or the sidebar.

---

### Task 1: Design system — tokens, base styles, design.md

**Files:** Modify `tokens.css`, `theme.ts` (default "system" → dark when OS has no preference is not possible; keep OS-follow, but `index.html` sets `data-theme="dark"` before React loads), `index.html`; replace `styles.css` with `styles/base.css`, `styles/shell.css`, `styles/components.css`, `styles/views.css` imported from `main.tsx`; rewrite `croc-desktop/design.md` (theme "Mission Control").

- Tokens: surfaces `--color-bg` (#0A0E14-ish oklch), `--color-surface`, `--color-surface-2`, `--color-line`, `--color-ink`, `--color-ink-2`, `--color-muted`, accent `--color-accent` (cyan-teal) + `--color-accent-2` (electric blue), `--color-glow` (accent at low alpha), `--color-ok/warn/error`, codec + chart tokens kept by name. Light variant under `[data-theme="light"]`.
- Keep all existing class names used by views until Task 4 restyles them, so the app never breaks between tasks.
- [ ] Step 1: `npx tsc --noEmit && npx eslint src --max-warnings=0 && npx vitest run` → PASS before and after.
- [ ] Step 2: Playwright screenshot Send view dark + light at 1280 px to check nothing is unstyled.

### Task 2: App shell — sidebar, status bar, Dashboard

**Files:** Create `components/Sidebar.tsx`, `components/StatusBar.tsx`, `views/DashboardView.tsx`, `dashboard.ts`, `dashboard.test.ts`; modify `App.tsx` (tab `home` first and default), i18n keys.

**Interfaces:**
- `dashboard.ts`: `bestSpeedups(rows: RecordedFinalRow[], n: number): SpeedupRow[]` (top n by speedup, ties by kind order) and `historyTotals(items: HistoryItem[]): { transfers: number; bytes: number; savedBytes: number; avgSavedPct: number | null }` (completed items only; savedBytes = Σ(raw − wire) over items with compression).
- Sidebar: logo, nav items with icons + labels, active indicator glow, footer with croc version and relay/transfer status dot. Collapses to the bottom bar ≤ 720 px.
- StatusBar (top of content): current view title, live transfer pill (phase + speed) clickable to jump to Send/Receive, benchmark-running pill.
- Dashboard: two large action tiles (Gửi / Nhận) that switch tab; "Lần truyền đang chạy" card when active (mini live chart + gain ×); KPI row from `historyTotals`; "Bằng chứng" card with `bestSpeedups` (top 3) + link to Benchmark; last 3 history items.

- [ ] Step 1: failing vitest for `bestSpeedups` (log/50 3.76 first; n respected; empty input → []) and `historyTotals` (ignores non-completed; null avg when no compression).
- [ ] Step 2: run → FAIL; Step 3: implement; Step 4: `npx vitest run && npx tsc --noEmit && npx eslint src --max-warnings=0` → PASS.

### Task 3: Live transfer screen

**Files:** Create `components/LiveSpeedChart.tsx`, `speedSeries.ts`, `speedSeries.test.ts`, `components/RingProgress.tsx`; modify `components/CompressionPanel.tsx`, `views/SendView.tsx` (StatusCard), `components/CodeDisplay.tsx`, `components/ProgressBar.tsx`.

**Interfaces:**
- `speedSeries(samples: Sample[], windowMs = 1000): { t: number; effective: number; wire: number }[]` — per-interval rates from consecutive samples, smoothed over `windowMs`, never negative or NaN; empty for < 2 samples.
- LiveSpeedChart: SVG area chart, two series (effective = accent glow area, wire = thin line), auto-scaled y with 3 gridlines and unit labels, last value callout; static (no animation) under reduced motion.
- RingProgress: circular percent with centre label, used in the transfer hero.
- Transfer layout: hero row (code phrase or "Đang nhận", ring progress, file name), LiveSpeedChart full width, CompressionPanel as KPI grid + codec mix + codec timeline.

- [ ] Step 1: failing vitest for `speedSeries` (two samples 1 s apart, done +10 MB, wire +4 MB → effective 10e6, wire 4e6; non-adaptive samples → wire equals effective; out-of-order or equal timestamps skipped).
- [ ] Step 2–4: fail, implement, PASS (vitest, tsc, eslint).

### Task 3b: Realtime transfer topology ("Đường truyền")

Approved prompt: `.claude/prompt-optimizer/sessions/session_1796288332795/session.json` (score 86).

**Files:** Create `topology.ts`, `topology.test.ts`, `components/TransferTopology.tsx`; modify `DashboardView.tsx`, `SendView.tsx` (StatusCard), `styles/views.css` (or `styles.css`), i18n.

**Interfaces:**
- `laneModel(samples: Sample[], phase: Phase, lanes = 4): { state: "idle"|"connecting"|"active"|"done"|"error"; rawBps: number; wireBps: number; narrowing: number /* wire/raw in (0,1], 1 without adaptive */; packetsPerSec: number /* per lane, 0..12, log-scaled from rawBps */; colors: string[] /* codec names weighted by last-interval mixDelta, length 10, empty without adaptive */ }`.
- `TransferTopology`: SVG sender → relay → receiver, 1 control lane + 4 data lanes; packets animated with `requestAnimationFrame`, paused when `document.hidden`, no transfer, or `prefers-reduced-motion`; wire-side lane thickness × narrowing; caption states the 4-lane split is a visual model of the totals (backend has no per-connection counters). Vertical layout ≤ 560 px.
- [ ] Step 1: failing vitest for `laneModel` (no samples → idle, 0 rates; connecting phase → connecting; adaptive samples → narrowing = wire/raw, colors only from codecs in the last interval; non-adaptive → narrowing 1, colors []; 0 rate → packetsPerSec 0; done/error phases map through).
- [ ] Step 2–4: fail, implement, PASS.

### Task 3c: Light/Dark toggle

- Dark default (`index.html` sets `data-theme="dark"` before React; `applyTheme("system")` follows OS). Full light token set (designed, not inverted). Sun/moon toggle in the StatusBar cycling dark ↔ light and saving via `SaveSettings` (theme field); Settings keeps system/light/dark.
- [ ] Verified in Task 5 screenshots (both themes, WCAG AA text contrast spot-checked with computed colours).

### Task 4: Restyle remaining views

**Files:** Modify `views/ReceiveView.tsx`, `views/HistoryView.tsx`, `views/BenchmarkView.tsx`, `components/SpeedupChart.tsx`, `views/LogsView.tsx`, `views/RelayView.tsx`, `views/SettingsView.tsx`, `components/Modals.tsx`, `components/DropZone.tsx`, `components/FileRow.tsx`, `components/CameraScan.tsx` (class names only where needed), `styles/views.css`.

- Benchmark full-width: run card with the two variant bars styled as a "race", result KPI tiles, recorded chart with glow bars and 1.0× line, literature charts side by side.
- History as a timeline list with direction icon, savings chip and compact codec bar; Logs as a monospace console; Settings in grouped panels; Relay with a status beacon.
- [ ] Step 1: `npx vitest run && npx tsc --noEmit && npx eslint src --max-warnings=0 && npx prettier --check <touched files>` → PASS.

### Task 5: Verify, rebuild, review

- [ ] Step 1: Vite preview (`?preview=1` + synthetic `transfer:*` / `bench:*` events) screenshots: Dashboard, Send live, Send done, Receive, Benchmark, History — dark at 1280 px, light at 1280 px, dark at 360 px; save the dark 1280 set to `docs/images/mc-*.png`.
- [ ] Step 2: `npm run build`; `go clean -cache`; `go build -o croc-desktop.exe .` in `croc-desktop`.
- [ ] Step 3: fresh-context review of the whole UI change (and the unreviewed GUI-proof backend change), fix Critical/Important with RED→GREEN tests.
- [ ] Step 4: `graphify update .`; final message lists rulings and deferred minors.
