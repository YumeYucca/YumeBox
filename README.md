# YumeBox

**English** · [简体中文](docs/README_ZH.md) · [日本語](docs/README_JA.md) · [Русский](docs/README_RU.md)

YumeBox is an open-source proxy client for **Android, Windows, macOS and Linux**. Import a subscription or a mihomo YAML file, compare proxy latency and see which rule routed a request. You provide the profile and proxy servers.

[Download](https://yumebox.yumeyuka.moe/en/download) · [Desktop guide](https://yumebox.yumeyuka.moe/en/guide/desktop) · [Android guide](https://yumebox.yumeyuka.moe/en/guide/quickstart) · [Changelog](https://yumebox.yumeyuka.moe/en/update/history)

![YumeBox on macOS and Android showing the selected proxy, latency and traffic](docs/preview.png)

## Install

| Platform | Package |
| --- | --- |
| Android 13+ · ARM64 | Get the APK from [Releases](https://github.com/YumeYucca/YumeBox/releases/latest) or the [mirror](https://download.yumebox.yumeyuka.moe/). Choose `builtin` for a first install. The smaller `external` APK leaves out Geo data. |
| Windows | Run the setup EXE or extract the entire portable ZIP. |
| macOS | Open the DMG and drag YumeBox into Applications, or use the PKG installer. |
| Linux | Choose DEB, RPM, AppImage or tar.gz. Requires GTK 4.14 or later and WebKitGTK 6.0. |

For **desktop previews**, sign in to GitHub, open a successful [Nightly build](https://github.com/YumeYucca/YumeBox/actions/workflows/ci-channel.yml) and choose a file under **Artifacts**. Use `amd64` for Intel or AMD x64 and `arm64` for Apple silicon or other ARM64 devices.

## Check your first connection

- **Desktop** — Open **Profiles**, paste a subscription URL and press Enter, or drop a YAML file into the window. On **Home**, select **Rule** and turn on **System proxy**. Use **TUN** for apps that ignore system proxy settings.
- **Android** — Tap **Config → Subscription → +**. Import a link, file or QR code. Tap the saved profile, choose **Enable**, then tap **Start** on **Home**. Approve the VPN prompt. The default Vpn Service mode works without root.

Open a website and search for its domain in **Connections**. On Android, find the list under **Settings → Extension Resources → Connections**. Check the matched rule and proxy chain. `DIRECT` means the request went directly to its destination.

## Android features

- [Switch cores](https://yumebox.yumeyuka.moe/en/guide/kernel) in the app. Choose Mihomo or one of three Rust cores (Concord, clash-rs and meow-rs). The download list shows compatible builds.
- [Choose apps](https://yumebox.yumeyuka.moe/en/guide/access-control) for the VPN or [switch it by Wi-Fi network](https://yumebox.yumeyuka.moe/en/guide/wifi-automation).
- Save [YAML or JavaScript overrides](https://yumebox.yumeyuka.moe/en/override/overview) separately so your changes survive subscription updates.

## Build from source

Follow the [build guide](https://yumebox.yumeyuka.moe/en/guide/build) first. Desktop builds require Go 1.27.5. Android uses a dedicated, patched MetaCubeX Go toolchain. From the repository root, run the command for your target.

| Target | Command |
| --- | --- |
| Android debug APK with Geo data | `python scripts/build.py android --variant debug --builtin` |
| Windows x64 | `python scripts/build.py windows-amd64` |
| Linux x64 | `python scripts/build.py linux-amd64` |
| macOS, both architectures | `python scripts/build.py macos` |

For Windows or Linux on ARM64, replace `amd64` with `arm64`. Look in `desktop/dist/` or `android/output_apk/debug/` for the packages.

## Project

[Android](android/) · [Desktop](desktop/) · [Website](website/) · [Contributing](CONTRIBUTING.md) · [Issues](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe) · [Privacy](PRIVACY_POLICY.md) · [Usage statistics](https://analytics.yumebox.yumeyuka.moe/)

The project is licensed under [AGPL-3.0](LICENSE). See [third-party credits](docs/ThirdParty.md) for additional licenses.
