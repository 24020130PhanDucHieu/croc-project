# Design — croc GUI

A locked design system for the croc desktop app. Every view (Send / Receive /
Relay / Settings) reads this file before emitting code. Do not regenerate per
view — extend or amend this file when the system needs to grow.

Inferences (auto-approved brief): audience = developers moving files between
machines · use case = complete a transfer, fast · tone = technical, calm
instrument panel.

## Genre

modern-minimal

## Macrostructure family

- App pages: **Workbench** — small functional headings, the UI itself is the
  content. No marketing sections, no hero copy, no eyebrow tags.
- All four views share one shape: left side-rail (N3) + single-column content,
  forms and status surfaces composed with hairlines.
- **Responsive (Wails desktop + mobile webviews):** at widths ≤720px the N3
  rail collapses to a fixed bottom tab bar (icons + uppercase mono labels)
  with `env(safe-area-inset-*)` padding for notched phones. Desktop min
  window size is 360×480 so the mobile chrome can be previewed by resizing.

## Theme — Cobalt (catalog)

Cool engineered paper, one electric cobalt signal, hairline structure, tight
6 px radii. Cobalt is a light theme; its one dark beat is the graphite
code-hero card (the transfer code display).

Cobalt also ships a **dark variant** (Settings → Theme, or the OS preference
when set to System). It inverts the surface order, keeps the same hues, and
brightens the accent for contrast. Values live in `tokens.css` under
`[data-theme="dark"]`; components must reference tokens, never raw colors, so
both themes stay in sync.

- `--color-paper`      oklch(98.5% 0.004 250)  · dark: oklch(19% 0.012 258)
- `--color-paper-2`    oklch(96.5% 0.005 250)  · dark: oklch(23% 0.014 258)
- `--color-ink`        oklch(24% 0.02 258)     · dark: oklch(93% 0.005 250)
- `--color-ink-2`      oklch(34% 0.018 257)    · dark: oklch(80% 0.008 252)
- `--color-muted`      oklch(52% 0.012 257)    · dark: oklch(62% 0.012 257)
- `--color-rule`       oklch(90% 0.006 250)    · dark: oklch(30% 0.01 255)
- `--color-rule-2`     oklch(84% 0.008 252)    · dark: oklch(38% 0.012 256)
- `--color-accent`     oklch(54% 0.20 256)     · dark: oklch(65% 0.19 256)
- `--color-accent-ink` oklch(99% 0.003 256)
- `--color-focus`      oklch(54% 0.20 256)     · dark: oklch(65% 0.19 256)
- `--color-graphite`   oklch(22% 0.016 260)    · dark: oklch(15% 0.012 260)
- `--color-graphite-2` oklch(30% 0.014 260)    · dark: oklch(24% 0.014 260)
- `--color-ok`         oklch(50% 0.17 155)     · dark: oklch(65% 0.17 155)
- `--color-error`      oklch(55% 0.20 25)      · dark: oklch(68% 0.19 25)

## Typography

- Display: Space Grotesk, weight 600, style normal, tracking -0.02em
- Body:    Inter, weight 400/500
- Mono:    JetBrains Mono, weight 400/500/600 — code phrases, field labels
  (UPPERCASE, 0.06em), status readouts, file sizes
- Fonts are self-hosted in `src/assets/fonts/` (desktop app — must work
  offline). Scale anchor: 1.25 major third on a 15px UI body.

## Spacing

4-point named scale (`--space-3xs` … `--space-4xl`). Values live in
`tokens.css`. Views reference named tokens, never raw values.

## Motion

- Easings: `--ease-out` cubic-bezier(0.16, 1, 0.3, 1) · `--ease-in`
  cubic-bezier(0.7, 0, 0.84, 0) · `--ease-in-out` cubic-bezier(0.65, 0, 0.35, 1)
- Durations: `--dur-micro` 120ms · `--dur-short` 220ms · `--dur-long` 420ms
- Three primitives only: CTA hover lift · one orchestrated view-load reveal ·
  functional progress transition
- Reduced-motion: spatial motion collapses to ≤150ms opacity crossfade

## Microinteractions stance

- Silent success — no "Saved!" toasts; the control itself confirms
- Focus rings instant, 2px cobalt, 2px offset, `:focus-visible` only
- Border thickness constant across all input states (no layout shift)
- Copy-to-clipboard feedback = button label swap, no toast

## CTA voice

- Primary: solid cobalt fill, `--color-accent-ink` text, 6px radius, verb
  labels ("Send files", "Receive", "Save settings")
- Secondary: hairline-bordered ghost, 6px radius, ink text
- Danger: solid error-red fill, 6px radius ("Stop relay")

## Logo

Hand-built Tier-B SVG mark: geometric crocodile head (snout slope, knockout
eye, three knockout teeth), drawn on a 64-grid. Solid ink on paper in the
rail; paper on cobalt for the app icon. Source: `src/assets/logo.svg`.

