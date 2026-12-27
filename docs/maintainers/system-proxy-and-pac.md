# 各平台系统代理和 PAC 实现对照

YumeBox 桌面端采用各系统的代理设置接口，PAC 由本机 HTTP 服务提供。现有实现值得保留的是系统设置快照、写入后校验和恢复。和几个同类客户端相比，优先需要核对的是实际代理端口、手动与 PAC 的局域网绕过差异、网络切换后的状态，以及 PAC 中直连回退的含义。

这里将「clashnuyu」按 **Clash Nyanpasu** 核对，同时比较 Clash Party、Clash Verge Rev、v2rayN。外部项目以下方固定提交为准。YumeBox 以 `Moe` 的 `ab0d870b` 及当时工作区相关源码为准。验证方式是源码对照和独立执行 YumeBox 默认 PAC，没有在系统上写入代理设置。

## 先区分代理入口、PAC 地址和控制器

| 对象 | 谁使用 | YumeBox 示例 |
| --- | --- | --- |
| 流量代理入口 | 使用代理的应用 | `127.0.0.1:<mixed-port>`，接受 HTTP 代理或 SOCKS5 请求。 |
| PAC 地址 | 操作系统或应用的代理解析器 | `http://127.0.0.1:<临时端口>/proxy.pac`，下载并执行 `FindProxyForURL`，脚本返回代理地址或 `DIRECT`。 |
| 内核控制器 | YumeBox 或其他面板 | `external-controller`、Unix socket 或 Windows 命名管道，供管理、取状态和切换节点使用。 |
| TUN / 透明代理 | 操作系统路由、虚拟网卡或防火墙 | 接管符合条件的流量，独立于应用是否支持系统代理或 PAC。 |

桌面控制器客户端明确设置 `Transport.Proxy = nil`。此前连接软路由 `192.168.3.1:9090` 的失败发生在控制器 TCP 层。路由器启动参数覆盖了 YAML 中的 HTTP 控制器地址。浏览器通过系统代理访问同一个地址则会走其自己的代理决策。两条路径可以分别验证。参见 [控制器传输](../../desktop/internal/infra/controller/client.go)、[OpenWrt 控制器覆写记录](runtime-overrides.md)。

## 调研时的 YumeBox 各平台实现

| 平台 | 手动代理 | PAC / 自动配置 |
| --- | --- | --- |
| Windows | 当前用户 WinINet 的 LAN 配置。用 `InternetQueryOptionW`、`InternetSetOptionW`，写代理服务器、分号分隔的绕过表及手动标志。写完通知 `SETTINGS_CHANGED` 和 `REFRESH`。 | 同一 WinINet 接口写 `AUTOCONFIG_URL` 与 `DIRECT + AUTO_PROXY_URL` 标志。当前没有枚举 RAS 拨号或 VPN 连接，也没有设置 WinHTTP。 |
| macOS | 调用随包签名的 Swift 工具。通过 `SCDynamicStore` 取主网络服务，先查 IPv4 再查 IPv6。按服务 ID 用 `SCPreferencesCreateWithAuthorization` 写 HTTP、HTTPS、SOCKS、绕过列表，最后提交并应用。 | 同一个工具把活动服务设为 PAC URL，清除该次快照管理的手动代理键并关闭自动发现。正常关闭按原服务 ID 恢复。现有代码在应用时选择服务，未找到网络漫游时自动重绑新服务的路径。 |
| Linux GNOME / Unity / Cinnamon | `gsettings` 写 `org.gnome.system.proxy` 的 HTTP、HTTPS、SOCKS host/port、`ignore-hosts` 和 `mode=manual`。 | `autoconfig-url` 和 `mode=auto`。由桌面和应用读取对应设置。 |
| Linux KDE / Plasma | `kwriteconfig5/6` 写 `kioslaverc` 的 `Proxy Settings`。手动 `ProxyType=1`，设置 `httpProxy`、`httpsProxy`、`socksProxy` 和 `NoProxyFor`。 | `ProxyType=2`、`Proxy Config Script`。能找到 `dbus-send` 时发 KIO 重读信号。 |
| 其他 Linux 桌面 / CLI | 无匹配的自动设置后端时会报桌面环境不支持。需要各工具自行读取对应配置，例如终端进程自己的代理环境变量。 | 同左。 |
| Android | VPN 模式可调用 `VpnService.Builder.setHttpProxy(ProxyInfo.buildDirectProxy(...))`，使用 `127.0.0.1`、有效 `mixed-port`，其次 `port`，带 Android 的绕过列表。开启透传时跳过这项宿主注入。Android 把该设置作为 VPN 网络的代理提示。 | Android 官方说明 VPN API 不支持 PAC。Root Tun 和 eBPF 使用各自的流量接管路径。 |
| OpenWrt | 手动代理由客户端填路由器的入站地址。面板的 TUN、Redirect、TProxy 负责接管路由器或 LAN 流量。 | 当前服务没有给 LAN 客户端下发 PAC 的流程。 |
| 独立 Web | 控制已有内核的面板。 | 页面没有桌面系统代理或 PAC 安装接口。 |

