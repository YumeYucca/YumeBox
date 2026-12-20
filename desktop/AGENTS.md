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
- `internal/profile`, `internal/proxy`, `internal/backup`, `internal/traffic`, `internal/locale`, `internal/override`.
- `resources/` — embedded icons, fonts, builtin templates (`resources/assets.go`).
- `scripts/` — Python tooling: `alpha.py` (pinned Mihomo builds), `geo.py`, `native.py`, `check.py` (packaged Linux smoke test).
- `native/`, `packaging/` — native override helper and installers.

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

The app look is: backdrop (`pal.base`, the theme's frame color) → sidebar →
content pane as one rounded 14px card (`pal.card`) edged with `paned()`.

- Both the main window sidebar and the settings window's nav column sit directly on
  the backdrop (no background of their own, so both are `pal.base`, the theme's frame
  color). Do **not** give either sidebar `pal.card` (white) or `pal.chip` (`#f7f7f7`
  in Cursor Light): the two sidebars must read as the same surface.
- Do **not** flatten sidebar + card into one surface or remove the card's left
  border/radius (`panedNoLeft`): it leaves the pane with a gray gutter and rounding
  only on the right, which reads as a broken window.
- Keep the card structure consistent between the main shell (`internal/ui/shell.go`,
  `mountDashboard`) and settings window (`internal/ui/settings_window.go`, `settingsView`):
  same radius, border and padding; only the sidebar token differs as above.
- Themes live in `internal/ui/winc_themes.go` (Cursor Light for light, Cursor Night for
  dark); `paletteFor` picks by appearance. UI font/weight are stored in `Settings` and
  published via `rememberTheme` for `borderless`.
- Round all four corners of the content card; the sidebar stays flush with the window edge.
- Selected navigation items, in both the main sidebar (`sidebarItem`) and settings nav
  (`settingsNav`), use `pal.rowSelectedInactive` — Winc's `selected_inactive` (neutral
  `ink` mix over `card`: `#ededed` light / 12% white over card dark), not the
  accent-tinted `pal.rowSelected`; their icon and text use `pal.text`. Reserve
  `rowSelected` for data selections such as draft tabs and proxy groups.
- Text sizes in `internal/ui` are written as `FontSize(fontPx(n))` so the
  interface font size setting (`Settings.FontSize`, default 14) scales them;
  `model.DefaultFontSize` is the design base. Never add a raw `FontSize(n)`.
- Input fields use `field(...)` which mirrors MyGo's own `TextInput`/`SearchField`:
  one hairline `pal.cardBorder` border (accent while focused, mixed on hover) and
  `pal.control` fill. Do not stack inset strokes or glow shadows around them.
