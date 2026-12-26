<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**高性能代理客户端，也可以很好看**

<a href="https://awesomemygo.dev/apps/yumebox"><img src="https://awesomemygo.dev/badge.svg" height="20" alt="已收录于 Awesome MyGo"></a>&nbsp;<a href="https://app.codacy.com/gh/YumeYucca/YumeBox/dashboard?utm_source=gh&amp;utm_medium=referral&amp;utm_content=&amp;utm_campaign=Badge_grade"><img src="https://app.codacy.com/project/badge/Grade/731d810dd0f6423bb61b7c140653bc32" height="20" alt="Codacy Badge"></a>

**[下载](https://yumebox.yumeyuka.moe/download)** · [更新日志](https://yumebox.yumeyuka.moe/update/history)

[GitHub APK 下载量累计超过 21,000 次](https://github.com/YumeYucca/YumeBox/releases) · [APK 构建来源证明](https://github.com/YumeYucca/YumeBox/attestations)

[English](../README.md) · **简体中文** · [日本語](README_JA.md) · [Русский](README_RU.md)

</div>

![YumeBox 的 macOS 和 Android 界面](preview.png)

YumeBox 桌面版使用 [MyGo](https://github.com/egoist/mygo) 构建 Windows、macOS 和 Linux 的原生界面，已被 [Awesome MyGo](https://awesomemygo.dev/apps/yumebox) 收录。

## 赞助商

感谢 **Fengdu API Hub** 为本项目赞助 AI Token 额度！**立即体验 →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## 为什么高性能

在 Android 上，YumeBox 通过原生二进制程序直接转发流量。`VpnService` 创建虚拟网卡后，代理内核通过传入的文件描述符直接读写数据包。TUN 模式下，代理内核自行创建虚拟网卡并配置路由。eBPF 模式下，流量由 Linux 内核中的 eBPF 程序重定向。三种模式都无需将每个数据包交给 JVM 处理，减少了跨运行时的数据拷贝和上下文切换，降低了相应的延迟和 CPU 开销。

自研壳层通过统一的二进制接口（ABI）加载代理内核。适配器负责处理 Mihomo 各分支与 Concord、clash-rs、meow-rs 等 Rust 实现之间的差异，客户端无需为每种内核单独实现转发逻辑。

## 为什么稳定

在 Android 上，代理内核与客户端运行在不同的进程中。内核崩溃会中断流量转发，但客户端主进程仍可继续运行。内核进程退出时，系统会回收它占用的内存，并关闭该进程的文件描述符。

`VpnService` 模式下，客户端会定期检查内核进程的状态，确认内核异常退出后清理 VPN 会话并记录错误。TUN 和 eBPF 模式下，内核以独立的 Root 守护进程运行。客户端重启后，如果守护进程仍在运行，就能重新连接并接管现有会话，无需重启内核。
