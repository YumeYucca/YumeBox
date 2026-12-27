# YumeBox for OpenWrt

每个压缩包只带一个匹配 CPU 的 Mihomo Alpha，源码版本和 Desktop 同步。四个组件可以分别升级。

| 包名 | 用途 |
| --- | --- |
| `yumebox-mihomo-alpha` | 唯一内核，含 gVisor 和 yq |
| `yumebox` | procd 服务、配置校验和 HTTPS 订阅 |
| `yumebox-dashboard` | 本地 Web 面板，路径为 `/yumebox/` |
| `luci-app-yumebox` | LuCI 服务入口、上传和设置管理 |

## 一键安装与更新

支持 OpenWrt 24.10（opkg）、25.12 和 SNAPSHOT（apk），以及使用相同包架构和包管理器的兼容固件。需要 firewall4、HTTPS 下载支持和匹配当前内核的软件源。升级前请妥善备份 `/etc/config/yumebox` 和 `/etc/yumebox/`。从旧合包迁移时，先停服并卸载旧的 `luci-app-yumebox` 和 `yumebox`，再安装并恢复配置。

首次发布签名源后，以 root 执行一次安装命令。脚本会检查设备架构、公钥摘要和索引签名，添加 GitHub Releases 软件源并安装四个包。安装后从 LuCI「服务 → YumeBox」进入面板。

```sh
wget -O /tmp/yumebox-install.sh https://github.com/YumeYucca/YumeBox/releases/latest/download/install.sh && sh /tmp/yumebox-install.sh
```

在命令末尾加 `--check` 可验证兼容性和索引签名，不会写入系统配置。已经离线安装四包的设备可加 `--feed-only`，只添加软件源，再从 LuCI 升级。纯命令行设备也可只添加源，随后安装 `yumebox`。软件源配置分别保存在 `/etc/opkg/yumebox.conf` 或 `/etc/apk/repositories.d/yumebox.list`。仓库中的 `install.sh` 是模板，请使用 Release 附件。

### 检查和升级

打开 LuCI「系统 → 软件包」，点击「更新列表」，在「可升级」中搜索 `yumebox`。也可通过 SSH 执行以下命令。

```sh
yumebox-update          # 刷新索引并列出可升级的 YumeBox 包
yumebox-update --apply  # 再次检查并升级列出的包
```

检查命令随新版 `yumebox` 服务包安装。它只选择已安装且可升级的 YumeBox 组件，依赖由包管理器处理。升级前检查剩余空间。若刚好遇到新版发布，旧索引里的文件名可能失效，重新刷新列表即可。24.10 的共享索引含多个架构，opkg 可能提示忽略其他架构的内核包。

## 离线安装

确认版本、软件包架构和剩余空间。完整安装建议预留至少 150 MiB 存储，另需为下载、解包、运行和规则库留足内存。离线时还需提前准备固件依赖。

```sh
. /etc/openwrt_release
echo "$DISTRIB_RELEASE $DISTRIB_ARCH"
df -h / /tmp
free
```

选择与输出匹配的 `YumeBox-openwrt-<系列>-<架构>-v<版本>.tar.gz`。例如 ImmortalWrt 25.12.0 的 `aarch64_cortex-a53` 选择 `25.12-aarch64_cortex-a53`。不要强制跳过 kmod 的内核 ABI 检查。

从可信来源取得压缩包。正式发布版请先核对发布页签名的 SHA256SUMS，再将压缩包传到路由器的空目录。以下命令假定目录中只有目标架构的一个压缩包。

```sh
tar -xzf YumeBox-openwrt-*.tar.gz
sha256sum -c SHA256SUMS
```

确认全部通过后，按对应系统执行一组命令。apk 的 `--allow-untrusted` 仅用于本次已核验的本地包。已离线准备好依赖时可跳过更新索引。

```sh
# OpenWrt 24.10
opkg update && opkg install ./*.ipk
```

```sh
# OpenWrt 25.12 / SNAPSHOT
apk update && apk add --allow-untrusted ./*.apk
```

