# Changelog

## [Unreleased]

## [v0.39.0] - 2026-12-31

### Changed

- **Bump go-gui v0.102.0 to v0.103.0 and go-glyph v1.31.0 to v1.33.0 (#129).**
  go-gui v0.103.0 has breaking changes, so read its changelog before you
  upgrade. For example, `Theme.WithBorders` is removed. The examples no longer
  call it. CI workflows pin the new versions.

## [v0.38.0] - 2026-12-22

### Changed

- **BREAKING: `OnHover` and `OnMouseLeave` coordinates are chart-local (#127).**
  go-gui v0.102.0 gives these two callbacks shape-local pointer coordinates. In
  a chart's `OnHover` and `OnMouseLeave`, `ctx.Event.MouseX` and `MouseY` are
  now relative to the chart, as in `OnClick`. Delete any `- ctx.Layout.Shape.X`
  and `- ctx.Layout.Shape.Y` in these handlers. The built-in tooltips and hover
  highlights are adjusted to match.
- **Bump go-gui v0.101.0 to v0.102.0 (#127).** CI workflows pin the new version.

### Fixed

- **Wheel zoom stays centred on the pointer.** A chart that was not at the
  top-left corner of its window zoomed around the wrong point, because the
  chart's position was subtracted from coordinates that were already relative to
  the chart.

## [v0.37.0] - 2026-12-01

### Changed

- **Bump go-glyph v1.30.0 to v1.31.0 and go-gui v0.100.1 to v0.101.0 (#124).**
  Dependency update. CI workflows pin the new versions.

## [v0.36.0] - 2026-11-27

### Changed

- **Bump go-gui v0.100.0 to v0.100.1 and go-glyph v1.29.3 to v1.30.0 (#122).**
  Dependency update. CI workflows pin the new versions.

## [v0.35.0] - 2026-11-24

### Changed

- **Bump go-gui v0.99.1 to v0.100.0 and go-glyph v1.29.2 to v1.29.3.**
  Dependency update. CI workflows pin the new versions.

## [v0.34.0] - 2026-11-22

### Changed

- **go-gui v0.98.0 to v0.99.1 and go-glyph v1.29.0 to v1.29.2.** Picks up the
  go-gui v0.99.x line; no API change on the chart surface. CI workflows pin the
  new versions.

### Changed

- **go-glyph v1.28.0 to v1.29.0 (go-gui-org/go-gui#1334).** Text in PNG exports
  is no longer stem-hinted. PNG export draws text through go-glyph directly, so
  it takes go-glyph's default, which is now off. The snap made straight and
  curved letters in one word look out of step. PNG exports now match the screen,
  where go-gui also turns hinting off. SVG export does not change: it writes
  text elements, and the viewer draws them. CI workflows pin the new version.

## [v0.33.0] - 2026-11-19

### Changed

- **go-gui v0.97.0 to v0.98.0 and go-glyph v1.26.5 to v1.28.0.** Picks up
  soft-keyboard avoidance (BREAKING: the layout sits above the soft keyboard, so
  drop any `SoftKeyboardInset` padding), markdown spacing fixes, and glyph
  hinting plus gamma-corrected coverage. CI workflows pin the new versions.

## [v0.32.0] - 2026-11-17

### Changed

- **go-gui v0.96.0 to v0.97.0 (#112).** Picks up `DrawCanvasCfg.OnAnyClick`,
  `ButtonCfg.Loading`, `Window.KeepAwake` and the Linux software renderer. CI
  workflows pin the new version.

## [v0.31.0] - 2026-11-13

### Changed

- **go-gui v0.95.0 to v0.96.0 and go-glyph v1.26.5 (#109, #110).** Picks up
  CR/CRLF hard line breaks and the paragraph-scan fix, with transitive `x/`
  bumps. CI workflows pin the new versions.

## [v0.30.0] - 2026-10-31

### Changed

- **go-gui v0.94.0 (#107).** Picks up `TitlebarDark` on GNOME under Wayland,
  `PixelSurface` and shader textures, layout-correct Linux keys and shortcuts,
  and upstream `Input` and `Select` fixes. CI workflows pin the new version.

## [v0.29.0] - 2026-10-25

### Changed

- **go-gui v0.93.0 (#105).** Picks up `Window.HTML`, table row headers, the
  input context menu and upstream touch and Android fixes. CI workflows pin the
  new version.

## [v0.28.0] - 2026-10-21

### Changed

- **go-gui v0.92.0 (#103).** Picks up content transitions on `Text`,
  single-instance mode with open events, and upstream touch, Wayland and web
  fixes. CI workflows pin the new version.

## [v0.27.0] - 2026-10-19

### Changed

- **go-gui v0.91.0 (#100, #101).** Picks up go-gui v0.90.0 and v0.91.0: native
  Wayland on a Linux Wayland desktop, touch fling scrolling and Markdown images
  off unless the app allows them. CI workflows pin the new version.

## [v0.26.0] - 2026-10-15

### Changed

- **go-gui v0.89.0 (#98).** Picks up view transforms, `gui.FlipPanel`,
  `gui.HoverLift` and display-rate animation ticks. CI workflows pin the new
  version.

## [v0.25.0] - 2026-10-12

### Changed

- **go-gui v0.88.3 and go-glyph v1.26.4 (#96).** Picks up the upstream
  color-emoji width, size and baseline fix. CI workflows pin the new versions.

## [v0.24.0] - 2026-10-11

### Changed

- **go-gui v0.87.0 and go-glyph v1.26.3 (#94).** Picks up ContainerCfg.Hover,
  Windows screen-reader support and allocation cuts upstream. CI workflows pin
  the new versions.

## [v0.23.0] - 2026-10-06

### Changed

- **go-gui v0.86.0 and go-glyph v1.26.2 (#92).** Picks up lower draw and layout
  allocations upstream. CI workflows pin the new versions.
- **golangci-lint is pinned in a `tools/lint` module (#91).**

## [v0.22.0] - 2026-10-01

- Bump go-gui v0.83.0 → v0.84.0. Workflow `ref:` pins move to v0.84.0 so CI
  exercises the new version.

## [v0.21.0] - 2026-09-30

- Bump go-gui v0.82.0 → v0.83.0 and go-glyph v1.26.0 → v1.26.1. Workflow `ref:`
  pins move to v0.83.0 / v1.26.1 so CI exercises the new versions.

## [v0.20.0] - 2026-09-29

- Bump go-gui v0.81.0 → v0.82.0. Workflow `ref:` pins move to v0.82.0 so CI
  exercises the new version. Spacing and radius values move from `gui.SomeF(n)`
  to theme roles, which follow the theme. Values off the step ladder snap to the
  nearest step: the 8 px gap between the data-table sections is now
  `gui.SpacingSmall` (6 px). The examples snap the same way.

## [v0.19.0] - 2026-09-28

- Bump go-gui v0.80.0 → v0.81.0. Workflow `ref:` pins move to v0.81.0 so CI
  exercises the new version.

## [v0.18.0] - 2026-09-25

- Bump go-gui v0.79.0 → v0.80.0. Workflow `ref:` pins move to v0.80.0 so CI
  exercises the new version.

## [v0.17.0] - 2026-09-23

- Bump go-gui v0.78.0 → v0.79.0 and go-glyph v1.25.2 → v1.26.0. Workflow `ref:`
  pins move to v0.79.0 / v1.26.0 so CI exercises the new versions.

## [v0.16.0] - 2026-09-21

- Migrate to go-gui semantic text roles (numbered rungs removed) and bump go-gui
  v0.77.0 → v0.78.0. Workflow `ref:` pins move to v0.78.0 so CI exercises the
  new version.

## [v0.15.0] - 2026-09-16

- Bump go-gui v0.76.0 → v0.77.0 and go-glyph v1.25.1 → v1.25.2. Workflow `ref:`
  pins move to v0.77.0 / v1.25.2 so CI exercises the new versions.

## v0.14.0 - 2026-09-13

- Bump go-gui v0.75.0 → v0.76.0. Workflow `ref:` pins move to v0.76.0 so CI
  exercises the new version.

## v0.13.0 - 2026-09-12

- Bump go-gui v0.74.0 → v0.75.0. Workflow `ref:` pins move to v0.75.0 so CI
  exercises the new version.

## v0.12.0 - 2026-09-11

- Bump go-gui v0.73.0 → v0.74.0 and migrate off the deprecated forwarders
  (`UpdateWindow` → `InvalidateLayout`, `UpdateView` → `SetView`). Workflow
  `ref:` pins move to v0.74.0 so CI exercises the new version.

## v0.11.0 - 2026-09-10

- Bump go-gui v0.72.0 → v0.73.0. Workflow `ref:` pins move to v0.73.0 so CI
  exercises the new version.

## v0.10.0 - 2026-09-09

- Bump go-gui v0.69.0 → v0.72.0 and go-glyph v1.25.0 → v1.25.1. Workflow `ref:`
  pins move to v0.72.0 / v1.25.1 so CI exercises the new versions. CI drops the
  cgo toolchain and native deps (`CGO_ENABLED=0`).

## v0.9.0 - 2026-09-05

- Bump go-gui v0.68.0 → v0.69.0 (go-glyph stays v1.25.0). Follows the
  `TableCfg.Scrollable` removal: tables always scroll now, so the data-table
  helper drops the flag. Workflow `ref:` pins move to v0.69.0 so CI exercises
  the new version.

## v0.8.0 - 2026-09-05

- Bump go-gui v0.66.1 → v0.68.0 and go-glyph v1.24.0 → v1.25.0. Fixes showcase
  `ScrollbarCfg.GapEdge` for `Opt[float32]` breaking change.

## v0.7.0 - 2026-09-03

- Hover tooltips are readable. Values round to one decimal, whole numbers to
  none, and `%g` is kept for magnitudes a fixed-point form would ruin, so a
  hovered point reads `24.5` rather than `24.533333333333335`.
  `BaseCfg.TooltipXLabel` and `TooltipYLabel` name the two coordinates, so a
  chart can say "sec" and "Mbps" instead of "X" and "Y". Tooltip text draws a
  step below the tick size, overridable with `Theme.TooltipStyle`, and a tooltip
  taller than the plot area reflows into columns instead of running off the
  panel.
- `GaugeCfg.PointerColor` sets the needle color, so the needle can carry a
  meaning the zone colors do not.
- **Auto-scroll follows a cleared series back to the start.** Scroll state is
  keyed by chart ID in the window state map, so it outlives the data it tracked.
  After a run reaching eighteen seconds, clearing the series and refilling it
  from zero left the window parked on the old right edge and the new curve drew
  off the left of the plot. A decreasing data max cannot come from scrolling, so
  it is now read as a reset: the window snaps to the new max rather than
  tweening a rewind across the whole previous run, and a scroll animation still
  in flight towards the old edge is dropped. This is the fix for a live
  dashboard whose chart did not reset when a second run started.
- The auto-scroll left edge is clamped to the first data point. It was derived
  from the right edge, which lags the data while the tween runs, so whenever the
  window was as wide as the data the whole plot slid sideways on every update.
  The clamp is inert once the data is wider than the window, which is the case
  the scroll is for.

- The gauge arc can sweep its color instead of stepping at each zone edge.
  `GaugeCfg.GradientZones` blends the existing `Zones` colors into one
  continuous ramp, anchoring each zone color at the middle of its own span.
  `GaugeCfg.ArcGradient` takes an explicit `[]gui.GradientStop` ramp for a dial
  with no zones, positioned over `Min..Max`. Both default off, so no existing
  dial changes. The thresholds still drive hit-testing, the tooltip, and the
  legend; only the fill changes.
- `theme.LerpOklab` interpolates two colors in the Oklab perceptual space. Use
  it instead of `theme.Lerp` for a ramp between two hues: sRGB channel averaging
  drops a red-to-green midpoint towards grey, and Oklab does not.
- The gauge value text is placeable. `GaugeCfg.ValueAnchor` selects the base
  point (`GaugeValueDefault`, `GaugeValueCentre`, `GaugeValueAboveCentre`,
  `GaugeValueBelowArc`), `ValueOffsetRatio` shifts it by a signed fraction of
  the hole radius, and `ValueLabel` draws a unit line under the value in
  `TickStyle`. The zero value of each field keeps the previous output, so no
  existing dial moves.

## v0.6.0 - 2026-09-02

- **The module path is now `github.com/go-gui-org/go-charts`.** This is the
  first tag under the new path. Tag v0.5.8 and earlier declare
  `github.com/mike-ward/go-charts`, so a consumer that wants a tagged build must
  move to v0.6.0. Change the import paths, then run `go mod tidy`.
- **Bump go-gui v0.53.0 -> v0.66.1 and go-glyph -> v1.24.0.** This covers the
  per-scope effective IDs, the `ColorSet` per-state colors, the `Padding` and
  `Sizing` self-flag change, the single-method `View` interface, and the
  window-owned theme. The notes below describe the earlier steps of the same
  migration.
- `make prepush` runs the full local gate: race tests, lint, cross-compile, and
  the export audit.
- The showcase example records its charts at build time. It no longer walks
  `View` trees at render time.
- Structural lines use `DrawContext.Scale`, so a hairline is one physical pixel
  on a HiDPI display.
- **Bump go-gui v0.52.0 → v0.53.0.** go-gui's nine input factories now panic on
  an empty `Cfg.ID`: focus traversal and per-widget state are keyed by it, so a
  control without one renders and clicks but is unreachable by keyboard. No
  library code is affected — the one forced edit is the Export PNG button in
  `examples/basic_line`, which now carries `ID: "export_png"`.
- **BREAKING: event callbacks take a single `gui.EventCtx`.** Bump go-gui
  v0.51.1 → v0.52.0. Every callback that took
  `(*gui.Layout, *gui.Event, *gui.Window)` now takes `func(gui.EventCtx)`, which
  bundles the three as `ctx.Layout`, `ctx.Event` and `ctx.Window`. This reaches
  the public chart config surface: `OnClick`, `OnHover`, `OnMouseLeave` and
  friends on every `*Cfg`.
- **Consume-class callbacks are handled by default.** `OnClick`, `OnMouseUp` and
  `OnGesture` are marked handled by dispatch before the callback runs, so the
  trailing `e.IsHandled = true` is gone. Call `ctx.Bubble()` on a path that
  means "not mine". Hover, move, leave and scroll are unchanged and still call
  `ctx.Consume()`.
- Migration guide upstream: `docs/migration-eventctx.md` in go-gui.

## v0.5.8 - 2026-05-17

- Bump go-gui v0.17.0 → v0.19.1 (scroll phase bridge, context menu focus fix,
  animation heartbeat, Metal autorelease fix)
- Bump go-glyph v1.7.0 → v1.7.1

## v0.5.7 - 2026-04-30

- Bump go-gui v0.12.7 → v0.17.0

## v0.5.6 - 2026-04-26

- Bump go-gui v0.12.0 → v0.12.7

## v0.5.5 - 2026-04-15

- Bump go-gui v0.9.7 → v0.12.0

## v0.5.4 - 2026-04-13

- Bump go-glyph v1.6.4 → v1.6.5
- Bump go-gui v0.9.1 → v0.9.7

## v0.5.3 - 2026-04-12

- Simplify codebase with modern Go 1.26 idioms: `cmp.Or` for defaults,
  `slices.SortFunc`/`cmp.Compare`, builtin `min`/`max`, `slices.Clone`, `wg.Go`;
  extract helpers to deduplicate legend, validation, and ring-buffer logic;
  flatten guards and remove dead code (-285 net lines)

## v0.5.2 - 2026-04-10

- Extract `InteractionCfg` from `BaseCfg`;
  zoom/pan/range-select/animate-transitions fields now live only on XY chart
  configs
- Expand axis/scale test coverage: table-driven tests for `axis.Linear`,
  `axis.Category`, `scale.Linear`, `scale.Log`

## v0.5.1 - 2026-04-08

- Bump go-gui v0.9.0 → v0.9.1
- Bump go-glyph v1.6.3 → v1.6.4
- Bump golang.org/x/sys v0.42.0 → v0.43.0
