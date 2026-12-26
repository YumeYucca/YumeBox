<div align="center">
  <img src="docs/Yume.svg" width="96" height="96" alt="">

# YumeBox

**High performance. Clean design.**

<a href="https://awesomemygo.dev/apps/yumebox"><img src="https://awesomemygo.dev/badge.svg" height="20" alt="Listed on Awesome MyGo"></a>&nbsp;<a href="https://app.codacy.com/gh/YumeYucca/YumeBox/dashboard?utm_source=gh&amp;utm_medium=referral&amp;utm_content=&amp;utm_campaign=Badge_grade"><img src="https://app.codacy.com/project/badge/Grade/731d810dd0f6423bb61b7c140653bc32" height="20" alt="Codacy Badge"></a>

**[Download](https://yumebox.yumeyuka.moe/en/download)** · [Changelog](https://yumebox.yumeyuka.moe/en/update/history)

[21,000+ APK downloads on GitHub](https://github.com/YumeYucca/YumeBox/releases) · [APK build attestations](https://github.com/YumeYucca/YumeBox/attestations)

**English** · [简体中文](docs/README_ZH.md) · [日本語](docs/README_JA.md) · [Русский](docs/README_RU.md)

</div>

![YumeBox on macOS and Android](docs/preview.png)

YumeBox for Windows, macOS and Linux uses [MyGo](https://github.com/egoist/mygo) for its native UI and is featured in the [Awesome MyGo showcase](https://awesomemygo.dev/apps/yumebox).

## Sponsors

Thanks to **Fengdu API Hub** for sponsoring AI Token credits for this project! **Try it now →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## What makes YumeBox fast?

On Android, a native binary forwards traffic in a separate process. Once `VpnService` creates the virtual network interface, it passes the file descriptor to the proxy core, which reads and writes packets directly. In TUN mode, the core creates the interface and configures routing itself. In eBPF mode, a program in the Linux kernel redirects traffic. All three modes keep individual packets out of the JVM, avoiding the extra copies and context switches that would add latency and consume CPU time.

YumeBox’s custom shell loads proxy cores through a common application binary interface (ABI). Adapters handle the differences between Mihomo variants and Rust implementations such as Concord, clash-rs and meow-rs. The client needs no core-specific forwarding logic.

## What keeps YumeBox stable?

On Android, the proxy core runs in a separate process from the client. A core crash interrupts forwarding, but the client can keep running. When the core process exits, Android reclaims its memory and closes its file descriptors.

In `VpnService` mode, the client periodically checks the core process. If it confirms an unexpected exit, it cleans up the VPN session and records the error. In TUN and eBPF modes, the core runs as an independent root daemon. After a restart, the client can reconnect to a daemon that is still running and resume control of the session without restarting the core.