只需要命令行时，可将通配符换成内核和服务两个包的完整本地路径。安装后可运行 `/usr/libexec/yumebox/mihomo-alpha -v` 检查内核。若 LuCI 未刷新，执行 `/etc/init.d/rpcd restart` 后重新登录。

## 首次启动

1. 从 LuCI「服务 → YumeBox」打开面板，展开左上角导航进入「配置」。留空点击「导入」选择本地 YAML（不超过 8 MiB），或粘贴 HTTPS 订阅链接再导入。点击配置卡片切换，使用「…」编辑、更新订阅或删除。齿轮「设置」单独管理网络选项。
2. 返回首页点击「启动」。默认不开启额外的透明代理规则，TUN 和手动代理端口跟随配置。不指定覆盖项时，服务原样加载 YAML。点击「停止」可关闭服务。
3. WRT 面板使用 LuCI 的登录会话，通过路由器本机的 Unix 套接字管理 Mihomo Alpha。浏览器无需填写控制器地址或密钥，也无需开放 9090 或设置 CORS。打开 `/yumebox/` 将进入 LuCI 管理页。路由器的 curl 必须支持 UnixSockets。

### 透明代理

在「设置 → 透明代理」开启接管，分别选择 TCP 和 UDP 的处理方式。下游设备应以这台路由器为网关。所有修改只作用于运行副本。

| 方式 | TCP | UDP | 端口留空时读取 |
|---|---|---|---|
| TProxy | 支持 | 支持 | `tproxy-port` |
| Redirect | 支持 | 不支持 | `redir-port` |
| 不接管 | 保留原有行为 | 保留原有行为 | 不新增规则 |

例如，TCP 和 UDP 都选 TProxy，虚拟网卡选「关闭」。如果 YAML 已有 `tproxy-port`，面板端口留空即可。若缺少对应端口，需填写空闲端口后再启动。也可以 TCP 选 Redirect、UDP 选 TProxy，此时需要两个不同的端口。

「透明代理范围」可以单独选择路由器本机、LAN 设备、IPv4 和 IPv6。IPv6 跟随配置时读取顶层 `ipv6`。服务只对选中的流量创建规则，绕过本地、私网、链路本地和组播地址。保留原配置的 DNS 和分流策略。保存协议选择后，首页「透明代理」快捷开关可以暂停或恢复接管，无需重填参数。

服务为启用的协议创建独立监听器，在 `inet yumebox` 表中限制直接访问。TProxy 使用策略路由表和优先级 `10994`、标记 `0x5943`。启用本机代理且配置没有出站标记时使用 `0x5942` 避免循环。若策略资源已被占用，请先检查冲突。停服时清理本服务创建的规则。

关闭某个 IP 版本只会跳过接管，有可用路由时仍可直连。仅选择 UDP TProxy 时，Mihomo 也会绑定同端口的 TCP 套接字，TCP 流量仍按面板中的 TCP 模式处理。未选用的端口覆盖值会保留，重新启用时才校验。

应用设置会检查端口占用、内核返回的监听参数和接管规则。若手动修改或清空了 YumeBox 防火墙规则，重新点击「保存并应用」即可触发检查和重建。没有新增后台轮询。

### TUN 虚拟网卡

TUN 可独立启停。「自动路由」选择「开启」时，Mihomo 自动配置路由、重定向和出口网卡检测，接管本机和 `lan`。选择「关闭」时保留虚拟网卡，关闭自动路由与重定向。选择「跟随配置」则沿用 YAML。之前已明确开启 TUN 接管的安装保留原接管方式。

若同时使用 TProxy 或 Redirect 和 TUN，请关闭 TUN 自动路由。服务会拒绝重复接管。TUN 的协议栈、网卡名称、MTU（1280–9000）、严格路由、DNS 劫持和排除路由均可留空或跟随配置。多个地址用逗号分隔。

### 手动代理入站

「局域网访问」对应 `allow-lan`，用于其他设备主动连接 HTTP、SOCKS 或混合端口。使用透明代理不需要打开此选项。端口留空时分别沿用 `port`、`socks-port` 和 `mixed-port`。服务不会为透明代理开放这些端口。

