# AGENTS.md

Guidance for coding agents working in this repository.

## Project

YumeBox Desktop — a Go desktop client for managing Mihomo proxies, built on the
[mygo](https://github.com/egoist/mygo) UI toolkit (module `github.com/YumeYucca/YumeBox`).
License: AGPL-3.0-only. Every Go file starts with:

```go
// SPDX-License-Identifier: AGPL-3.0-only
```

Entry point: `main.go` → `internal/ui.Launch()`.

## Layout

- `internal/ui/` — all UI: pages, controls, theme, settings window, workspace state (`workspace.go`).
- `internal/features/<name>/` — application services (core coordinator, kernels, providers, secrets, settings).
- `internal/infra/<name>/` — adapters (config, controller, geo, kernel, mygo, platform, process, store).
- `internal/ports/` — interfaces between features/infra and UI.
- `internal/model/` — persistent models (`Settings`, defaults, `Normalize` migrations).
- `internal/profile`, `internal/proxy`, `internal/backup`, `internal/traffic`, `internal/locale`.
- `resources/` — embedded icons, artwork and navigation assets (`resources/assets.go`).
- `scripts/` — Python tooling: `alpha.py` (pinned Mihomo builds), `geo.py`, `native.py`, `check.py` (packaged Linux smoke test).
- `packaging/` — platform installers.

## Commands

- Format check: `gofmt -l internal` (must be empty).
- Build/vet/test when asked: `go build ./...`, `go vet ./...`, `go test ./...`.
  There are currently no `*_test.go` files; don't invent test suites unless asked.
- Packaged Linux smoke test: `python3 scripts/check.py package` / `wayland`.
- Never start a build, or launch the GUI, unless the user asks in that turn.

## Conventions

- Match the existing style: small helpers, comments explain *why*, no defensive dead code.
- Persistent settings: add field to `model.Settings` and `Defaults()`, migrate older
  values in `Normalize()`, then thread through `workspace` signals and `preferences()`.
- Localization: UI uses `a.tr(...)`; catalogs live in `internal/locale/catalogs/<lang>/*.json`.
- Subprocesses in `internal/infra/kernel` must be created via `newCommand`/`hideConsole`
  so Windows never flashes a console window.
- Anything called while building a frame (e.g. `Manager.Label`) must never block on I/O
  or subprocesses; probe in the background and cache.
- Keep `internal/ui/theme.go` palette fields in sync: `accent` is for text/icons,
  `accentFill` for solid fills and primary buttons.

## UI surface rules (learned the hard way)

The app look follows the Lobe MyGo design language (Lobe UI tokens): layout
(`pal.base`, `#f8f8f8` light / `#000` dark) → sidebar → content pane as one
12px card (`pal.card`, the container color) with a 1px `pal.cardBorder` hairline
(`paned()`). No shadows on cards; elevation is reserved for popups and dialogs.

- Both the main window sidebar and the settings window's nav column sit directly on
  the layout background (no background of their own, so both are `pal.base`). Do
  **not** give either sidebar `pal.card`: the two sidebars must read as the same
  surface.
- Keep the card structure consistent between the main shell (`internal/ui/shell.go`,
  `mountDashboard`) and settings window (`internal/ui/settings_window.go`, `settingsView`):
  same radius, border and padding.
- Themes live in `internal/ui/lobe_themes.go` (Lobe Light / Lobe Dark tokens);
  `paletteFor` picks by appearance. UI font/weight are stored in `Settings` and
  published via `rememberTheme` for `borderless`.
- Round all four corners of the content card; the sidebar stays flush with the window edge.
- Selected navigation items, in settings nav (`settingsNav`) and header tabs (`topTab`),
  use the Lobe selected fill (`pal.rowSelectedInactive`) and primary text; hover uses
  `pal.rowHover` (FillTertiary) and secondary text. Data selections such as draft tabs
  and proxy tiles use `pal.rowSelected` (FillSecondary).
- Text sizes in `internal/ui` are written as `FontSize(fontPx(n))` so the
  interface font size setting (`Settings.FontSize`, default 14) scales them;
  `model.DefaultFontSize` is the design base. Never add a raw `FontSize(n)`.
- Input fields use `field(...)` in Lobe's outlined look: one hairline `pal.cardBorder`
  border, `pal.control` (BgContainer) fill, radius 8, 32px middle height; focus turns
  the border primary with a 2px primary-tinted ring. Buttons are Lobe outlined
  (`pal.control` + border) or primary fill (`pal.accentFill`) with `pal.onAccent`
  text — never white text on the primary fill, which is light in Lobe Dark.
