# What's Changed

YumeBox 1.1.0 brings the first desktop apps for Windows, macOS and Linux, a LuCI dashboard for OpenWrt and a Web dashboard for existing Mihomo controllers.

### Upgrade notes

- The **Android** app no longer includes the “eBPF listener with mainland China IP bypass” override. Existing profiles skip it. If you used it, check your listener and bypass settings before upgrading.
- Back up `/etc/config/yumebox` and `/etc/yumebox/` before upgrading **OpenWrt** packages. If you still use the old all-in-one package, follow the migration steps in the [installation guide](https://yumebox.yumeyuka.moe/en/guide/install#openwrt) first.
- The **OpenWrt Nightly** core package was renamed from `yumebox-mihomo-alpha` to `yumebox-kernel`. Update `yumebox` and `yumebox-kernel` together.
- If you added the old Nightly feed on OpenWrt 24.10, run the feed installer once more to select the index for your architecture. This step is unnecessary on 25.12 and SNAPSHOT.

### Desktop

- Drag in a YAML file or add a subscription URL. Enter an AGE key to open an encrypted profile. Each profile keeps its own working directory for downloaded resources.
- Start in the system tray, open a saved profile without refreshing its subscription and browse cached nodes while the core is stopped.
- Choose whether to start at login, reconnect on launch or restart a crashed core. Refreshing a subscription no longer resumes a paused proxy.
- Download Mihomo Alpha, Stable or Smart, or import a custom Mihomo build. Install, restart, repair or remove the core service in Settings.
- System proxy and TUN can run together or independently. Manual proxy settings and PAC use the ports Mihomo actually listens on. Windows also restores proxy settings for individual dial-up and VPN connections.
- Configure the TUN stack, MTU, IPv6, DNS hijacking and excluded routes. Turn LAN access on separately when other devices need the local proxy.
- Local control uses a named pipe on Windows and a Unix socket on macOS and Linux. You can also control another Mihomo instance and save its access key in the system credential store when available.
- Without overrides, Desktop passes the original YAML to Mihomo, preserving comments and anchors. Explicit overrides affect the runtime copy and leave the subscription untouched.
- Import YAML and JavaScript overrides from files or links. Edit them in separate windows, set a default YAML override and choose the order for each profile.
- The interface follows the system language and theme. Adjust the sidebar width, font, size and weight, or use search to jump to a setting.
- Check for Stable or Nightly updates in Settings, read the release notes and open the download page.
- Fixed proxy recovery after shutdown and a macOS issue that turned TUN back on after you disabled it. The macOS PKG installs to `/Applications`, and removing the core service now clears its data.

### OpenWrt

- Install a standalone archive or use a signed package feed. OpenWrt 24.10 uses opkg, while 25.12 and SNAPSHOT use apk. Packages cover 24 CPU architectures across 67 firmware and architecture combinations.
- The core, background service, dashboard and LuCI integration are separate packages. With a signed feed configured, check for updates in LuCI or with `yumebox-update`. Run `yumebox-update --apply` to upgrade installed YumeBox components.
- Open YumeBox from LuCI to import profiles, switch nodes and control Mihomo. LuCI uses a local socket and respects the external controller settings in your YAML.
- On a fresh install, TUN and inbound ports follow the profile. YumeBox adds no transparent proxy rules until you enable them. You can set the TUN device, stack, MTU and interface filters separately.
- Choose TUN or transparent proxying for the router and LAN clients. Transparent mode supports TProxy for TCP and UDP, plus Redirect for TCP. Unset options follow the profile.
- TUN and transparent proxying are mutually exclusive. Switching modes preserves the settings for each. Transparent proxying can pick free ports without opening HTTP or SOCKS ports to LAN clients.
- Network changes apply automatically. While the service is running, YumeBox checks listeners, routes and firewall rules. If a check fails, it rolls back the change without overwriting newer edits.
- Reloading the service restores missing routing rules. Updating an inactive subscription no longer reloads the running core. The browser refreshes the cached dashboard after a package upgrade.
- Apply a default YAML override, then run each profile's YAML and JavaScript overrides in order. Refreshing a subscription keeps those selections and leaves the original file intact.

### Dashboard on Desktop, OpenWrt and Web

- See live traffic, the active route and service availability on Home. Exit checks now use IP.SB to show the public IP and network operator.
- Search and collapse proxy groups, switch nodes and test latency for a group or all nodes. Large groups load cards as they come into view.
- Search and sort connections, open details and review closed connections. Batch disconnect asks for confirmation and checks which connections still match the filter.
- Inspect rules and live logs, and refresh proxy and rule providers separately. If one update fails, the panel keeps the results of successful updates.
- Web and OpenWrt now share the desktop dashboard layout, support five languages and offer expandable tabs on small screens.

### Web dashboard

- Use the [hosted dashboard](https://yumeyucca.github.io/YumeBox/webpage/) or download the Web ZIP to serve it yourself. The dashboard connects to a running Mihomo instance. Manage profiles and overrides in Desktop or LuCI.
- Connect to a Mihomo controller in Settings. The browser remembers successful connections and reconnects on the next visit. If it cannot reconnect, it opens Settings. Disconnecting manually clears the saved access key.
- Web and OpenWrt load compressed WebAssembly progressively, reuse connection data between updates and pause polling in hidden tabs. Scrolling a table on a touchscreen no longer opens a row by mistake.

### Android

- One ARM64 APK includes GeoIP, GeoSite and ASN data for new installs and updates. YumeBox verifies the size and SHA-256 of each update downloaded from GitHub Releases.
- Open Runtime config from a profile's menu to inspect the active configuration or preview it before starting. With overrides off, YumeBox passes the original YAML through to Mihomo.
- Profiles and overrides now use Mihomo’s YAML parser. This preserves the order of DNS policies and keeps values such as `00123` intact when a field expects a string.
- Manage downloaded cores in Settings. The simplified download picker shows available builds, and you can remove cores that are not in use.
- When IPC is preferred, Root mode checks that the socket actually works and falls back to HTTP if access is denied. Selecting HTTP directly is also respected.
- Switching profiles discards late provider results from the previous session. Provider sorting now runs off the main thread, and opening the profile menu pauses the traffic animation behind it.
- Fixed startup failures with Unicode profile names and Rust-based cores, and improved Sub-Store startup and regular expression compatibility.
- Updated the built-in Zashboard address and refreshed compatibility patches for Concord, clash-rs and meow-rs.

### Downloads

- The download page recommends a package for your device. PowerShell and shell installers select the stable build for your system and architecture and verify its SHA-256 before installation.
- Windows x64 and ARM64 each have an EXE installer and a portable ZIP. Extract the entire ZIP to keep profiles and settings in the `data` folder beside `YumeBox.exe`.
- Linux x64 and ARM64 builds come as DEB, RPM, AppImage and tar.gz. macOS offers DMG, PKG and ZIP for Intel and Apple silicon. The macOS packages are not notarized by Apple.
- [Nightly](https://github.com/YumeYucca/YumeBox/releases/tag/pre-release) keeps the latest build for each platform on one page. Stable versions remain available under their own tags.
- Stable filenames include the version, such as `v1.1.0`. Nightly filenames use the build date and number. An update for one platform keeps the latest working downloads for the others.
- OpenWrt Nightly updates common x86_64 and ARM64 targets first. A full build runs every three days. Other targets keep their last signed packages between full builds.

[Changes since v1.0.0](https://github.com/YumeYucca/YumeBox/compare/v1.0.0...Moe)