也可以把配置传到 `/etc/yumebox/upload.yaml` 后执行以下命令。

```sh
/etc/init.d/yumebox import_profile &&
uci set yumebox.main.enabled=1 &&
uci commit yumebox &&
/etc/init.d/yumebox enable &&
/etc/init.d/yumebox reload
/etc/init.d/yumebox status
logread -e yumebox
```

旧配置位于 `/etc/yumebox/profile.yaml`，多配置库和活动项索引保存在 `/etc/yumebox/profiles/`，运行副本为 `/var/run/yumebox/config.yaml`。无效上传不会替换已保存的有效配置。运行目录和内核下载的缓存会在重启后清空，请确保配置引用的外部资源届时仍可访问。

## 从源码构建

在仓库根目录运行以下命令。ARM64 将两处 `amd64` 换成 `arm64`。

```sh
python3 scripts/build.py openwrt
python3 scripts/build.py openwrt-mihomo-amd64
python3 scripts/openwrt.py amd64
```

将整个 `openwrt/` 目录作为本地 feed 链接到对应的 OpenWrt SDK，保留生成的 `dist/`，并启用 LuCI feed。依次编译上表中的四个包。具体步骤见 [OpenWrt packages](../.github/workflows/openwrt.yml)。

## 架构与发布

WRT 只采用 [Mihomo 官方 Linux 发布包](https://github.com/MetaCubeX/mihomo/releases)提供的 CPU 和浮点规格，仍从与 Desktop 相同的固定源码版本编译。[架构表](../scripts/ci/openwrt_targets.py)将 29 个包架构映射到 10 种内核构建参数，覆盖 x86、x86_64、ARMv5 至 ARMv7、ARM64、32 位 MIPS 大小端、LoongArch64 和 RISC-V 64。OpenWrt 的 MIPS64 目标使用软浮点，Mihomo 官方仅发布硬浮点版本，因此暂不提供 MIPS64 包。

共 82 个发行目标，24.10 有 28 个，25.12 和 SNAPSHOT 各 27 个。仅 24.10 使用 `mips_4kec` 和 `riscv64_riscv64`，较新系列使用 `riscv64_generic`。小容量设备即使架构匹配也可能无法运行。

PR 和 Nightly 涉及页面构建时只跑两个稳定系列的 x86_64 和四种 ARM64。手动运行 **OpenWrt packages** 或运行正式 **Release** 时构建全部目标。每个 SDK 生成四包、索引和 SHA256SUMS。正式发布还会把各架构压缩包纳入 GitHub Release 签名清单。

首次上线前，在可信环境生成并备份两套长期密钥。以下命令仅用于首次配置，私钥不要放入仓库。

```sh
umask 077
usign -G -s key-build -p key-build.pub
openssl genrsa -out private-key.pem 4096
```

1. 在 GitHub 创建仅允许 `Moe` 分支的 `openwrt-signing` 环境，将三个文件的完整文本分别保存为 `OPENWRT_USIGN_KEY`、`OPENWRT_USIGN_PUB` 和 `OPENWRT_APK_KEY`。APK 公钥由发布任务导出。
2. 在 `Moe` 上手动运行 **OpenWrt packages** 并勾选 `sign`，可下载 `openwrt-feed` 构件检查完整签名源。手动打包不会发布或修改 Release。
3. 设置仓库变量 `PUBLISH_OPENWRT_REPO=true`，更新 `product.properties` 版本后运行 **Release**。签名任务会验证各架构压缩包，合并 opkg 索引，为每个 apk 目标生成单独的签名索引，再将软件包、公钥、索引和安装脚本一起加入正式版的签名清单。
4. 设备通过 `https://github.com/YumeYucca/YumeBox/releases/latest/download` 读取最新正式版。发布后会检查下载地址。后续正式版须继续提供软件源并保留签名密钥，发布流程会检查上一版 `feed.json` 中的构建号和公钥摘要。已发布的不可变 Release 无法追加文件。
