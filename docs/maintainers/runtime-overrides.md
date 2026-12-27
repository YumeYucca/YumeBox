# YumeBox 运行配置覆写字段清单

核对范围为桌面端、OpenWrt、Android，以及独立 Web 面板。基线提交为 `34ef7cb5`，同时记录核对时工作区中已经改变的桌面覆写引擎、Android 空覆写链和 Web 入口。以下字段使用 YAML 路径表示，内核结构体和宿主参数单独注明。

软路由 9090 的实测结果是启动参数覆盖了 YAML。原始配置和路由器生成的 `/var/run/yumebox/config.yaml` 都保留了 `external-controller: 0.0.0.0:9090` 和密钥字段。procd 启动时固定传入 `-ext-ctl 127.0.0.1:0`，Mihomo 解析 YAML 后用该参数覆盖控制器地址。路由器上没有 TCP 9090 监听，LuCI 通过 `/var/run/yumebox/api.sock` 仍可访问内核。

## 生效顺序

| 端 | 从原配置到实际运行 |
| --- | --- |
| 桌面 | 配置解码 → 全局默认 YAML → 已开启的网络字段覆写 → 本地 IPC 启动参数 → 控制器运行时操作。 |
| OpenWrt | 活动配置 → 默认 YAML → UCI 网络字段 → 透明代理监听器与标记 → 固定控制器启动参数 → LuCI 控制器运行时操作。 |
| Android | 已绑定并启用的 YAML / JS 按顺序执行 → Provider 路径准备 → 按 VPN、Root Tun、eBPF 或预览模式应用宿主参数 → 控制器运行时操作。 |
| 独立 Web | 连接现有控制器后操作运行时。`34ef7cb5` 另有手动合并源 YAML 并提交给控制器的入口，核对时的工作区已移除该入口。 |

## 桌面端

默认覆写保存为 `Settings.DefaultOverride`，面向本机配置。工作区桌面编译路径将它以 YAML 交给随应用打包的覆写工具，`34ef7cb5` 使用 Go 覆写引擎。保存后启动或重载时使用合并结果。空白覆写原样交给下一阶段。没有活动配置而启动待机内核时，桌面生成 `mode: direct` 并跳过已保存的默认覆写和网络覆写。

### 写入运行 YAML 的字段

| 字段 | 触发条件与取值 |
| --- | --- |
| `mixed-port` | 开启「覆写混合端口」，使用桌面设置值。 |
| `allow-lan` | 开启「覆写局域网访问」，使用桌面开关值。 |
| `mode` | 开启「覆写路由模式」且有已保存模式，使用 `rule`、`global` 或 `direct`。 |
| `tun.enable` | 开启「覆写 TUN 开关」，由桌面网络模式是否包含 TUN 决定。用户主动切换 TUN 时也会建立这项覆写。 |
| `ipv6` | 开启「覆写 TUN 参数」且有效 TUN 已启用，使用桌面 IPv6 开关。 |
| `tun.stack` | 同上，使用桌面协议栈。 |
| `tun.auto-route` | 同上，使用桌面自动路由值。 |
| `tun.auto-detect-interface` | 同上，使用桌面自动检测出口网卡值。 |
| `tun.strict-route` | 同上，使用桌面严格路由值。 |
| `tun.auto-redirect` | 同上且系统为 Linux，取「自动路由且自动重定向」。 |
| `tun.device` | 同上且桌面网卡名称非空。 |
| `tun.mtu` | 同上且桌面 MTU 非零。 |
| `tun.dns-hijack` | 同上且设置解析出非空列表。 |
| `tun.route-exclude-address` | 同上且设置解析出非空列表。 |

### 启动及控制器

