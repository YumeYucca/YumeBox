<div align="center">
  <img src="docs/Yume.svg" width="96" height="96" alt="">

# YumeBox

**High performance. Clean design.**

[![Listed on Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/yumebox)

**[Download](https://yumebox.yumeyuka.moe/en/download)** · [Install & update](https://yumebox.yumeyuka.moe/en/guide/install) · [Changelog](https://yumebox.yumeyuka.moe/en/update/history) · [OpenWrt](https://yumebox.yumeyuka.moe/en/guide/install#openwrt) · [Code signing policy](CODE_SIGNING.md)

**English** · [简体中文](docs/README_ZH.md) · [日本語](docs/README_JA.md) · [Русский](docs/README_RU.md)

</div>

![YumeBox on macOS and Android](docs/preview.png)

YumeBox for Windows, macOS and Linux uses [MyGo](https://github.com/egoist/mygo) for its native UI and is featured in the [Awesome MyGo showcase](https://awesomemygo.dev/apps/yumebox).

## Quick install

- [![Android APK](https://img.shields.io/badge/Android-APK-27854a?logo=android&logoColor=white)](https://update.yumebox.yumeyuka.moe/api/downloads?channel=stable&platform=android&arch=arm64&format=apk&output=redirect) Android 13 or later on ARM64. Click the badge to download the APK, then open it to install.
- [![Windows EXE / ZIP](https://img.shields.io/badge/Windows-EXE%20%7C%20ZIP-0078D4)](https://yumebox.yumeyuka.moe/en/guide/download#windows) Choose x64 or ARM64. Run the EXE or extract the portable ZIP.
- [![macOS DMG / PKG](https://img.shields.io/badge/macOS-DMG%20%7C%20PKG-555555?logo=apple&logoColor=white)](https://yumebox.yumeyuka.moe/en/guide/download#macos) Choose the DMG for Apple silicon or Intel, open it and drag YumeBox into Applications. The packages are not notarized by Apple.
- [![Linux DEB / RPM / AppImage](https://img.shields.io/badge/Linux-DEB%20%7C%20RPM%20%7C%20AppImage-B65300?logo=linux&logoColor=white)](https://yumebox.yumeyuka.moe/en/guide/download#linux) Supports x64 and ARM64. The script below selects the package for your distribution.
- [![OpenWrt opkg / apk](https://img.shields.io/badge/OpenWrt-opkg%20%7C%20apk-0072A5?logo=openwrt&logoColor=white)](https://yumebox.yumeyuka.moe/en/guide/download#openwrt) Choose the archive for your CPU and firmware (24.10, 25.12 or SNAPSHOT). After installation, open Services → YumeBox in LuCI.
- [![Web](https://img.shields.io/badge/Web-Dashboard-6253BD?logo=webassembly&logoColor=white)](https://yumeyucca.github.io/YumeBox/webpage/) Connect to an existing Mihomo controller in your browser. No client installation is required. [Download the ZIP to self-host](https://yumebox.yumeyuka.moe/en/guide/download#web)

> [!NOTE]
> The commands below install stable releases by default. If your platform has no stable release yet, manually download a [Nightly build](https://yumebox.yumeyuka.moe/en/guide/download?channel=nightly).

<details>
<summary><strong>Windows</strong> · One-click install (PowerShell)</summary>

Run this in PowerShell to install for the current user.

```powershell
irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex
```

</details>

<details>
<summary><strong>macOS</strong> · One-click install (Terminal)</summary>

Run this in Terminal to install the PKG for your Mac in `/Applications`.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

</details>

<details>
<summary><strong>Linux</strong> · One-click install (Shell)</summary>

Run this in a terminal as a regular user. The script selects a DEB, RPM or AppImage for your distribution and architecture.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

</details>

<details>
<summary><strong>OpenWrt</strong> · One-click install (SSH)</summary>

Connect to the router over SSH as root. This command installs the standalone packages without adding a feed.

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  ash -c "$installer" yumebox-install --archive
```

For updates from a signed feed, replace `--archive` with `--feed-only`, then install `luci-app-yumebox` in LuCI.

</details>

## Sponsors

Thanks to **Fengdu API Hub** for sponsoring AI Token credits for this project! **Try it now →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## Quick install

### Android

On an ARM64 device running Android 13 or later, [download the APK](https://update.yumebox.yumeyuka.moe/api/downloads?platform=android&output=redirect) and open it to install YumeBox.

### Windows

**Manual install** — [Download the x64 or ARM64 package](https://yumebox.yumeyuka.moe/en/guide/download#windows) and run the EXE. For the portable version, extract the entire ZIP.

**Or use PowerShell** — Run this command to install for the current user.

```powershell
irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex
```

### macOS

**Manual install** — [Download the DMG for Apple silicon or Intel](https://yumebox.yumeyuka.moe/en/guide/download#macos), open it and drag YumeBox into Applications.

**Or use Terminal** — The script selects the PKG for your Mac and installs YumeBox in `/Applications`.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

The macOS packages are not notarized by Apple.

### Linux

**Install with a script** — Run this as a regular user. The script selects a DEB, RPM or AppImage for your distribution and architecture.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

**Or install manually** — [Download a Linux package for x64 or ARM64](https://yumebox.yumeyuka.moe/en/guide/download#linux).

### OpenWrt

Supports 24.10, 25.12 and SNAPSHOT. After installation, open Services → YumeBox in LuCI.

**Install over SSH** — Log in to the router as `root` and run this command to install standalone packages without adding a feed.

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  ash -c "$installer" yumebox-install --archive
```

**Or install manually** — [Download the archive for your firmware and CPU](https://yumebox.yumeyuka.moe/en/guide/download#openwrt) and follow the [offline installation guide](https://yumebox.yumeyuka.moe/en/guide/install#openwrt).

To use a signed feed instead, replace `--archive` with `--feed-only` in the command above, then install `luci-app-yumebox` in LuCI.

### Web

[Open the Web dashboard](https://yumeyucca.github.io/YumeBox/webpage/) · [Download the ZIP to self-host](https://yumebox.yumeyuka.moe/en/guide/download#web)

Connect to an existing Mihomo controller in your browser. No client installation is required.

## What makes YumeBox fast?

On Android, a native binary forwards traffic in a separate process. Once `VpnService` creates the virtual network interface, it passes the file descriptor to the proxy core, which reads and writes packets directly. In TUN mode, the core creates the interface and configures routing itself. In eBPF mode, a program in the Linux kernel redirects traffic. All three modes keep individual packets out of the JVM, avoiding the extra copies and context switches that would add latency and consume CPU time.

YumeBox’s custom shell loads proxy cores through a common application binary interface (ABI). Adapters handle the differences between Mihomo variants and Rust implementations such as Concord, clash-rs and meow-rs. The client needs no core-specific forwarding logic.

## What keeps YumeBox stable?

On Android, the proxy core runs in a separate process from the client. A core crash interrupts forwarding, but the client can keep running. When the core process exits, Android reclaims its memory and closes its file descriptors.

In `VpnService` mode, the client periodically checks the core process. If it confirms an unexpected exit, it cleans up the VPN session and records the error. In TUN and eBPF modes, the core runs as an independent root daemon. After a restart, the client can reconnect to a daemon that is still running and resume control of the session without restarting the core.
