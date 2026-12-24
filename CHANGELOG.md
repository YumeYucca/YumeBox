# What's Changed

### Desktop

- YumeBox now ships for Windows, Linux and macOS alongside Android. All four platforms share a version and build number.
- Windows installers support x64 and ARM64. Linux packages are available as DEB, RPM and tar.gz. On macOS, use the universal DMG or choose Intel (`amd64`) or Apple silicon (`arm64`).

### Android

- Updated the built-in Zashboard address and restored startup for Rust-based kernels.
- Updated the Concord integration and Android patches.

[Full changelog](https://github.com/YumeYucca/YumeBox/compare/v1.0.0...v1.0.1)

## Choosing an APK variant

- `builtin`: Includes Geo data; recommended for first-time installation
- `external`: Smaller APK; recommended for updates
- Both variants have the same features