| 字段或状态 | 实际处理 |
| --- | --- |
| `external-controller-pipe` | Windows 启动时追加 `-ext-ctl-pipe`，使用桌面分配的私有命名管道。 |
| `external-controller-unix` | Linux/macOS 启动时追加 `-ext-ctl-unix`，使用桌面分配的 socket。配置中只要上述任一 IPC 字段非空，启动前校验会报错。 |
| `external-controller`、`external-controller-tls`、`external-controller-cors`、`external-controller-routing-mark`、`secret`、`tls`、`external-doh-server`、`external-ui`、`external-ui-url`、`external-ui-name` | 取编译后 YAML。Desktop 不集中注入这些值。启动器清除继承的 `CLASH_OVERRIDE_*`，设定 `CLASH_HOME_DIR`、清空 `CLASH_CONFIG_STRING`，用 `-f -` 从 stdin 交付配置。启动设置变化时走重启，避免用热重载假装重绑监听。 |
| `proxy-providers.<名称>.path`、`rule-providers.<名称>.path` | 在隔离的运行目录解析并准备文件，桌面宿主不回写该 YAML 键。非 WireGuard 的 `proxies[].private-key` 与 `ca`、`certificate`，以及 `proxy-providers.<名称>.payload[]` 内对应字段，遇到受限的本地文件引用会校验失败。 |
| 系统代理 | 操作系统代理地址、端口、绕过列表及 PAC 由桌面独立管理。手动代理需要可用的本地混合端口。它本身不写 `port`、`socks-port` 或 `bind-address`。 |
| 桌面「控制其他 Mihomo 实例」 | 地址和密钥只用于客户端登录。连接软路由时，该设置不会开启软路由或桌面的服务端监听。 |
| `profile.store-selected` | 读取它决定是否跳过应用侧的组选择恢复。恢复通过运行时 API 选中历史节点，原 YAML 的 `proxy-groups` 不重写。 |

相关实现见 [固定字段](../../desktop/internal/infra/config/runtime.go)、[编译顺序](../../desktop/internal/infra/config/compiler.go)、[启动环境](../../desktop/internal/infra/kernel/driver.go)、[IPC](../../desktop/internal/infra/process/)、[热重载](../../desktop/internal/features/core/coordinator.go) 和 [Provider](../../desktop/internal/infra/config/providers.go)。

## OpenWrt

默认 YAML 来自 `/etc/yumebox/default-override.yaml`，对活动配置先执行。随后 UCI 中显式选择的值覆盖结果。网络项为继承态、透明代理关闭且默认 YAML 为空时，服务可以原样复制配置生成运行文件，但控制器 CLI 参数仍会生效。

### 写入运行 YAML 的字段

| UCI 项 | YAML 字段 | 写入条件 |
| --- | --- | --- |
| `mixed_port` | `mixed-port` | 非空。 |
| `http_port` | `port` | 非空。 |
| `socks_port` | `socks-port` | 非空。 |
| `redir_port` | `redir-port` | 非空且 TCP 使用 Redirect。透明代理阶段可能再把它移入 `listeners`。 |
| `tproxy_port` | `tproxy-port` | 非空且 TCP 或 UDP 使用 TProxy。透明代理阶段可能再把它移入 `listeners`。 |
| `allow_lan` | `allow-lan` | `1` / `0` 明确启用或禁用手动代理的局域网访问。`auto` 继承。 |
| `bind_address` | `bind-address` | 非空。 |
| `tun_enabled` | `tun.enable` | `1` / `0` 写入布尔值。`auto` 继承。开启面板透明代理时强制写 `false`，也覆盖来自原配置或默认 YAML 的 `true`。 |
| `tun_stack` | `tun.stack` | 有效 TUN 启用且协议栈不是 `auto`。 |
| `tun_device` | `tun.device` | 有效 TUN 启用且非空。 |
| `tun_mtu` | `tun.mtu` | 有效 TUN 启用且非空，限制 1280–9000。 |
| `tun_auto_route` | `tun.auto-route` | 有效 TUN 启用且不是 `auto`。 |
| `tun_auto_redirect` | `tun.auto-redirect` | 有效 TUN 启用且不是 `auto`。 |
| `tun_auto_detect` | `tun.auto-detect-interface` | 有效 TUN 启用且不是 `auto`。 |
| `tun_strict_route` | `tun.strict-route` | 有效 TUN 启用且不是 `auto`。 |
| `tun_dns_hijack` | `tun.dns-hijack` | 有效 TUN 启用且非空，逗号分隔。 |
| `tun_route_exclude` | `tun.route-exclude-address` | 有效 TUN 启用且非空，逗号分隔。 |
| `tun_include_interface` | `tun.include-interface` | 有效 TUN 启用且非空，逗号分隔。字面量 `[]` 显式清空。 |
| `tun_exclude_interface` | `tun.exclude-interface` | 有效 TUN 启用且非空，逗号分隔。字面量 `[]` 显式清空。 |

### 自动改动及启动参数

