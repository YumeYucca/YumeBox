# What's Changed

YumeBox 1.1.0 brings the first desktop apps for Windows, macOS and Linux, a LuCI dashboard for OpenWrt and a Web dashboard for existing Mihomo controllers.

### Desktop

- Start in the system tray, open a saved profile without refreshing its subscription and browse cached nodes while the core is stopped.
- Download, import and switch between Mihomo builds. Use a manual system proxy or PAC, and turn TUN on or off independently.
- Import YAML and JavaScript overrides from files or links. Edit them in separate windows, set a default YAML override and choose the order for each profile.
- Check for Stable or Nightly updates in Settings, read the release notes and open the download page.
- Fixed proxy recovery after shutdown and a macOS issue that turned TUN back on after you disabled it. The macOS PKG installs to `/Applications`, and removing the core service now clears its data.

### OpenWrt

- Install a standalone archive or use a signed package feed. OpenWrt 24.10 uses opkg, while 25.12 and SNAPSHOT use apk. Packages cover 24 CPU architectures across 67 firmware and architecture combinations.
- Open YumeBox from LuCI to import profiles, switch nodes and control Mihomo. LuCI uses a local socket and respects the external controller settings in your YAML.
- Choose TUN or transparent proxying for the router and LAN clients. Transparent mode supports TProxy for TCP and UDP, plus Redirect for TCP. Unset options follow the profile.
- Apply a default YAML override, then run each profile's YAML and JavaScript overrides in order. Refreshing a subscription keeps those selections and leaves the original file intact.
- **Upgrading from an earlier Nightly?** The core package was renamed from `yumebox-mihomo-alpha` to `yumebox-kernel`. Upgrade `yumebox` and `yumebox-kernel` together.

### Web

- Connect to an existing Mihomo controller from a browser. Save connection details in Settings, switch nodes, inspect connections and run DNS queries.
- Web and OpenWrt now share the desktop dashboard layout, support five languages and offer expandable tabs on small screens.

### Android

- One ARM64 APK includes GeoIP, GeoSite and ASN data for new installs and updates. YumeBox verifies the size and SHA-256 of each update downloaded from GitHub Releases.
- View the active runtime configuration from the profile menu. With overrides disabled, YumeBox passes the original YAML through to Mihomo.
- Download cores and remove inactive ones in Settings. In Root mode, YumeBox falls back to HTTP if the system denies IPC access.
- Fixed startup failures with Unicode profile names and Rust-based cores, and improved Sub-Store startup and regular expression compatibility.
- Updated the built-in Zashboard address and the Concord integration.

### Downloads

- Windows x64 and ARM64 each have an EXE installer and a portable ZIP. Extract the entire ZIP to keep profiles and settings in the `data` folder beside `YumeBox.exe`.
- Linux x64 and ARM64 builds come as DEB, RPM, AppImage and tar.gz. macOS offers DMG, PKG and ZIP for Intel and Apple silicon. The macOS packages are not notarized by Apple.
- [Nightly](https://github.com/YumeYucca/YumeBox/releases/tag/pre-release) keeps the latest build for each platform on one page. Stable versions remain available under their own tags.

[Changes since v1.0.0](https://github.com/YumeYucca/YumeBox/compare/v1.0.0...Moe)
