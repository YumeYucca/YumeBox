# What's Changed

- **Breaking changes: the custom accent color is removed and the theme follows the Miuix default palette; the separate background blur switch is gone, with liquid glass controlled by one switch**
- Rebuilt the app chrome on Glasmio: top bars, sheets, dialogs, lists, menus, and search now share one glass component set with progressive blur
- Added glass search with a top-bar entry, docked to the page it filters, on connections, logs, access control, and proxy nodes
- Added an empty state to proxy search
- Added a new config page: subscriptions and overrides are paged in one list, a profile opens for editing in a sheet, and its action menu applies overrides
- Moved rules refresh and bulk update into the top bar
- Moved proxy sorting to the toolbar and access-control sorting into the filter sheet
- Added multi-user support to access control, showing `pkg#uid` entries with an icon badge, and fixed the UID fallback and app-list refresh
- Added a Liquid Glass switch; top-bar action slots animate on the toolbar spring
- Rebuilt settings rows on the M3 ListItem and the code editor on the Glasmio text stack
- Kernel selection now happens in sheets, with fetching and download progress for remote kernels
- Validated the AGE secret key before generating it
- Let the bottom bar compact itself and kept the About hero pinned inside its list
- Multiplexed launcher IPC with a binary protocol and hardened the channel lifecycle
- Created the kernel library directory before downloading a kernel
- Fixed proxy tabs shifting between pages, scroll chrome not restoring, busy dialogs dropping under their progress, and subscription card taps opening several action menus
- Fixed app-bar actions sizing themselves, mirrored chevrons on grouped rows, and overrides opening on the wrong page
- Fixed config changes made during a reload being dropped instead of applied to the running core
- Fixed the all-files access prompt reopening on every launch while the system wallpaper is selected
- Moved crash-report publication and override metadata reads off the startup main thread, and stopped first-open assets from waiting on the proxy preview
- Fixed duplicate Sub-Store payload downloads when installation is triggered twice

**Full Changelog**: [https://github.com/YumeYucca/YumeBox/compare/v0.7.1...v0.8.0](https://github.com/YumeYucca/YumeBox/compare/v0.7.1...v0.8.0)

## Choosing an APK variant

- `builtin`: Includes Geo data; recommended for first-time installation
- `external`: Smaller APK; recommended for updates
- Both variants have the same features
