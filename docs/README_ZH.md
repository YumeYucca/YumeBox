# YumeBox

[English](../README.md) · **简体中文** · [日本語](README_JA.md) · [Русский](README_RU.md)

YumeBox 是一款开源代理客户端，支持 **Android、Windows、macOS 和 Linux**。导入订阅或 mihomo YAML 文件后，可以比较节点延迟，查看每条连接命中的规则和实际使用的节点。请自备配置，YumeBox 不提供节点或订阅。

[下载](https://yumebox.yumeyuka.moe/download) · [桌面端入门](https://yumebox.yumeyuka.moe/guide/desktop) · [Android 入门](https://yumebox.yumeyuka.moe/guide/quickstart) · [更新日志](https://yumebox.yumeyuka.moe/update/history)

![macOS 和 Android 上的 YumeBox 首页，显示当前节点、延迟和流量](preview.png)

## 下载与安装

| 平台 | 安装包 |
| --- | --- |
| Android 13 及以上 · ARM64 | 从 [GitHub Releases](https://github.com/YumeYucca/YumeBox/releases/latest) 或[下载站](https://download.yumebox.yumeyuka.moe/)获取 APK。首次安装推荐内置 Geo 数据的 `builtin`。已有 Geo 数据时可以选体积更小的 `external`。 |
| Windows | 运行 setup 安装程序，或将便携版 ZIP 完整解压后启动。 |
| macOS | 打开 DMG，把 YumeBox 拖入「应用程序」，也可以用 PKG 安装。 |
| Linux | 按发行版选择 DEB、RPM、AppImage 或 tar.gz。需要 GTK 4.14 及以上和 WebKitGTK 6.0。 |

下载**桌面预览版**时，登录 GitHub，打开一次成功的 [Nightly 构建](https://github.com/YumeYucca/YumeBox/actions/workflows/ci-channel.yml)，在 **Artifacts** 中选择安装包。Intel 或 AMD 的 x64 处理器选 `amd64`，Apple 芯片和其他 ARM64 设备选 `arm64`。

## 检查第一条连接

- **桌面端**　在「配置」粘贴订阅地址后按回车，或将 YAML 文件拖到窗口里。回到「首页」，选择「规则」并开启「系统代理」。应用不读取系统代理设置时，可以启用 TUN。
- **Android**　打开「配置 → 订阅 → ＋」，粘贴链接、选择本地文件或扫描二维码。点开保存的配置卡片，选择「启用」。回到首页点「启动」，按系统提示允许 VPN 连接。默认的 Vpn Service 模式无需 Root。

用浏览器打开一个网站，在「连接」里搜索域名。Android 的入口在「设置 → 扩展资源 → 连接」。点开记录，查看命中的规则和代理链路。链路中的 `DIRECT` 表示直连。

## Android 上的常用功能

- [在应用内切换内核](https://yumebox.yumeyuka.moe/guide/kernel)。支持 Mihomo 和三款 Rust 内核 Concord、clash-rs、meow-rs。可安装的版本以应用内列表为准。
- [按应用分流](https://yumebox.yumeyuka.moe/guide/access-control)，或[按 Wi-Fi 网络自动启停 VPN](https://yumebox.yumeyuka.moe/guide/wifi-automation)。
- 把改动单独保存为 [YAML 或 JavaScript 覆写](https://yumebox.yumeyuka.moe/override/overview)，更新订阅后仍可沿用自己的规则。

## 从源码构建

先按[构建指南](https://yumebox.yumeyuka.moe/guide/build)准备工具。桌面端需要 Go 1.27.5，Android 使用单独打过补丁的 MetaCubeX Go 工具链。在仓库根目录执行对应平台的命令。

| 目标 | 命令 |
| --- | --- |
| Android 调试版，内置 Geo | `python scripts/build.py android --variant debug --builtin` |
| Windows x64 | `python scripts/build.py windows-amd64` |
| Linux x64 | `python scripts/build.py linux-amd64` |
| macOS 双架构 | `python scripts/build.py macos` |

构建 Windows 或 Linux 的 ARM64 版本时，将命令中的 `amd64` 换成 `arm64`。桌面安装包在 `desktop/dist/`，Android 调试包在 `android/output_apk/debug/`。

## 项目资料

[Android 源码](../android/) · [桌面端源码](../desktop/) · [官网源码](../website/) · [贡献指南](../CONTRIBUTING.md) · [反馈问题](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe) · [隐私政策](../PRIVACY_POLICY.md) · [使用统计](https://analytics.yumebox.yumeyuka.moe/)

本项目使用 [AGPL-3.0](../LICENSE) 许可。第三方项目及许可见[致谢](ThirdParty.md)。