## Per-page allowances

- App pages MUST NOT use marketing enrichment — function carries the view.
- The one dark beat: the graphite code-display card on the Send view.

## What views MUST share

- The logo mark + wordmark in the rail
- Cobalt accent placement: primary CTA, focus rings, active nav indicator,
  progress fill, graphite-card accents (≤ 5% of any view)
- Space Grotesk / Inter / JetBrains Mono trio
- CTA voice (6px radius, solid fills, verb labels)
- Field-label rhythm: mono uppercase label above input

## What views MAY differ on

- Content composition (form vs. status vs. list)
- The Send view's graphite code card (its own dark moment)

## Exports

### tokens.css

Canonical token block — see `frontend/src/tokens.css` (imported by
`styles.css`; every color/font/space/ease references a named token). Beyond
the palette, type scale, spacing scale, and motion tokens, it owns:

- shape: `--radius-control`, `--radius-card`, `--radius-pill`
- lines & focus: `--border-hairline` (1px), `--focus-ring-width` /
  `--focus-ring-offset` (2px per Microinteractions)
- control heights: `--control-height` (inputs, primary buttons),
  `--control-height-md` (default buttons), `--control-height-sm`
  (segments), `--control-height-xs` (small buttons)
- themed assets: `--select-chevron` (per-theme variant; data-URIs can't read
  tokens, so the variants live in the theme blocks)

Rules of the system: component CSS references tokens for anything
cross-cutting (color, type, space, shape, lines, motion, control heights).
One-off component metrics (QR size, progress track height, text preview
clamps) stay local. Themed data-URI assets are declared per theme in
`tokens.css`, never inline in component rules.

## Compression evidence components (2026-12-03)

- **Codec tokens** — `--color-codec-{stored,s2,huffman,zstd,zstd-best,other}` and
  `--color-chart-{legacy,adaptive,grid}`, defined for light and dark in
  `tokens.css`. Codec order everywhere: stored, S2, Huffman, zstd, zstd-best.
- **CompressionPanel** (`components/CompressionPanel.tsx`) — inside the shared
  StatusCard, so Send and Receive both get it: 4 stat tiles (effective speed,
  on the wire, bandwidth gain ×, saved %), codec mix bar, a 60-column codec
  timeline, and controller facts (link estimate, entropy skips, probes). Badge
  `live` while transferring, `final` after. A muted variant explains when
  adaptive compression was not in use — never shows 0× or NaN.
- **CodecBar** — stacked bar + legend; `compact` (6 px, no legend) in History.
- **SpeedupChart** — HTML bars (not SVG) so labels stay legible at 360 px;
  dashed 1.0× line, blue ≥1.05×, grey within ±5 %, red ≤0.95×; groups widen
  and the plot scrolls horizontally under 480 px.
- **Benchmark tab** (bottom-bar icon: three ascending bars) — "Run a test now"
  A/B (stock croc vs adaptive, SHA-256 checked) first, then recorded results
  generated from `bench/results` by `bench/summarize` (never typed by hand).
- `?preview=1` in a plain browser stubs transfer start and History so the
  in-transfer UI can be reviewed with synthetic `transfer:*` events.

## Mission Control redesign (2026-12-03)

Supersedes the Cobalt look above for colour and chrome; component rules stay.

- **Theme:** dark is the default (unset setting → dark; "system" follows the OS).
  Night surfaces (`--color-bg` < `--color-paper` < `--color-paper-2`), one cyan
  signal (`--color-accent`) with `--color-glow` / `--color-glow-soft` for halos,
  a faint 32 px grid on the canvas (`--grid-line`). `[data-theme="light"]` is a
  designed daylight variant with the same token names (teal signal, crisp paper).
  The code-phrase hero stays dark in both themes.
- **Shell:** glass sidebar (icons + mono labels, glowing active indicator, status
  beacon + croc version in the footer); sticky status bar with breadcrumb, live
  transfer / benchmark pills (click to jump) and a sun/moon theme switch that
  saves to Settings. ≤ 720 px: bottom bar; ≤ 460 px icons only (labels kept for
  screen readers).
- **Dashboard** (default tab): Send/Receive action tiles, the transfer link card
  (TransferTopology + LiveSpeedChart), totals from History, top-3 measured
  speedups ("Proof") linking to Benchmark.
- **TransferTopology:** sender → relay → receiver, 1 dashed control lane + 4 data
  lanes; packets move at a rate derived from the real delivered throughput and
  take codec colours from the last interval; data lanes thin by wire ÷ raw over a
  ghost full-width lane. Vertical under 520 px container width. Animation pauses
  when hidden, idle or under reduced motion. The caption always states that the
  lane split is drawn from totals (croc has no per-connection counters).
- **LiveSpeedChart:** delivered bytes/s as a glowing area, bytes/s on the wire as
  a dashed line; the gap is what compression buys.
- **RingProgress:** circular percent in the transfer hero.
