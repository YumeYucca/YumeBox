# What's Changed

- **Breaking changes: the rules page, log page, and AGE key generator (with their deep links) are removed; the provider list now lives on the proxy page**
- **Breaking changes: appearance settings are reorganized — the invert on-primary colors, bottom bar auto-hide, top bar blur, and page scale switches are removed; theme mode, accent color (default `#007339`), smooth corners, blur, reduce transparency, liquid glass, and predictive back now live on the new theme settings page**
- **The default TUN network stack changes from gVisor to mips (the core default)**
- **Highlight: multi-runtime kernel support — switch kernels in Settings → Network settings → Kernel → Current kernel (Mihomo Alpha / Meta / Smart / eBPF, Concord, clash-rs, meow-rs, with Shell ABI v3); fetch, download, and select remote kernels from "Get latest kernel"**
- Rebuilt the app chrome on Glasmio: top bars, sheets, dialogs, lists, menus, and search share one glass component set with progressive blur
- Added a theme settings page: theme mode, accent color picker (palette and `#RRGGBB` input, default `#007339`), smooth corners, blur, reduce transparency, liquid glass, and predictive back
- Added a Liquid Glass switch; top-bar action slots animate on the toolbar spring
- Added glass search with a top-bar entry, docked to the page it filters, on connections, access control, and proxy nodes; the access-control list keeps its query until the toolbar settles
- Added a new config page: subscriptions and overrides are paged in one list, a profile opens for editing in a sheet, and its action menu applies overrides; the add sheet expands when the secret key is revealed and restores its compact progress bar
- Rebuilt the proxy page: one node list with a group switcher replaces group pages; a group bar docks beside the floating bottom bar to switch groups and locate the selection
- Refreshed node cards and latency chips, animated group switching and the delay indicator, showed batch delay-test progress, and restored single-node delay tests
- Moved the provider list into the proxy page as lazy grouped rows with inline actions, cached with a loading placeholder; moved HTTP update-all to the toolbar; fixed file provider upload paths being lost across profile switches; dropped the duplicate refresh action and bounced the provider list instead of collapsing the sheet at its edges
- Fixed proxy tabs shifting between pages, scroll state not restoring, node cards swallowing page swipes, and the missing empty state for empty proxy search results
- Fixed parsing object-shaped proxy entries in group responses
- Moved proxy sorting to the toolbar; fixed subscription card taps opening several action menus
- Added multi-user support to access control, showing `pkg#uid` entries with an icon badge, fixed the UID fallback and app-list refresh, and moved sorting into the filter sheet
- Rebuilt settings rows on the M3 ListItem and the code editor on the Glasmio text stack; fixed preserving editor state and interactions
- Kept the About hero pinned inside its list and replaced the core source link with documentation
- Moved connection details into a sheet and centered the connection empty state under the tab row; attributed traffic statistics per app, reworked the traffic screens, and restored the bar chart entrance animation
- Kernel selection now happens in sheets with fetch and download progress for remote kernels; fixed preview listener filtering for map-typed configs
- Added a control channel setting: IPC First (falls back to HTTP when unsupported) and HTTP
- Created the kernel library directory before downloading a kernel
- Rebuilt Wi-Fi automation on glass sheets without the in-app permission dialog (the system request is the only prompt), and showed Wi-Fi scan progress in the sheet busy state
- Fixed picking a new wallpaper clearing the current one first; reused wallpaper requests with stable local image cache keys; moved the home settings sheet onto the shared form sheet
- Fixed the update sheet not opening reliably and showed fetch progress while refreshing the manifest; stopped the launch button resizing while an update is pending
- Fixed profile updates and ordering; included newer settings (notifications, Wi-Fi automation, theme, predictive back, update channel, and more) in backup and restore
- Restricted WebView local file access and mixed content: only the bundled frontend directory loads over `file://`
- Hardened Sub-Store archive handling and fixed native library and library directory initialization, the scanner, and the case engine
- Fixed duplicate Sub-Store payload downloads when installation is triggered twice
- Fixed config changes made during a reload being dropped instead of applied to the running core, and the all-files access prompt reopening on every launch while the system wallpaper is selected
- Moved crash-report publication and override metadata reads off the startup main thread, and stopped first-open assets from waiting on the proxy preview
- Multiplexed launcher IPC with a binary protocol and hardened the channel lifecycle
- Fixed app-bar action sizes, mirrored chevrons on grouped rows, and overrides opening on the wrong page; kept busy dialogs mounted under their progress and restored the bottom bar's spring entrance
- Hosted the panel shortcut editor on the shared form sheet, matched the home settings editor's selection handles to the import sheet, and shared the selection bounce feedback between the node selection tag and the profile toggle
- Refactored the architecture: Koin injects app dependencies, the module graph is enforced with pure-JVM seams and a runtime transport layer, and screen state converges on shared presentation contracts
- Refreshed the build and release pipeline: modules migrated to Gradle KTS, the toolchain and ktfmt plugin were pinned and split, Glasmio and lucide-compose use published artifacts, CI targets Java 21, and native builds and packaging gained explicit kernel channel selection (including the Alpha channel) with cumulative kernel download stats
- Fixed Dependabot security alerts for analytics packages and Guava and refreshed dependency versions
- Added home sidebar appearance customization: blend mode, blur radius, noise, brightness, contrast, and saturation, with reset-to-defaults in the edit sheet
- Added a runtime log viewer on the About page
- Kept the home sidebar and About page logo independent of the global blur switch
- Fixed controller startup: honor the configured `external-controller` address and secret, allow the local HTTP controller from HTTPS panels, and avoid failing to parse emoji-bearing profiles
- Animated the profile add sheet height and added an extra action slot to the editor action menu

**Full Changelog**: [https://github.com/YumeYucca/YumeBox/compare/v0.7.1...v1.0.0](https://github.com/YumeYucca/YumeBox/compare/v0.7.1...v1.0.0)

## Choosing an APK variant

- `builtin`: Includes Geo data; recommended for first-time installation
- `external`: Smaller APK; recommended for updates
- Both variants have the same features
