<div align="center">
  <img src="Yume.png" width="80" height="80" alt="">

# YumeBox

**高性能代理客户端，也可以很好看**

通过自研壳层实现原生二进制转发，无需绑定特定内核，兼容任意 Mihomo 分支及 Rust 重写实现。从 VPN Service 到 TUN 与 eBPF，全链路原生接管。严格的进程隔离机制确保极端情况下的高可用性——只要内核不崩，客户端便永不宕机。

**[下载](https://yumebox.yumeyuka.moe/download)** · [Android 文档](https://yumebox.yumeyuka.moe/guide/quickstart) · [桌面端文档](https://yumebox.yumeyuka.moe/guide/desktop) · [更新日志](https://yumebox.yumeyuka.moe/update/history)

[English](../README.md) · **简体中文** · [日本語](README_JA.md) · [Русский](README_RU.md)

</div>

![YumeBox 的 macOS 和 Android 界面](preview.png)

## 为什么高性能

在 Android 上，YumeBox 通过原生二进制程序直接转发流量。`VpnService` 创建虚拟网卡后，代理内核通过传入的文件描述符直接读写数据包。TUN 模式下，代理内核自行创建虚拟网卡并配置路由。eBPF 模式下，流量由 Linux 内核中的 eBPF 程序重定向。三种模式都无需将每个数据包交给 JVM 处理，减少了跨运行时的数据拷贝和上下文切换，降低了相应的延迟和 CPU 开销。

YumeBox 的自研壳层通过统一的二进制接口（ABI）加载代理内核。适配器负责处理 Mihomo 各分支与 Concord、clash-rs、meow-rs 等 Rust 实现之间的差异，客户端无需为每种内核单独实现转发逻辑。代理内核与客户端分属不同进程，内核退出时，系统会回收该进程占用的内存。即使内核崩溃导致转发中断，客户端主进程仍可继续运行。

| 平台 | 版本 | 主要功能 |
| --- | --- | --- |
| [Android 13 及以上 · ARM64](../android/) | 稳定版 | 内核切换、按应用分流、按 Wi-Fi 网络自动启停 VPN |
| [Windows · macOS · Linux](../desktop/) | 预览版 | 系统代理、TUN 模式、每条连接的匹配规则与代理链 |

YumeBox 不提供代理节点或订阅服务。

---

[构建文档](https://yumebox.yumeyuka.moe/guide/build) · [贡献指南](../CONTRIBUTING.md) · [问题反馈](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe)

[AGPL-3.0](../LICENSE) · [隐私政策](../PRIVACY_POLICY.md) · [第三方项目与许可](ThirdParty.md)
