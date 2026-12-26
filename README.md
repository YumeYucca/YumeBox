<div align="center">
  <img src="docs/Yume.svg" width="96" height="96" alt="">

# YumeBox

**High performance. Clean design.**

<p>
  <a href="https://github.com/YumeYucca/YumeBox/stargazers"><img src="https://img.shields.io/github/stars/YumeYucca/YumeBox?style=flat-square&amp;logo=github&amp;label=Stars&amp;labelColor=24262b&amp;color=936116" height="20" alt="GitHub stars"></a>
  <a href="https://github.com/YumeYucca/YumeBox/releases/latest"><img src="https://img.shields.io/github/v/release/YumeYucca/YumeBox?style=flat-square&amp;label=Release&amp;labelColor=24262b&amp;color=256382&amp;sort=date" height="20" alt="Latest GitHub release"></a>
  <a href="https://awesomemygo.dev/apps/yumebox"><img src="https://awesomemygo.dev/badge.svg" height="20" alt="Listed on Awesome MyGo"></a>
</p>

**[Download](https://yumebox.yumeyuka.moe/en/download)** · [Changelog](https://yumebox.yumeyuka.moe/en/update/history)

**English** · [简体中文](docs/README_ZH.md) · [日本語](docs/README_JA.md) · [Русский](docs/README_RU.md)

</div>

![YumeBox on macOS and Android](docs/preview.png)

## Sponsors

Thanks to **Fengdu API Hub** for sponsoring AI Token credits for this project! **Try it now →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## What makes YumeBox fast?

On Android, a native binary forwards traffic in a separate process. Once `VpnService` creates the virtual network interface, it passes the file descriptor to the proxy core, which reads and writes packets directly. In TUN mode, the core creates the interface and configures routing itself. In eBPF mode, a program in the Linux kernel redirects traffic. All three modes keep individual packets out of the JVM, avoiding the extra copies and context switches that would add latency and consume CPU time.

YumeBox’s custom shell loads proxy cores through a common application binary interface (ABI). Adapters handle the differences between Mihomo variants and Rust implementations such as Concord, clash-rs and meow-rs. The client needs no core-specific forwarding logic.

## What keeps YumeBox stable?

On Android, the proxy core runs in a separate process from the client. A core crash interrupts forwarding, but the client can keep running. When the core process exits, Android reclaims its memory and closes its file descriptors.

In `VpnService` mode, the client periodically checks the core process. If it confirms an unexpected exit, it cleans up the VPN session and records the error. In TUN and eBPF modes, the core runs as an independent root daemon. After a restart, the client can reconnect to a daemon that is still running and resume control of the session without restarting the core.