| 字段或状态 | 实际处理 |
| --- | --- |
| `routing-mark` | 开启面板透明代理且接管路由器本机时，原值为零或缺失则写入 `22850`。已有非零值继承，冲突标记 `22851` 会报错。 |
| `redir-port`、`tproxy-port` | 对已启用的透明协议，确认端口后删除对应顶层端口字段，改由兼容的具名监听器承担。 |
| `listeners[].name`、`listeners[].type`、`listeners[].listen`、`listeners[].port`、`listeners[].udp` | 找不到可复用的监听器时追加 `yumebox-redir` 或 `yumebox-tproxy`。`type` 为 `redir` 或 `tproxy`、`listen` 为 `::`、`port` 取有效端口。TProxy 的 `udp` 根据 UDP 模式设置。 |
| `external-controller` | 启动固定传 `-ext-ctl 127.0.0.1:0`，在内核内存中盖过 YAML 值。这是软路由直连 9090 失败的入口。 |
| `external-controller-unix` | 启动固定传 `-ext-ctl-unix /var/run/yumebox/api.sock`，由 LuCI 桥接。 |
| `external-controller-tls`、`external-controller-pipe`、`secret`、`external-controller-cors`、`external-controller-routing-mark`、`external-ui*` | 服务脚本没有对应的固定启动覆写。它会传入上述两个控制器参数，其他值由运行 YAML 和实际内核处理。 |
| `proxy_enabled`、`tcp_mode`、`udp_mode`、`router_proxy`、`lan_proxy`、`ipv6_proxy` | 这些 UCI 项选择协议、设备范围及地址族，生成独立路由文件和 nftables / 策略路由。`ipv6_proxy=auto` 读取 YAML 的 `ipv6` 决定接管范围。它不改写 YAML 的 `ipv6`。 |
| 旧版 `tun_route` | 网络版本迁移在旧配置已启用 TUN 时可能写入 `tun_auto_route`、`tun_auto_redirect`、`tun_auto_detect`、`tun_include_interface`、`tun_exclude_interface`。这些 UCI 值随后按上表生效。 |

相关实现见 [服务脚本中的 stage_network、prepare_inbounds 和 register_instance](../../openwrt/yumebox/files/yumebox.init)、[透明代理脚本](../../openwrt/yumebox/files/transparent.sh) 和 [LuCI 桥接](../../openwrt/luci-app-yumebox/root/usr/share/ucode/luci/template/yumebox/api.ut)。

## Android

每份配置只执行显式绑定并启用的覆写，按绑定顺序应用。YAML 可以写任意字段，JS 可以返回修改后的完整文档。工作区的空覆写链保持源 YAML，但运行模式仍可能接管控制器和 TUN。「禁用所有覆写」开启后还跳过覆写链、Provider 预取及启动路径准备、Root 托管 TUN 参数与 APP 注入的 VPN DNS 和系统 HTTP 代理。Android VPN 仍要接入系统网卡，实际生效字段见下表。

### 默认自动处理的配置字段

这里按新安装的默认内核 Mihomo Alpha、未绑 YAML 或 JS、未开启「禁用所有覆写」统计。默认运行模式为 VPN Service，控制通道为 IPC 优先，DNS 劫持和 Root 托管 TUN 默认关闭。VPN 网卡、文件描述符、接口地址、MTU、系统路由、按应用接管和系统代理提示都属于宿主控制，不计入这张字段表。

