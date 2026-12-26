# OpenWrt 透明代理

## 直接使用

让客户端通过这台 OpenWrt 路由器上网。导入可用的 Mihomo 配置，在首页点击「启动」。新安装默认接管路由器本机和 `lan`，服务安装后仍保持停止。升级时如果之前选过「跟随配置」或「关闭」，请在首页打开「TUN 接管」。无需打开「允许局域网连接」，该选项只控制显式代理端口。

打开「连接」查看客户端源 IP、命中的规则和出站链。用一条应当走代理的规则测试出口，再检查内网服务和直连站点。接管成功后，`DIRECT` 规则依然直连。旁路由需要确认客户端的 IPv4、IPv6 网关都指向预期设备，单独修改 DNS 无法让所有流量经过它。

## 接管范围

常规使用保留默认设置。自定义选项位于 `/etc/config/yumebox` 的 `config settings 'main'` 段。只修改运行副本，原始订阅保留。

| 选项 | 默认值 | 作用 |
| --- | --- | --- |
| `tun_enabled` | `1` | `1` 由 YumeBox 接管，`0` 关闭 TUN，`auto` 保留配置中的 TUN 行为 |
| `router_proxy` | `1` | 接管路由器本机。可设为 `0` 只代理下游 |
| `lan_proxy` | `1` | 接管下游。可设为 `0` 只代理路由器 |
| `list lan_inbound_interface` | `lan` | 每行一个可信的 netifd 逻辑接口名，支持 VLAN 对应的逻辑接口 |
| `list include_mac` | 空 | 只接管指定 MAC 的客户端 |
| `list exclude_mac` | 空 | 指定 MAC 的客户端绕过接管 |
| `ipv6_proxy` | `auto` | 跟随配置。`1` 或 `0` 设置运行副本的 Mihomo IPv6 总开关，仍受系统 IPv6 可用性限制 |
| `restart_at` | 空 | 每天按路由器本地时间重启内核一次，例如 `04:00` |

例如只接管 LAN 和名为 `iot` 的内网，排除一台设备，在原有段落中调整以下项目，保留其余设置。

```uci
option router_proxy '0'
option lan_proxy '1'
list lan_inbound_interface 'lan'
list lan_inbound_interface 'iot'
list exclude_mac '02:00:00:00:00:01'
```

执行 `/etc/init.d/yumebox reload` 应用。下游接管至少需要一个可用内网接口。不要添加上行网络。两个接管开关都关闭时请直接使用 `tun_enabled '0'`。多级路由后的设备可能共享同一个下一跳 MAC。MAC 筛选依赖 Mihomo 的 nftables 标记模式，配置不兼容时会拒绝应用。按来源 IP 选择代理组可在原配置中使用 `SRC-IP-CIDR` 规则。

## 防火墙与恢复

- Mihomo 维护 nftables、fw4 放行规则和策略路由。默认先处理客户端 DNS，再绕过内网和保留地址。显式禁用 DNS、指定 DNS 模式、自定义路由标记和 Fake IP 地址池的配置会影响这些默认行为。
- 接管模式每 15 秒检查一次。短暂重载不应触发重启。连续异常时由 procd 重启内核，持续异常时至少间隔五分钟再试。没有可用 LAN 时等待 netifd 事件。停止服务时内核正常退出并清理规则。
- `/etc/init.d/yumebox routing_ready` 返回 0 表示接管所需的接口、策略路由、重定向和转发规则已就绪。可用 `logread -e yumebox`、`ip -4 rule`、`ip -6 rule`、`nft list chain inet fw4 forward` 和 `nft list table inet mihomo` 排查。请勿同时启用其他接管同一网络的透明代理。

## 与 Nikki 的差异

| 功能 | YumeBox 的处理 |
| --- | --- |
| TCP、UDP 与 DNS | 使用 Mihomo 自动重定向和 TUN，未提供单独的 TPROXY 或按协议切换代理模式 |
| 访问控制 | 支持接口和客户端 MAC 筛选。源地址和目标端口分流交给 Mihomo 规则。没有独立的 DSCP、cgroup、进程组防火墙策略或分设备 DNS 策略 |
| 订阅和运行维护 | 支持配置库、手动更新、定时重启和规则修复。日志由 OpenWrt logd 管理 |
| 覆写 | 不提供图形化覆写编辑器。选择「跟随配置」可保留自行维护的 TUN 配置 |

实现对照见 [Nikki 启动脚本](https://github.com/nikkinikki-org/OpenWrt-nikki/blob/2f47af550bc2562f103b4966f494e456b0e0b931/nikki/files/nikki.init) 和 [流量接管规则](https://github.com/nikkinikki-org/OpenWrt-nikki/blob/2f47af550bc2562f103b4966f494e456b0e0b931/nikki/files/ucode/hijack.ut)。
