<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**高性能代理客户端，也可以很好看**

[![已收录于 Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/yumebox)

**[下载](https://yumebox.yumeyuka.moe/download)** · [安装和更新](https://yumebox.yumeyuka.moe/guide/install) · [更新日志](https://yumebox.yumeyuka.moe/update/history) · [OpenWrt](https://yumebox.yumeyuka.moe/guide/install#openwrt) · [代码签名政策](../CODE_SIGNING.md "Code signing policy")

[English](../README.md) · **简体中文** · [日本語](README_JA.md) · [Русский](README_RU.md)

</div>

![YumeBox 的 macOS 和 Android 界面](preview.png)

YumeBox 桌面版使用 [MyGo](https://github.com/egoist/mygo) 构建 Windows、macOS 和 Linux 的原生界面，已被 [Awesome MyGo](https://awesomemygo.dev/apps/yumebox) 收录。

## 快速安装

- [![Android APK](https://img.shields.io/badge/Android-APK-27854a?logo=android&logoColor=white)](https://update.yumebox.yumeyuka.moe/api/downloads?channel=stable&platform=android&arch=arm64&format=apk&output=redirect) Android 13 及以上，ARM64。点击徽章下载 APK，打开后按提示安装。
- [![Windows EXE / ZIP](https://img.shields.io/badge/Windows-EXE%20%7C%20ZIP-0078D4)](https://yumebox.yumeyuka.moe/guide/download#windows) 选择 x64 或 ARM64，运行 EXE 安装，或解压 ZIP 使用便携版。
- [![macOS DMG / PKG](https://img.shields.io/badge/macOS-DMG%20%7C%20PKG-555555?logo=apple&logoColor=white)](https://yumebox.yumeyuka.moe/guide/download#macos) 按 Apple 芯片或 Intel 选择 DMG，打开后将 YumeBox 拖入「应用程序」。安装包未经 Apple 公证。
- [![Linux DEB / RPM / AppImage](https://img.shields.io/badge/Linux-DEB%20%7C%20RPM%20%7C%20AppImage-B65300?logo=linux&logoColor=white)](https://yumebox.yumeyuka.moe/guide/download#linux) 支持 x64 和 ARM64。下方脚本会自动选择适合当前发行版的安装包。
- [![OpenWrt opkg / apk](https://img.shields.io/badge/OpenWrt-opkg%20%7C%20apk-0072A5?logo=openwrt&logoColor=white)](https://yumebox.yumeyuka.moe/guide/download#openwrt) 支持 24.10、25.12 和 SNAPSHOT。按固件与 CPU 架构选择压缩包。安装后在 LuCI 的「服务 → YumeBox」中启动。
- [![Web](https://img.shields.io/badge/Web-Dashboard-6253BD?logo=webassembly&logoColor=white)](https://yumeyucca.github.io/YumeBox/webpage/) 在浏览器中连接已运行的 Mihomo 控制器，无需安装客户端。 [下载 ZIP 自行部署](https://yumebox.yumeyuka.moe/guide/download#web)

> [!NOTE]
> 以下命令默认安装稳定版。若你的平台还没有稳定版，可手动下载 [Nightly 测试版](https://yumebox.yumeyuka.moe/guide/download?channel=nightly)。

<details>
<summary><strong>Windows</strong> · 一键安装 (PowerShell)</summary>

打开 PowerShell，运行以下命令为当前用户安装。

```powershell
irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex
```

</details>

<details>
<summary><strong>macOS</strong> · 一键安装 (Terminal)</summary>

在终端运行，脚本会选择匹配芯片的 PKG 并安装到 `/Applications`。

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

</details>

<details>
<summary><strong>Linux</strong> · 一键安装 (Shell)</summary>

用普通用户打开终端，运行以下命令。脚本会按发行版和架构选择 DEB、RPM 或 AppImage。

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

</details>

<details>
<summary><strong>OpenWrt</strong> · 一键安装 (SSH)</summary>

通过 SSH 以 root 登录路由器后运行。此命令安装独立包，不添加软件源。

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  ash -c "$installer" yumebox-install --archive
```

如需通过签名软件源更新，将命令末尾的 `--archive` 换成 `--feed-only`，再从 LuCI 安装 `luci-app-yumebox`。

</details>

## 赞助商

感谢 **Fengdu API Hub** 为本项目赞助 AI Token 额度！**立即体验 →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## 快速安装

### Android

在 Android 13 及以上的 ARM64 设备上[下载 APK](https://update.yumebox.yumeyuka.moe/api/downloads?platform=android&output=redirect)，打开后按提示安装。

### Windows

**手动安装**　[下载 x64 或 ARM64 安装包](https://yumebox.yumeyuka.moe/guide/download#windows)，运行 EXE。使用便携版时，完整解压 ZIP 即可。

**或用 PowerShell 一键安装**　运行以下命令，为当前用户安装。

```powershell
irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex
```

### macOS

**手动安装**　[下载适用于 Apple 芯片或 Intel 的 DMG](https://yumebox.yumeyuka.moe/guide/download#macos)，打开后将 YumeBox 拖入「应用程序」。

**或用终端一键安装**　脚本会自动选择匹配的 PKG 并安装到 `/Applications`。

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

macOS 安装包未经 Apple 公证。

### Linux

**一键安装**　以普通用户在终端运行以下命令，脚本会根据发行版和架构选择 DEB、RPM 或 AppImage。

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

**或手动安装**　[下载适用于 x64 或 ARM64 的 Linux 安装包](https://yumebox.yumeyuka.moe/guide/download#linux)。

### OpenWrt

支持 24.10、25.12 和 SNAPSHOT。安装后在 LuCI 的「服务 → YumeBox」中启动。

**SSH 一键安装**　以 `root` 登录路由器，运行以下命令安装独立包，不添加软件源。

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  ash -c "$installer" yumebox-install --archive
```

**或手动安装**　按固件版本和 CPU 架构[下载压缩包](https://yumebox.yumeyuka.moe/guide/download#openwrt)，按[离线安装指南](https://yumebox.yumeyuka.moe/guide/install#openwrt)安装。

如需使用签名软件源，将上面的 `--archive` 换成 `--feed-only`，再从 LuCI 安装 `luci-app-yumebox`。

### Web

[打开 Web 面板](https://yumeyucca.github.io/YumeBox/webpage/) · [下载 ZIP 自行部署](https://yumebox.yumeyuka.moe/guide/download#web)

在浏览器中连接已运行的 Mihomo 控制器，无需安装客户端。

## 为什么高性能

在 Android 上，YumeBox 通过原生二进制程序直接转发流量。`VpnService` 创建虚拟网卡后，代理内核通过传入的文件描述符直接读写数据包。TUN 模式下，代理内核自行创建虚拟网卡并配置路由。eBPF 模式下，流量由 Linux 内核中的 eBPF 程序重定向。三种模式都无需将每个数据包交给 JVM 处理，减少了跨运行时的数据拷贝和上下文切换，降低了相应的延迟和 CPU 开销。

自研壳层通过统一的二进制接口（ABI）加载代理内核。适配器负责处理 Mihomo 各分支与 Concord、clash-rs、meow-rs 等 Rust 实现之间的差异，客户端无需为每种内核单独实现转发逻辑。

## 为什么稳定

在 Android 上，代理内核与客户端运行在不同的进程中。内核崩溃会中断流量转发，但客户端主进程仍可继续运行。内核进程退出时，系统会回收它占用的内存，并关闭该进程的文件描述符。

`VpnService` 模式下，客户端会定期检查内核进程的状态，确认内核异常退出后清理 VPN 会话并记录错误。TUN 和 eBPF 模式下，内核以独立的 Root 守护进程运行。客户端重启后，如果守护进程仍在运行，就能重新连接并接管现有会话，无需重启内核。