| 字段 | 默认 VPN 启动时做什么 | 何时有不同结果 |
| --- | --- | --- |
| `proxy-providers.<名称>.path`、`rule-providers.<名称>.path` | 配置含 Provider 时，启动准备会把既有路径绑定到当前配置的 Provider 目录。非内联 Provider 有 URL 且无路径时，补按 URL 计算的本地路径。写入交给内核的副本。 | 开启「禁用所有覆写」时跳过这一步。 |
| `external-controller-unix` | 内核解析 YAML 后，以 YumeBox 为当前会话分配的私有 `clash.sock` 取代配置值，缺省时也会补上。 | 开启「禁用所有覆写」时优先使用配置已有的 Unix 地址，缺省才补私有 socket。 |
| `external-controller-tls`、`external-controller-pipe` | 适配器清空这两个字段在内核中的值。 | 开启「禁用所有覆写」时保留原配置。 |
| `external-controller` | 适配器接管设置过程。有显式 HTTP 地址就用回该地址，没有地址时默认 VPN 不新增监听。 | 常规 Root Tun / eBPF 没有配置地址时会准备随机回环 HTTP 备用端口。VPN 改选 HTTP 控制通道时也会这样处理。开启「禁用所有覆写」时以 YAML 为准。 |
| `secret` | 取配置值。默认 VPN IPC 优先且缺少 HTTP 地址时不会生成新密钥。 | 生成上述 HTTP 备用监听时，同时生成随机密钥。开启「禁用所有覆写」时以 YAML 为准。 |
| `tun.dns-hijack` | 默认 VPN 在读取 YAML 之前移除 Mihomo 的通配 DNS 劫持默认值，配置显式写的劫持列表仍会被读取。 | 打开 Android 的 DNS 劫持开关且配置 `dns.enable: true` 时，宿主传入 `--dns`，可替换原列表。透传会跳过 `--dns`，VPN 解析仍会移除缺省的通配值。 |

这条路径没有内置 YAML 补丁给 `sniffer.enable`、`dns.enable`、`dns.enhanced-mode`、`dns.nameserver`、`dns.fake-ip-range`、`global-ua`、`geox-url`、`rules` 或 `proxy-groups` 赋值。资源预取与解包只影响文件可用性。内置覆写包、预览隔离、用户开启的 Root 托管 TUN 和切换后的内核适配器另见下文。

相关实现见 [实际偏好默认值](../../android/data/src/data/store/NetworkSettingsStore.kt)、[默认内核](../../android/kernel/channels.json)、[编译请求](../../android/runtime/service/src/runtime/service/session/CompiledConfigPipeline.kt)、[启动 YAML 准备](../../android/runtime/service/src/runtime/service/session/RuntimeSpec.kt)、[控制器启动计划](../../android/runtime/service/src/runtime/service/core/CoreProcess.kt)、[Mihomo 控制器适配](../../android/kernel/adapters/mihomo/native/run.go)、[Mihomo DNS 劫持默认值处理](../../android/kernel/adapters/mihomo/native/config.go) 和 [VPN 劫持开关](../../android/runtime/service/src/runtime/service/session/VpnTunTransport.kt)。

### 内置覆写包

这些包只有绑定并启用后才会写对应字段。

| 内置项 | 写入字段 |
| --- | --- |
| 添加直连规则 | `rules-start`，即在 `rules` 前插入条目。 |
| 防止 DNS 泄漏 JS | `rule-providers.prevent_dns_leak`（`type`、`interval`、`behavior`、`format`、`url`）、`rules`、`dns.enhanced-mode`（`fake-ip`）。找不到适用的 `MATCH` 时可能不添加规则。 |
| 布丁狗 | `rules`、`rule-providers.<名称>`（`behavior`、`format`、`interval`、`path`、`type`、`url`）、`proxy-groups[]`（`exclude-filter`、`filter`、`icon`、`include-all`、`interval`、`name`、`proxies`、`type`）。 |
| ACL4SSR Online Full | `rules`、`rule-providers.<名称>`（`behavior`、`format`、`interval`、`path`、`type`、`url`）、`proxy-groups[]`（`exclude-filter`、`filter`、`icon`、`include-all`、`interval`、`name`、`proxies`、`tolerance`、`type`）。 |

### 启动前的宿主准备

- 常规运行且存在 Provider 时，工作区覆写库将 `proxy-providers.<名称>.path`、`rule-providers.<名称>.path` 绑定到配置的 Provider 目录。内联 Provider 无需文件路径。带 URL 的 Provider 缺少路径时生成路径，路径越界会报错。首次导入时的下载和资源解包属于缓存准备。
- 通用预览 YAML 把 `port`、`socks-port`、`mixed-port`、`redir-port`、`tproxy-port` 置零，将 `external-controller`、`external-controller-tls`、`external-ui` 置空，清空 `listeners`，把 `tun` 换成 `{enable: false}`。同时移除 `external-controller-unix`、`external-controller-ipc`、`external-controller-pipe`、`external-ui-url`、`ntp`、`geo-auto-update`、`dns.listen`。该文档只供预览进程加载。
- 正常控制计划预留本地 `clash.sock`。具备兼容 ABI 时，有显式 HTTP 地址则传用配置地址和密钥。没有显式地址时，Root 守护或指定 HTTP 控制可获得随机回环端口和随机密钥。透传模式不注入 HTTP 地址和密钥，并优先使用对应内核支持的配置内 IPC 路径。
- Root Tun 只有打开「托管 TUN」且未开启透传时才传 `--managed-tun`。传入的全部字段见下表。适配器先载入这些默认值，再读 YAML，最后确保 `tun.enable = true`。已启用的具名 TUN 与托管 TUN 冲突会报错。

