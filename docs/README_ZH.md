<div align="center">
  <img src="Yume.png" width="80" height="80" alt="">

# YumeBox

**高性能代理客户端，也可以很好看**

在 Android 上，VpnService、TUN 和 eBPF 三种模式都由独立运行的原生二进制内核直接转发流量。数据包不经过 JVM，内核进程退出时，系统自动回收它占用的内存。Mihomo 的不同分支与 Concord、clash-rs、meow-rs 等 Rust 内核都通过同一套接口接入。

**[下载](https://yumebox.yumeyuka.moe/download)** · [Android 文档](https://yumebox.yumeyuka.moe/guide/quickstart) · [桌面端文档](https://yumebox.yumeyuka.moe/guide/desktop) · [更新日志](https://yumebox.yumeyuka.moe/update/history)

[English](../README.md) · **简体中文** · [日本語](README_JA.md) · [Русский](README_RU.md)

</div>

![YumeBox 的 macOS 和 Android 界面](preview.png)

| 平台 | 版本 | 主要功能 |
| --- | --- | --- |
| [Android 13 及以上 · ARM64](../android/) | 稳定版 | 内核切换、按应用分流、按 Wi-Fi 网络自动启停 VPN |
| [Windows · macOS · Linux](../desktop/) | 预览版 | 系统代理、TUN 模式、每条连接的匹配规则与代理链 |

YumeBox 不提供代理节点或订阅服务。

---

[构建文档](https://yumebox.yumeyuka.moe/guide/build) · [贡献指南](../CONTRIBUTING.md) · [问题反馈](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe)

[AGPL-3.0](../LICENSE) · [隐私政策](../PRIVACY_POLICY.md) · [第三方项目与许可](ThirdParty.md)
