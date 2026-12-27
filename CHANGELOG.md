# What's Changed

- [Nightly](https://github.com/YumeYucca/YumeBox/releases/tag/pre-release) now keeps the latest build for each platform on one release page. Stable versions remain available under their own tags.

### Desktop

- YumeBox now ships for Windows, Linux and macOS alongside Android. All four platforms share a version and build number.
- Windows x64 and ARM64 each have a setup EXE and a portable ZIP. Extract the entire ZIP to keep settings and profiles in the `data` folder beside `YumeBox.exe`.
- Linux x64 and ARM64 each have DEB, RPM, AppImage and tar.gz packages. macOS offers DMG, PKG and ZIP separately for Intel (`amd64`) and Apple silicon (`arm64`).
- Fixed TUN on macOS turning itself back on after being switched off.
- The macOS PKG now always installs to `/Applications`, and uninstalling the kernel service removes all of its data.

### Android

- Android updates now download from GitHub Releases and verify the APK size and SHA-256 before installation.
- One ARM64 APK now includes GeoIP, GeoSite and ASN data for both first installs and updates.
- Updated the built-in Zashboard address and restored startup for Rust-based kernels.
- Updated the Concord integration and Android patches.

[Changes since v1.0.0](https://github.com/YumeYucca/YumeBox/compare/v1.0.0...Moe)