| Root 托管 TUN 字段 | 来源 |
| --- | --- |
| `tun.enable` | 托管模式最终强制为 `true`。 |
| `tun.device`、`tun.mtu`、`tun.stack` | 网卡名称、MTU、协议栈设置作为初始值。 |
| `tun.inet4-address`、`tun.inet6-address` | IPv4 默认 `172.19.0.1/30`。IPv6 设置开启时提供 `fdfe:dcba:9876::1/126`。 |
| `tun.auto-route`、`tun.auto-redirect`、`tun.auto-detect-interface`、`tun.strict-route` | 初始值来自路由设置和 `TunConfig` 默认值。 |
| `tun.include-uid`、`tun.exclude-uid`、`tun.exclude-uid-range`、`tun.include-android-user` | 应用访问控制和 Android 用户设置，`exclude-uid-range` 默认包含 `0:9999`。 |
| `tun.route-exclude-address` | 应用设置中的排除 CIDR。 |
| `tun.dns-hijack`、`tun.dns-mode` | 托管参数拒绝这两个键。配置自身已启用 TUN 且未给出 `dns-hijack` 时，Mihomo 适配器可以恢复内核原有默认值。宿主创建的 TUN 会设内部 `NoGatewayDNSHijack=true`，避免额外隐式劫持。 |

### 内核适配器内生效的字段

| 适配器及模式 | 字段与动作 |
| --- | --- |
| Mihomo 常规 VPN / Root Tun / eBPF | 先清空内存中 `external-controller`、`external-controller-tls`、`external-controller-pipe`、`external-controller-unix`，再按启动参数填回私有 Unix socket 和可选 HTTP 控制器。仅当宿主传了 HTTP 地址及非空密钥时替换 `secret`。透传时保留原控制器值，并在 `external-controller-unix` 缺省时补私有 socket。 |
| Mihomo VPN | 强制 `tun.enable=true`，设 `tun.device`、`tun.mtu=1500`、`tun.inet4-address`、`tun.inet6-address`，用系统 FD 设置 `tun.file-descriptor` 对应的内存值，关闭 `tun.auto-route`、`tun.auto-redirect`、`tun.auto-detect-interface`，设内部 `NoGatewayDNSHijack=true`。仅当宿主传了 `--dns` 且配置启用 DNS 时覆写 `tun.dns-hijack`。对 VPN/托管 TUN 解析会先移除内核默认劫持，再应用原 YAML。 |
| Mihomo eBPF / 非托管 Root Tun | 模式校验读取 `tun.enable` 与 `listeners[].type`。eBPF 需要原配置具名 `type: ebpf` 并拒绝启用中的 TUN。非托管 Root Tun 需要原配置顶层 TUN 或具名 TUN。 |
| Mihomo 预览 | 除通用隔离外，适配器将 `external-doh-server`、`dns.listen`、`ss-config`、`vmess-config` 置空，禁用 `tuic-server.enable`、`iptables.enable`、`ntp.enable`，清空 `tunnels`，并在内存里禁用普通端口及监听器。 |
| Clash-rs VPN | 写内存 TUN 的 `enable`、设备 FD（`device_id`）、IPv4 `gateway`、IPv6 `gateway_v6`、`mtu`，关闭 `auto-route`、`auto-detect-interface`。有宿主 DNS 劫持目标且 `dns.enable` 时更新 `dns-hijack`，否则保留原列表或用空默认避免隐式 `any:53`。常规模式按宿主改 `external-controller`、`external-controller-ipc`、`secret`，并在缺省且本地资源存在时补 `mmdb`、`geosite`、`asn-mmdb` 对应路径。透传优先使用原 IPC。 |
| Clash-rs 预览 | 额外关闭内存的 `external-ui`、`external-ui-url`、`tun.enable`、`port`、`socks-port`、`mixed-port`、`redir-port`、`tproxy-port`、`listeners`、`tunnels`、入站 Provider 和 `dns.listen`，保留宿主 IPC。 |
| Meow VPN | 常规模式从交付 YAML 移除 `external-controller`、`external-controller-tls`、`external-controller-unix`、`external-controller-pipe`，按宿主参数写回 Unix、可选 HTTP 和非空 `secret`。VPN 透传直接交付源文档。嵌入层仍会绑定系统 FD，强制 `tun.enable`、`tun.inet4-address`、`tun.inet6-address`、`tun.mtu=1500`、`tun.auto-route=false`。`tun.dns-hijack` 取决于 DNS 启用且宿主或原配置明确要求劫持。原 Unix 缺失时补宿主路径。 |
| Meow / Concord 预览 | 在通用预览基础上，适配器额外移除 `http-port`、`http_port`、`tunnels`、`inbound-providers` 等入口，并清理端口、`listeners`、`tun`、`ntp`、`geo-auto-update` 和 `dns.listen`。 |
| Concord VPN | 常规模式由宿主设置 `external-controller` 和 `secret`（宿主密钥优先，否则用配置中的密钥），并准备 `proxy-providers.<名称>.path`、`rule-providers.<名称>.path`。透传跳过这些宿主覆写。Unix socket 独立绑定。VPN 会传入系统 FD、IP、MTU 和可选 DNS，继承配置中的 `tun.dns-hijack`、`tun.udp-timeout`、`tun.disable-icmp-forwarding`、`tun.congestion-controller`，宿主 DNS 存在时优先。 |

