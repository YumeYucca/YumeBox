<div align="center">
  <img src="Yume.png" width="80" height="80" alt="">

# YumeBox

适用于 Android、Windows、macOS 和 Linux 的开源代理客户端<br>
比较节点延迟，查看每条连接命中的规则和实际使用的节点。

**[下载 YumeBox](https://yumebox.yumeyuka.moe/download)** · [Android 入门](https://yumebox.yumeyuka.moe/guide/quickstart) · [桌面端入门](https://yumebox.yumeyuka.moe/guide/desktop) · [更新日志](https://yumebox.yumeyuka.moe/update/history)

[English](../README.md) · **简体中文** · [日本語](README_JA.md) · [Русский](README_RU.md)

</div>

![macOS 和 Android 上的 YumeBox，显示当前节点、延迟和实时网速](preview.png)

## 第一次连接

准备好订阅链接或 mihomo YAML 配置文件。YumeBox 不提供节点或订阅。

### Android 13 及以上 · ARM64

从 [GitHub Releases](https://github.com/YumeYucca/YumeBox/releases/latest) 或[下载站](https://download.yumebox.yumeyuka.moe/)获取 APK。首次安装推荐 `builtin`，已包含 Geo 数据。`external` 体积更小，Geo 数据需另行下载。

在「配置 → 订阅 → ＋」导入配置，点开卡片，选择「启用」。回到首页点「启动」，按提示允许 VPN 连接。默认模式无需 Root。

### Windows · macOS · Linux

登录 GitHub，打开一次成功的 [Nightly 构建](https://github.com/YumeYucca/YumeBox/actions/workflows/ci-channel.yml)，在 **Artifacts** 中下载桌面预览版。Intel 或 AMD 的 x64 电脑选 `amd64`，Apple 芯片和其他 ARM64 设备选 `arm64`。

在「配置」里粘贴订阅链接后按回车，或把 YAML 文件拖进窗口。回到首页，选择「规则」并开启「系统代理」。如果某个应用不读取系统代理设置，可以试试 TUN。

## 为什么换了节点，网站还是直连？

用浏览器打开网站，在「连接」里搜索域名。Android 的入口在「设置 → 扩展资源 → 连接」。请求已结束时，切到「已关闭」查看。

在[这张桌面端截图](../website/images/showcase/connections.webp)里，`i0.hdslb.com` 命中了 `domestic_cdn_non_ip` 规则集。代理链路显示 `DIRECT → CNCDN`，说明 `CNCDN` 组选择了直连。要改变这条请求的去向，先到「代理」页检查 `CNCDN` 组的选择。

## Android 上的分流与定制

- [切换内核](https://yumebox.yumeyuka.moe/guide/kernel)。在应用内选择 Mihomo、Concord、clash-rs 或 meow-rs，无需重装。
- [只让选中的应用使用 VPN](https://yumebox.yumeyuka.moe/guide/access-control)，也可以[让 VPN 在连上家里的 Wi-Fi 时停用，离开后自动恢复](https://yumebox.yumeyuka.moe/guide/wifi-automation)。
- 用 [YAML 或 JavaScript 覆写](https://yumebox.yumeyuka.moe/override/overview)单独保存分流规则，更新订阅后仍然生效。

## 项目

**源码**　[Android](../android/) · [桌面端](../desktop/) · [官网](../website/) · [从源码构建](https://yumebox.yumeyuka.moe/guide/build)

[贡献指南](../CONTRIBUTING.md) · [反馈问题](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe) · [隐私政策](../PRIVACY_POLICY.md) · [使用统计](https://analytics.yumebox.yumeyuka.moe/)

[AGPL-3.0](../LICENSE) · [第三方项目与许可](ThirdParty.md)