YumeBox 相关源码 [Windows](../../desktop/internal/infra/platform/proxy_windows.go)、[macOS](../../desktop/internal/infra/platform/proxy_darwin.go)、[Swift 工具](../../desktop/packaging/darwin/Network.swift)、[Linux](../../desktop/internal/infra/platform/proxy_linux.go)、[Android VPN](../../android/runtime/service/src/runtime/service/session/VpnTunTransport.kt)、[OpenWrt init](../../openwrt/yumebox/files/yumebox.init)、[Web 入口](../../webpage/main.go)。系统资料 [微软 WinINet 每连接设置](https://learn.microsoft.com/en-us/windows/win32/wininet/setting-and-retrieving-internet-options)、[Apple 网络服务代理设置](https://support.apple.com/guide/mac-help/change-proxy-settings-on-mac-mchlp2591/mac)、[GNOME GSettings](https://wiki.gnome.org/DevGnomeOrg%282f%29Gnome3PortingGuide%282f%29ProxyConfiguration.html)、[KDE KIO](https://api.kde.org/kprotocolmanager.html)、[Android VPN 代理](https://developer.android.com/reference/android/net/VpnService.Builder#setHttpProxy(android.net.ProxyInfo))。

### YumeBox PAC 和恢复方式

- `Host.ApplyProxy` 先绑定 `127.0.0.1:0` 再把实际 URL 写入系统。脚本可编辑，`%mixed-port%` 替换为启动配置的混合端口。服务限制请求 Host、路径和方法，返回 PAC MIME 类型及 `Cache-Control: no-store`。PAC 监听随系统代理启停，和内核自身的生命周期有关联但不是同一个端口。 [本机 PAC 服务](../../desktop/internal/infra/platform/host.go)、[PAC 编辑及校验](../../desktop/internal/ui/network_options.go)。
- 系统代理目前要求能从 `127.0.0.1` 访问的有效 `mixed-port`。即使 YAML 开了独立 `port` 或 `socks-port`，桌面系统代理也不会尝试使用。单独监听指定 LAN 地址的混合端口会被拒绝作为本机系统代理入口。 [本机代理端口判断](../../desktop/internal/model/core.go)、[运行时启用](../../desktop/internal/features/core/coordinator.go)。
- 在写 OS 前保存旧值和拟写值到 `proxy-lease.json`，逐项写入后回读，失败回滚。停止时按系统设置是否仍归本次操作持有决定恢复，Windows 与 macOS 有合并恢复，尽量保留外部已修改的值。应用重启可以处理遗留记录。 [快照与恢复](../../desktop/internal/infra/platform/proxy.go)、[启动恢复](../../desktop/internal/ui/workspace.go)。

## 同类客户端的做法

| 项目和核对版本 | 向系统写代理 | PAC、回退与关闭 |
| --- | --- | --- |
| **Clash Party** `3bb71524` | Windows / Linux 使用 `sysproxy-rs-opti`。Windows 路径写 WinINet 的 LAN 和可枚举 RAS 连接。Linux 使用 KDE KConfig 或 GNOME GSettings，部分环境也同步 dconf。macOS 由 LaunchDaemon helper，通过 Unix socket 接收请求，再用 `networksetup` 设置多个网络服务。 | 启动内嵌 HTTP PAC 服务，向 OS 注册 `/pac` URL。开了混合端口时，HTTP 和 SOCKS 取同一个端口。混合端口关闭时根据独立 `port`、`socks-port` 渲染 PAC，手动模式需要 HTTP 入口。自带脚本可回退直连。仅保留内核的轻量退出路径会尝试把 PAC 切为手动代理。 |
| **Clash Nyanpasu** `a8034010` | 固定依赖自己 fork 的 `sysproxy-rs`。Windows 用 WinINet LAN，macOS 用 `networksetup`，Linux 用 KDE / GNOME 分支。 | 当前源码路径接收 PAC URL。应用下载、限制大小、核对 UTF-8 和入口函数，缓存供查看。系统使用原 URL 自行取脚本。失败或平台不支持时，尝试使用有效的手动入口并上报实际降级状态。状态机串行化这些切换。 |
| **Clash Verge Rev** `65ec8cde` | Windows 用本项目 fork 的 WinINet 实现处理 LAN 和 RAS。macOS 使用 SystemConfiguration 及 `networksetup` 路径和授权处理。Linux 使用 KDE / GNOME 配置，也有 dconf 同步。 | 内嵌 HTTP 的 `/commands/pac` 填入配置中的混合端口。手动与 PAC 互切时先关闭另一种，写失败按进度补偿。可选代理守卫会检查或重新设置当前目标，停用流程会等待守卫退出。 |
| **v2rayN** `78a52fa2` | Windows 优先用 WinINet 按 LAN 和 RAS 连接设置，异常时写当前用户注册表作兜底，支持多协议代理字符串。macOS 用 `networksetup` 遍历网络服务，Linux 用 GNOME / KDE 脚本。 | 此提交的系统 PAC 分支仅在 Windows 走。启动环回服务，按端口填充 `pac.txt`，向系统写带时间戳的 `/pac?t=...` URL。支持强制清除或保持现有设置。 |

- Clash Party 源码 [代理开关](https://github.com/mihomo-party-org/clash-party/blob/3bb71524d8d8ec8bde10fb3166780fe6efbab386/src/main/sys/sysproxy.ts)、[PAC 服务](https://github.com/mihomo-party-org/clash-party/blob/3bb71524d8d8ec8bde10fb3166780fe6efbab386/src/main/resolve/server.ts)、[端口解析](https://github.com/mihomo-party-org/clash-party/blob/3bb71524d8d8ec8bde10fb3166780fe6efbab386/src/main/utils/localProxyPorts.ts)、[维护中的 Windows 后端](https://github.com/mihomo-party-org/sysproxy-rs-opti/blob/0e242650d7b4c568ab1b91cb319e0b44b2a445bd/src/windows.rs)、[Linux 后端](https://github.com/mihomo-party-org/sysproxy-rs-opti/blob/0e242650d7b4c568ab1b91cb319e0b44b2a445bd/src/linux.rs)、[macOS helper](https://github.com/mihomo-party-org/mihomo-party-helper/blob/10ab2a1f02644d124ab29b6105daf59ea47c6b37/main.go)。Party 的构建脚本按发布资产取后端，因此后两个仓库是另外核对的源码快照。 [打包依赖](https://github.com/mihomo-party-org/clash-party/blob/3bb71524d8d8ec8bde10fb3166780fe6efbab386/scripts/prepare.mjs)。
- Clash Nyanpasu 源码 [PAC 下载和安装](https://github.com/libnyanpasu/clash-nyanpasu/blob/a80340105b461af118239ec25386aec79dfdc0f0/backend/nyanpasu-os/src/pac.rs)、[切换与回退](https://github.com/libnyanpasu/clash-nyanpasu/blob/a80340105b461af118239ec25386aec79dfdc0f0/backend/nyanpasu-core/src/client/system_proxy/actor.rs)、[固定的平台后端](https://github.com/libnyanpasu/sysproxy-rs/tree/355d9c98e20f894e75f13049d0031d3794e9a74a/src)。
- Clash Verge Rev 源码 [代理与守卫](https://github.com/clash-verge-rev/clash-verge-rev/blob/65ec8cdea56d4c609493d3566d8ac7885315f9d8/src-tauri/src/core/sysopt.rs)、[PAC 服务](https://github.com/clash-verge-rev/clash-verge-rev/blob/65ec8cdea56d4c609493d3566d8ac7885315f9d8/src-tauri/src/utils/server.rs)、[固定的平台后端](https://github.com/clash-verge-rev/sysproxy-rs/tree/995ad8130bc6b9c5afb6ee46196dc60111baae76/src)。
- v2rayN 源码 [平台分支与 PAC URL](https://github.com/2dust/v2rayN/blob/78a52fa24dd3baab1af822a341eb3047ee13d792/v2rayN/ServiceLib/Handler/SysProxy/SysProxyHandler.cs)、[系统设置实现](https://github.com/2dust/v2rayN/tree/78a52fa24dd3baab1af822a341eb3047ee13d792/v2rayN/ServiceLib/Handler/SysProxy)、[PAC 服务](https://github.com/2dust/v2rayN/blob/78a52fa24dd3baab1af822a341eb3047ee13d792/v2rayN/ServiceLib/Manager/PacManager.cs)。

Windows 上，所查 Party 和 Verge 的 PAC 后端还会设置自动发现标志。YumeBox 和 v2rayN 的 PAC 写入仅设置显式 URL 所需模式与 direct 标志。这里的 WinINet direct 标志和脚本返回列表末尾的 `DIRECT` 分属系统模式与每次请求的解析结果。 [微软的连接标志](https://learn.microsoft.com/en-us/windows/win32/api/wininet/ns-wininet-internet_per_conn_optiona)、[Party Windows 后端](https://github.com/mihomo-party-org/sysproxy-rs-opti/blob/0e242650d7b4c568ab1b91cb319e0b44b2a445bd/src/windows.rs)、[Verge Windows 后端](https://github.com/clash-verge-rev/sysproxy-rs/blob/995ad8130bc6b9c5afb6ee46196dc60111baae76/src/windows.rs)、[YumeBox WinINet](../../desktop/internal/infra/platform/proxy_windows.go)、[v2rayN WinINet](https://github.com/2dust/v2rayN/blob/78a52fa24dd3baab1af822a341eb3047ee13d792/v2rayN/ServiceLib/Handler/SysProxy/ProxySettingWindows.cs)。

## 结合 YumeBox 的差异和改进顺序

1. **统一从有效配置解析本机入口。** 参考 Party 的分协议端口选择。优先使用可达的 `mixed-port`，其次分别读取有效的 `port` 和 `socks-port`。手动代理要求可用的 HTTP 入口。PAC 只能加入相应协议可达的入口，两个协议都缺失时应报告不可用。保留已有自定义 `%mixed-port%` 脚本及混合端口工作流，新增独立端口语义时明确处理旧占位符。读取编译后配置和实际监听，继续尊重 `bind-address`，无需为了启用系统代理强行写入端口或开放局域网监听。 [YumeBox 本地入口](../../desktop/internal/model/core.go)、[Party 端口解析](https://github.com/mihomo-party-org/clash-party/blob/3bb71524d8d8ec8bde10fb3166780fe6efbab386/src/main/utils/localProxyPorts.ts)。
2. **让内置 PAC 的局域网绕过与手动模式有明确对应。** 现有手动默认绕过 RFC1918 网段，内置 PAC 只显式直连环回和简单主机名。把实际脚本拿到 Node 中执行，`localhost`、`router`、`127.0.0.1`、`::1` 返回 `DIRECT`，`192.168.3.1`、`10.1.2.3`、`router.local` 都返回先尝试代理的列表。这里测的是脚本返回值，浏览器还可能应用自己的隐式直连规则。内置 PAC 可复用一套可解释的局域网规则。自定义脚本应继续由用户控制，避免注入未声明的匹配逻辑。 [当前两种默认值](../../desktop/internal/model/network.go)、[Chromium 的隐式绕过与 PAC](https://chromium.googlesource.com/chromium/src/+/HEAD/net/docs/proxy.md#implicit-bypass-rules)。
3. **把脚本内回退与安装失败区分清楚。** 当前内置 PAC 返回 HTTP、SOCKS5、`DIRECT` 的候选列表。浏览器遇到符合条件的代理连接失败时可能走到直连，具体行为取决于客户端。PAC 服务失效或系统拒绝保存 URL 是另一种问题。保留 YumeBox 先起服务再写 OS、失败回滚的机制。若支持切手动作为降级，应以可用入口和明确状态为准，避免把应用仍在走旧 PAC 显示成正常。也可明确展示是否允许代理故障后回退直连。 [YumeBox 默认 PAC](../../desktop/internal/model/network.go)、[Chromium 代理回退](https://chromium.googlesource.com/chromium/src/+/HEAD/net/docs/proxy.md#evaluating-proxy-lists_proxy-fallback)、[Nyanpasu 降级状态](https://github.com/libnyanpasu/clash-nyanpasu/blob/a80340105b461af118239ec25386aec79dfdc0f0/backend/nyanpasu-core/src/client/system_proxy/actor.rs)。
4. **保留平台边界，按复现补兼容。** Windows 如需覆盖拨号或特定 VPN，按连接做快照、应用和恢复。明确 PAC URL 与 WPAD 是两个设置。macOS 优先验证从 Wi-Fi 切到有线后的主服务切换，再考虑随服务迁移，保持按原服务 ID 恢复。Linux 优先用 GNOME 和 Plasma 上的支持系统代理应用验证实际读到的设置，再决定是否补跨工具包同步。桌面关闭代理时继续按现有快照判断所有权。 [WinINet 连接项](https://learn.microsoft.com/en-us/windows/win32/api/wininet/ns-wininet-internet_per_conn_optiona)、[macOS 主服务读取及写入](../../desktop/packaging/darwin/Network.swift)、[Linux 后端](../../desktop/internal/infra/platform/proxy_linux.go)、[恢复实现](../../desktop/internal/infra/platform/proxy.go)。

优先验证组合包括混合端口开启、仅 HTTP、仅 SOCKS、两个独立端口、没有入口、监听仅绑定 LAN、切换手动/PAC、退出恢复、应用崩溃后的重启恢复、浏览器打开路由器局域网地址。Windows RAS、macOS 网络切换、GNOME 和 Plasma 上真实客户端读取代理设置需要对应系统测试。

## 重构后的行为

- 桌面从最终配置解析混合、HTTP 和 SOCKS 入站。混合端口可用时仍优先使用它，关掉混合端口后分别使用有效的 `port` 和 `socks-port`。手动需要 HTTP，PAC 可使用其中任一协议。启用系统代理前会确认内核实际打开了对应的本地端口。单独运行内核或 TUN 时，独立 HTTP/SOCKS 端口不可用也能保持内核运行。 [配置编译](../../desktop/internal/infra/config/compiler.go)、[入站验证](../../desktop/internal/infra/controller/proxy_ports.go)。
- 内置 PAC 直连环回、私有 IPv4、简单主机名和 `.local`，按可用端口生成代理候选，保留原有的直连回退。自定义脚本支持 `%http-port%`、`%socks-port%` 和 `%proxy-chain%`，旧的 `%mixed-port%` 在明确的 HTTP / SOCKS 指令中按协议转换。使用独立入站时，无法判断协议的旧占位符会提示改用对应的协议占位符，脚本引用缺失的端口也会报错。 [默认 PAC](../../desktop/internal/model/network.go)、[脚本渲染](../../desktop/internal/infra/platform/pac.go)。
- Windows 用每连接设置为 LAN 和可枚举的 RAS 连接分别保存与恢复。某个连接读写失败时，继续恢复其余可确认归属的连接，并保留恢复记录供重试。macOS 在活动网络服务上填写对应的 HTTP/SOCKS 端口，GNOME 和 Plasma 同样按协议写入。操作新服务前先解析目标，找不到目标时不撤销原来的代理快照。 [Windows WinINet](../../desktop/internal/infra/platform/proxy_windows.go)、[macOS](../../desktop/internal/infra/platform/proxy_darwin.go)、[Linux](../../desktop/internal/infra/platform/proxy_linux.go)、[快照顺序](../../desktop/internal/infra/platform/proxy.go)。
- Android VPN 系统代理继续使用 HTTP 提示，明确绑定在局域网地址的入站不会作为本机环回代理。绕过列表中的 `172.2*` 收紧为 `172.20.*` 到 `172.29.*`，其他现有条目继续生效。 [Android 配置投影](../../android/runtime/service/src/runtime/service/session/RuntimeSpec.kt)、[VPN 代理绕过](../../android/runtime/service/src/runtime/service/session/VpnTunTransport.kt)。