VPN 系统层另外设置接口地址、MTU、路由、按应用放行/排除、绕过 VPN、计费标记。VPN DNS 劫持开启且配置允许时注册虚拟 DNS 地址并传入 `--dns`。VPN 系统代理可使用本地 `mixed-port`，其次 `port`，设置系统 HTTP 代理和排除列表。这些系统调用独立于修改 YAML。

相关实现见 [配置选择和 Root 参数](../../android/runtime/service/src/runtime/service/session/SessionRuntimeSpecFactory.kt)、[TunConfig](../../android/core-model/src/core/model/TunConfig.kt)、[控制器计划](../../android/runtime/service/src/runtime/service/core/CoreProcess.kt)、[VPN 系统层](../../android/runtime/service/src/runtime/service/session/VpnTunTransport.kt)、[Mihomo、Clash-rs、Meow、Concord 适配器](../../android/kernel/adapters/)、[嵌入内核补丁](../../android/kernel/patches/) 和 [内置覆写文件](../../android/data/assets/overrides/builtin/)。

## 独立 Web 和运行时控制

| 操作 | 生效对象 | 持久化 |
| --- | --- | --- |
| `PATCH /configs` | 桌面、OpenWrt 和 Web 的路由模式按钮写 `mode`，值为 `rule` / `global` / `direct`。 | 当场改内核。桌面本机也保存该值，重启是否覆写 YAML 仍由「覆写路由模式」决定。 |
| `PATCH /rules/disable` | 用规则索引设置禁用状态。桌面、OpenWrt、Web 和 Android 均有调用入口。 | 运行状态，原 YAML `rules` 保留。 |
| `PUT /proxies/<组>` | 请求体 `name` 改变代理组当前选择。 | 内核或应用可缓存选择。原 `proxy-groups` 保留。 |
| `PUT /providers/proxies/<名称>`、`PUT /providers/rules/<名称>`、`POST /configs/geo` | 刷新 Provider 内容或 Geo 数据。 | 更新缓存资源，配置声明保留。 |
| `PUT /configs?force=true` | 桌面本地热重载使用真实配置作为 `payload`。`34ef7cb5` 的独立 Web 可从用户提供的源 YAML 和浏览器保存的默认覆写合成完整 `payload`，手动提交当前控制器。 | 内核运行配置。远端自己的配置文件和启动参数仍决定下次启动。当前工作区的独立 Web 已无此编辑入口，OpenWrt 则通过 LuCI 保存和重启服务。 |

相关实现见 [Go 控制器客户端](../../desktop/internal/infra/controller/)、[Web/路由面板组装](../../desktop/pages/pages.go) 和 [Android 控制器客户端](../../android/runtime/transport/src/runtime/transport/CoreController.kt)。基线 Web 入口见 `git show 34ef7cb5:desktop/pages/overrides.go`。

