<div align="center">
  <img src="docs/Yume.png" width="80" height="80" alt="">

# YumeBox

**High performance. Clean design.**

**[Download](https://yumebox.yumeyuka.moe/en/download)** · [Android docs](https://yumebox.yumeyuka.moe/en/guide/quickstart) · [Desktop docs](https://yumebox.yumeyuka.moe/en/guide/desktop) · [Changelog](https://yumebox.yumeyuka.moe/en/update/history)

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

| Platform | Release | Key features |
| --- | --- | --- |
| [Android 13+ · ARM64](android/) | Stable | Switchable proxy cores, per-app routing and Wi-Fi automation |
| [Windows · macOS · Linux](desktop/) | Preview | System proxy, TUN mode and per-connection routing details |

YumeBox does not provide proxy servers or subscriptions.

---

[Build guide](https://yumebox.yumeyuka.moe/en/guide/build) · [Contributing](CONTRIBUTING.md) · [Report an issue](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe)

[AGPL-3.0](LICENSE) · [Privacy policy](PRIVACY_POLICY.md) · [Third-party notices](docs/ThirdParty.md)
