<div align="center">
  <img src="docs/Yume.png" width="80" height="80" alt="">

# YumeBox

An open-source proxy client for Android, Windows, macOS and Linux.<br>
Compare latency across proxies and see which rule routed each connection.

**[Download](https://yumebox.yumeyuka.moe/en/download)** · [Android guide](https://yumebox.yumeyuka.moe/en/guide/quickstart) · [Desktop guide](https://yumebox.yumeyuka.moe/en/guide/desktop) · [Changelog](https://yumebox.yumeyuka.moe/en/update/history)

**English** · [简体中文](docs/README_ZH.md) · [日本語](docs/README_JA.md) · [Русский](docs/README_RU.md)

</div>

![YumeBox on macOS and Android showing the selected proxy, latency and transfer rates](docs/preview.png)

## Get connected

Bring a subscription URL or a mihomo YAML file. YumeBox doesn’t provide subscriptions or proxy servers.

### Android 13+ · ARM64

Get the [stable APK](https://github.com/YumeYucca/YumeBox/releases/latest) or use the [mirror](https://download.yumebox.yumeyuka.moe/). Choose `builtin` for your first install. It includes the Geo data that the smaller `external` APK omits.

Under **Config → Subscription → +**, import your profile, tap its card and choose **Enable**. Tap **Start** on **Home** and approve the VPN request. No root required.

### Windows · macOS · Linux

Sign in to GitHub and open a successful [Nightly build](https://github.com/YumeYucca/YumeBox/actions/workflows/ci-channel.yml). Under **Artifacts**, pick the desktop preview for your system (`amd64` for Intel or AMD x64, `arm64` for Apple silicon and other ARM64 devices).

Paste your URL in **Profiles** and press Enter, or drop a YAML file onto the window. On **Home**, choose **Rule** and turn on **System proxy**. For apps that ignore system proxy settings, try **TUN**.

## Why did this request bypass the proxy?

Open a site and search for its domain in **Connections**. On Android, go to **Settings → Extension Resources → Connections**. If the connection has already ended, switch to **Closed**.

In this [desktop screenshot](website/images/showcase/connections.webp), `i0.hdslb.com` matched the `domestic_cdn_non_ip` rule set. The chain `DIRECT → CNCDN` shows that the `CNCDN` group used a direct connection. To change the route, check that group’s selection first.

## Android features

- [Switch between cores](https://yumebox.yumeyuka.moe/en/guide/kernel) without reinstalling the app. YumeBox supports Mihomo, Concord, clash-rs and meow-rs.
- [Choose which apps use the VPN](https://yumebox.yumeyuka.moe/en/guide/access-control), or [stop it on your home Wi-Fi](https://yumebox.yumeyuka.moe/en/guide/wifi-automation) and restart it when you leave.
- [Save your rules as YAML or JavaScript overrides](https://yumebox.yumeyuka.moe/en/override/overview) so they survive subscription updates.

## Project

**Source**　[Android](android/) · [Desktop](desktop/) · [Website](website/) · [Build from source](https://yumebox.yumeyuka.moe/en/guide/build)

[Contributing](CONTRIBUTING.md) · [Report an issue](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe) · [Privacy](PRIVACY_POLICY.md) · [Usage statistics](https://analytics.yumebox.yumeyuka.moe/)

[AGPL-3.0](LICENSE) · [Third-party credits](docs/ThirdParty.md)
