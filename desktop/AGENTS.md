# AGENTS.md

Guidance for coding agents working in this repository.

## Project

YumeBox Desktop — a Go desktop client for managing Mihomo proxies, built on the
[mygo](https://github.com/egoist/mygo) UI toolkit (module `github.com/YumeYucca/YumeBox`).
License: AGPL-3.0-only. Every Go file starts with the YumeBox copyright notice
from `scripts/license-header.tmpl`. Run `go generate .` to add missing headers
with `addlicense`. Keep build constraints below the notice, separated by a blank line.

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

## UI surface rules

See [the desktop layout notes](internal/ui/DESIGN.md) for page-specific decisions and the visual regression checklist.

- Never disable or dim unrelated controls while a task runs. Use the same
  resource scopes in the UI and task handler. Keep cancellation tied to the
  displayed job and route profile selections through `selectProfile`.
- Main and settings windows share a flat, opaque `windowPane` in the current theme's `pal.card`.
  Always preserve its continuous four-sided 1 DIP `pal.cardBorder` outline and 24 DIP
  corners around the title bar and body, including when the sidebar is hidden. Keep
  8 DIP between the pane and exposed native window edges. Never replace this frame
  with a sidebar divider. Keep the title bar fixed and content padding inside the
  scroll view or list rows. Keep the scrollbar inside the right border and let the
  last row scroll into full view.
- Both sidebars use the same layout background or native sidebar material. Keep
  the settings icon and label at the bottom of the main sidebar.
- Keep page backgrounds plain. Reserve shadows for floating controls, popups and dialogs.
  Use `emptyStateFill` for page-level empty states.
- Themes live in `internal/ui/winc_themes.go`. The palette follows the current appearance.
  Use neutral selection fills and keep selected text legible in both themes.
- Text sizes in `internal/ui` are written as `FontSize(fontPx(n))` so the
  interface font size setting (`Settings.FontSize`, default 14) scales them;
  `model.DefaultFontSize` is the design base. Never add a raw `FontSize(n)`.
- Input fields use `field(...)` in Lobe's outlined look: one hairline `pal.cardBorder`
  border, `pal.control` (BgContainer) fill, radius 8, 32px middle height; focus turns
  the border primary with a 2px primary-tinted ring. Buttons are Lobe outlined
  (`pal.control` + border) or primary fill (`pal.accentFill`) with `pal.onAccent`
  text — never white text on the primary fill, which is light in Lobe Dark.
