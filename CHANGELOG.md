# What's Changed

### Desktop

- YumeBox now ships for Windows, Linux and macOS alongside Android. All four platforms share a version and build number.
- Windows x64 and ARM64 each have a setup EXE and a portable ZIP. Extract the entire ZIP to keep settings and profiles in the `data` folder beside `YumeBox.exe`.
- Linux x64 and ARM64 each have DEB, RPM, AppImage and tar.gz packages. macOS offers DMG, PKG and ZIP separately for Intel (`amd64`) and Apple silicon (`arm64`).
- Fixed TUN on macOS turning itself back on after being switched off.
- The macOS PKG now always installs to `/Applications`, and uninstalling the kernel service removes all of its data.

### Android

- Updated the built-in Zashboard address and restored startup for Rust-based kernels.
- Updated the Concord integration and Android patches.

[Changes since v1.0.0](https://github.com/YumeYucca/YumeBox/compare/v1.0.0...Moe)

## Choosing an APK variant

- `builtin`: Includes Geo data; recommended for first-time installation
- `external`: Smaller APK; recommended for updates
- Both variants have the same features