## 用户提供的 YAML 覆写键

默认覆写与 Android 绑定的 YAML 覆写是开放映射，可以指定任意键。下面列出目前写有专门合并规则的全部字段。其余键走通用逻辑，最终能否生效由目标内核及启动层决定。JS 绑定也不受这张表限制。`-force` 强制替换。普通标量直接替换，已定义的映射字段可用 `-merge` 合并。列表支持 `-start` / `+字段`、`-end` / `字段+` 和相应的 `-merge`。`<字段>` 代表字面键。同名代理或组去重时保留最后一项。`rules` 追加时保留已有第一条 `MATCH` 及其后内容在追加段之后。

| 位置 | 有专门合并规则的字段 |
| --- | --- |
| 根级标量 | `port`、`socks-port`、`mixed-port`、`redir-port`、`allow-lan`、`bind-address`、`mode`、`log-level`、`ipv6`、`external-controller`、`external-controller-tls`、`external-doh-server`、`secret`、`unified-delay`、`geodata-mode`、`tcp-concurrent`、`find-process-mode`、`keep-alive-interval`、`keep-alive-idle`、`interface-name`、`routing-mark`、`geosite-matcher`、`global-client-fingerprint`、`geo-auto-update`、`geo-update-interval`。 |
| 根级列表、映射和对象 | `authentication`、`skip-auth-prefixes`、`lan-allowed-ips`、`lan-disallowed-ips`、`proxies`、`proxy-groups`、`rules`、`hosts`、`rule-providers`、`proxy-providers`、`sub-rules`、`dns`、`tun`、`sniffer`、`profile`、`external-controller-cors`、`geox-url`、`clash-for-android`。 |
| `dns` | `enable`、`cache-algorithm`、`prefer-h3`、`listen`、`ipv6`、`use-hosts`、`use-system-hosts`、`respect-rules`、`enhanced-mode`、`fake-ip-range`、`fake-ip-range6`、`fake-ip-filter-mode`、`fake-ip-ttl`、`ipv6-timeout`、`cache-max-size`、`direct-nameserver-follow-policy`、`nameserver`、`fallback`、`default-nameserver`、`proxy-server-nameserver`、`direct-nameserver`、`fake-ip-filter`、`nameserver-policy`、`proxy-server-nameserver-policy`、`fallback-filter`。 |
| `dns.fallback-filter` | `geoip`、`geoip-code`、`domain`、`ipcidr`、`geosite`。 |
| `tun` | `enable`、`stack`、`auto-route`、`auto-detect-interface`、`auto-redirect`、`mtu`、`gso`、`gso-max-size`、`strict-route`、`disable-icmp-forwarding`、`endpoint-independent-nat`、`dns-hijack`、`route-address`、`route-exclude-address`、`include-package`、`exclude-package`。例如 `tun.device` 仍可通过通用规则写入。 |
| `sniffer` | `enable`、`force-dns-mapping`、`parse-pure-ip`、`override-destination`、`force-domain`、`skip-domain`、`skip-src-address`、`skip-dst-address`、`sniff`。 |
| `sniffer.sniff` | `HTTP`、`TLS`、`QUIC` 三种协议对象。每种协议下都有 `ports` 和 `override-destination`。 |
| `external-controller-cors` | `allow-origins`、`allow-private-network`。 |
| `profile` | `store-selected`、`store-fake-ip`。 |
| `geox-url` | `geoip`、`mmdb`、`geosite`。 |
| `clash-for-android` | `append-system-dns`。 |

字段出现在这里表示引擎认识其合并方式。`sniffer.enable`、`dns.enhanced-mode`、`geox-url`、`global-ua` 等缺失字段仍由内核决定。要判断具体配置是否被改，沿着**原始 YAML → 默认或绑定覆写 → 生成的 YAML → 启动参数 → 当前控制器状态**逐层比对。

相关实现见 [Go 覆写字段表](../../desktop/internal/override/yaml.go)、[YAML 字段规则](../../website/override/yaml/fields.mdx) 和 [列表操作](../../website/override/yaml/lists.mdx)。工作区 Rust 表位于 `override/rust/src/compiler/schema/behavior.rs`，基线位置为 `android/lib/native/rust/src/compiler/schema/behavior.rs`。
