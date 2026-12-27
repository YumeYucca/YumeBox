# YumeBox for OpenWrt

每个压缩包只带一个匹配 CPU 的 Mihomo Alpha，源码版本和 Desktop 同步。四个组件可以分别升级。

| 包名 | 用途 |
| --- | --- |
| `yumebox-mihomo-alpha` | 唯一内核，含 gVisor 和 yq |
| `yumebox` | procd 服务、配置校验和 HTTPS 订阅 |
| `yumebox-dashboard` | 本地 Web 面板，路径为 `/yumebox/` |
| `luci-app-yumebox` | LuCI 服务入口、上传和设置管理 |

> **先看 [最新正式版附件](https://github.com/YumeYucca/YumeBox/releases/latest)。** 只有同时提供 `install.sh` 和 `feed.json` 的正式版才支持加源。没有这两个文件时，请从 [Nightly](https://github.com/YumeYucca/YumeBox/releases/tag/pre-release) 选择对应架构，按[离线安装](#离线安装)操作。安装 Nightly 不会注册软件源。

## 正式版：添加签名源与安装

支持 OpenWrt 24.10（opkg）、25.12 和 SNAPSHOT（apk），以及使用相同包架构和包管理器的兼容固件。需要 firewall4、HTTPS 下载支持和匹配当前内核的软件源。升级前请妥善备份 `/etc/config/yumebox` 和 `/etc/yumebox/`。从旧合包迁移时，先停服并卸载旧的 `luci-app-yumebox` 和 `yumebox`，再安装并恢复配置。

首次发布签名源后，以 root 执行一次安装命令。脚本会检查设备架构、公钥摘要和索引签名，添加 GitHub Releases 软件源并安装四个包。安装后从 LuCI「服务 → YumeBox」进入面板。

```sh
wget -O /tmp/yumebox-install.sh https://github.com/YumeYucca/YumeBox/releases/latest/download/install.sh && sh /tmp/yumebox-install.sh
```

`--check` 只检查兼容性和签名，不写系统配置。需要像常规第三方源一样先加源、再选包时，**改用**下面的命令。已离线安装的设备也可以这样补加正式版源。

```sh
base=https://github.com/YumeYucca/YumeBox/releases/latest/download
wget -O /tmp/yumebox-install.sh "$base/install.sh" &&
  sh /tmp/yumebox-install.sh --check &&
  sh /tmp/yumebox-install.sh --feed-only
```

成功后，脚本已经刷新索引。可在 LuCI「系统 → 软件包」搜索 `luci-app-yumebox`，或按固件选择一条命令。安装 LuCI 包会一并拉取服务、内核和面板；只用命令行时将包名换成 `yumebox`。

```sh
# 24.10
opkg install luci-app-yumebox
```

```sh
# 25.12 / SNAPSHOT
apk add luci-app-yumebox
```

软件源配置分别保存在 `/etc/opkg/yumebox.conf` 或 `/etc/apk/repositories.d/yumebox.list`。仓库中的 `install.sh` 是模板，请使用 Release 附件。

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

选择与输出匹配的 `YumeBox-wrt-<系列>-<架构>-v<版本>.tar.gz`。例如 ImmortalWrt 25.12.0 的 `aarch64_cortex-a53` 选择 `25.12-aarch64_cortex-a53`。不要强制跳过 kmod 的内核 ABI 检查。

从可信来源取得压缩包。正式发布版请先核对发布页签名的 SHA256SUMS，再将压缩包传到路由器的空目录。以下命令假定目录中只有目标架构的一个压缩包。

```sh
tar -xzf YumeBox-wrt-*.tar.gz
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

### 设置与配置继承

设置对路由器上的所有配置生效。切换或更新订阅时保留你填写的值。新安装默认不接管流量，不覆写 YAML。所有覆写为空且未开启接管时，直接复制原文件，保留注释、锚点、编码和换行。控制器仍由服务通过启动参数限制为本地管理。

- 输入框留空时不改动原配置。清空已填写的值，或在下拉框中选择「跟随配置」，即可撤销对应的覆写。
- 选择选项后立即应用。输入端口、接口等内容时，停止输入约 0.65 秒或按回车就会提交。校验未通过时，按提示修正即可再次应用。服务已停止时只保存设置，不会自动启动。
- 切换配置或手动更新订阅时，面板会在后台校验并直接应用。若提示配置已变更，请重新加载页面。无人值守更新遇到网络策略变化会保留旧文件，可在面板中手动更新。
- 首页和设置页的透明代理与 TUN 互斥。开启其中一项会同时关闭另一项，也可以两项都关闭。窄屏点网络菜单可找到放不下的操作。宽屏下设置分为可独立滚动的两栏。

### 透明代理

开启后默认对本机和 LAN 设备使用 TCP、UDP TProxy。下游设备需要以本机为网关。TCP 也可单独选 Redirect，两种协议都可以单独选「不接管」。IPv4 随透明代理启停，IPv6 默认跟随配置。关闭 IPv6 接管后，IPv6 流量仍可直连。

| 模式 | 协议 | 端口留空时使用 |
|---|---|---|
| TProxy | TCP、UDP | `tproxy-port` 或唯一兼容的 TProxy 监听器 |
| Redirect | TCP | `redir-port` 或唯一兼容的 Redirect 监听器 |

缺少可用端口会停止应用并指出需要填写的项目。使用独立监听器无需开启局域网访问。仅选择 UDP TProxy 时，内核仍会绑定同端口的 TCP 套接字，TCP 接管策略不变。未选用的端口覆写保留但不生效。

服务管理自己的 `inet yumebox` 表，绕过管理地址、私网、链路本地和组播地址。TProxy 使用表和优先级 `10994`、标记 `0x5943`。本机接管需要防循环标记时，运行副本使用 `0x5942`，保留已有的非零出站标记。规则损坏时重载服务可触发重建。停服清理本服务创建的规则。

### 入站端口

HTTP、SOCKS、混合、Redirect、TProxy 端口及监听地址均可留空。局域网访问对应 `allow-lan`，控制手动代理客户端访问。监听地址对应 `bind-address`，可以填 IP 地址或 `*`。仅启用透明代理不会打开其他手动代理端口。

### TUN 虚拟网卡和路由

切换接管方式会保留原来的端口、协议栈、设备、MTU 和路由参数。选择「跟随配置」且当前配置启用了 TUN 时，面板会关闭透明代理。旧设置同时开启两项，或在透明代理开启时切换到带 TUN 的配置，服务都会在运行副本中关闭 TUN，原始文件保持不变。

自动重定向依赖自动路由。包含接口和排除接口可以用 `[]` 明确清空。TUN 的 DNS 参数不接管 dnsmasq。

升级前已显式启用旧版 TUN 接管的设备会保留生效行为。旧版组合开关迁移前备份到 `/etc/yumebox/network-v1.backup`。TUN 已关闭时，不会把旧的联动开关转换成额外覆写。

### 命令行导入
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

PR 和 Nightly 仅构建两个稳定系列的 x86_64 和四种 ARM64，共 10 个目标。手动运行 **OpenWrt packages** 或在 **Release** 选择 `stable` 时构建全部 82 个目标。每个 SDK 生成四包、索引和 SHA256SUMS。Nightly 滚动替换离线包，只有正式版签署校验清单并可更新原生软件源。

首次上线前，在可信环境生成并备份两套长期密钥。以下命令仅用于首次配置，私钥不要放入仓库。

```sh
umask 077
usign -G -s key-build -p key-build.pub
openssl genrsa -out private-key.pem 4096
```

1. 在 GitHub 创建仅允许 `Moe` 分支的 `openwrt-signing` 环境，将三个文件的完整文本分别保存为 `OPENWRT_USIGN_KEY`、`OPENWRT_USIGN_PUB` 和 `OPENWRT_APK_KEY`。APK 公钥由发布任务导出。
2. 在 `Moe` 上手动运行 **OpenWrt packages** 并勾选 `sign`，可下载 `openwrt-feed` 构件检查完整签名源。手动打包不会发布或修改 Release。
3. 设置仓库变量 `PUBLISH_OPENWRT_REPO=true`，按[发布说明](../desktop/packaging/README.md)更新版本后运行 **Release** 的 `stable` 选项。签名任务会验证各架构压缩包，合并 opkg 索引，为每个 apk 目标生成单独的签名索引，再将软件包、公钥、索引和安装脚本一起加入正式版的签名清单。
4. 设备通过 `https://github.com/YumeYucca/YumeBox/releases/latest/download` 读取最新正式版。发布后会检查下载地址。后续正式版须继续提供软件源并保留签名密钥，发布流程会检查上一版 `feed.json` 中的构建号和公钥摘要。CI 不会覆盖已发布的正式版。
