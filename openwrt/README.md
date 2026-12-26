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

首次发布签名源后，以 root 在路由器上执行以下命令。脚本会检查设备架构、公钥摘要和索引签名，添加软件源并安装四个包。重复执行可以升级。安装后从 LuCI「服务 → YumeBox」进入面板。

```sh
wget -O /tmp/yumebox-install.sh https://update.yumebox.yumeyuka.moe/openwrt/install.sh && sh /tmp/yumebox-install.sh
```

只想检查兼容性或只添加软件源时，在上面命令末尾加 `--check` 或 `--feed-only`。前者不会写入系统配置。后者完成后，可以在 LuCI 软件包页面安装 `luci-app-yumebox`，也可以只安装 `yumebox` 使用命令行。软件源分别保存在 `/etc/opkg/yumebox.conf` 或 `/etc/apk/repositories.d/yumebox.list`。仓库中的 `install.sh` 是模板，公开下载的版本包含实际公钥摘要和支持列表。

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
2. 首次启动前检查设置。新安装默认启用 TUN 接管，启动后会影响路由器和 LAN 流量。网络覆盖只修改运行副本。返回首页点击「启动」，等待内核就绪。点击「停止」可关闭服务。
3. WRT 面板使用 LuCI 的登录会话，通过路由器本机的 Unix 套接字管理 Mihomo Alpha。浏览器无需填写控制器地址或密钥，也无需开放 9090 或设置 CORS。打开 `/yumebox/` 将进入 LuCI 管理页。路由器的 curl 必须支持 UnixSockets。

客户端需要以这台路由器为网关。旧版若已选择「跟随配置」，请在首页打开「TUN 接管」以使用托管规则。只代理下游、多 LAN 接口、按 MAC 排除设备和定时重启的设置见[透明代理指南](https://github.com/YumeYucca/YumeBox/blob/Moe/openwrt/ROUTING.md)。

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

[架构表](../scripts/ci/openwrt_targets.py)把 32 个包架构映射到 12 种内核构建参数。支持 x86、x86_64、ARMv5 至 ARMv7、ARM64、MIPS 和 MIPS64 的大小端、LoongArch64 和 RISC-V 64。24.10 有 31 个目标，25.12 和 SNAPSHOT 各 30 个。仅 24.10 使用 `mips_4kec` 和 `riscv64_riscv64`，较新系列使用 `riscv64_generic`。上游 Go 没有匹配的 ARMv4、ARM 大端、32 位 PowerPC 和 e5500 目标。小容量设备即使架构匹配也可能无法运行。

PR 和 Nightly 涉及页面构建时只跑两个稳定系列的 x86_64 和四种 ARM64。手动运行 **OpenWrt packages** 或运行正式 **Release** 时构建全部目标。每个 SDK 生成四包、索引和 SHA256SUMS。正式发布还会把各架构压缩包纳入 GitHub Release 签名清单。

首次上线前，在可信环境生成并备份两套长期密钥。以下命令仅用于首次配置，私钥不要放入仓库。

```sh
umask 077
usign -G -s key-build -p key-build.pub
openssl genrsa -out private-key.pem 4096
```

1. 在 GitHub 创建仅允许 `Moe` 分支的 `openwrt-signing` 环境，将三个文件的完整文本分别保存为 `OPENWRT_USIGN_KEY`、`OPENWRT_USIGN_PUB` 和 `OPENWRT_APK_KEY`。APK 公钥由发布任务导出。
2. 复用现有的 R2 凭据 `R2_ACCOUNT_ID`、`R2_ACCESS_KEY_ID`、`R2_SECRET_ACCESS_KEY` 和变量 `R2_BUCKET`、`R2_PUBLIC_BASE_URL`。允许写入桶内 `openwrt/`，确保该路径能通过 HTTPS 访问并遵守索引缓存头。
3. 首次可在 `Moe` 上手动运行 **OpenWrt packages** 并勾选 `publish`。设置仓库变量 `PUBLISH_OPENWRT_REPO=true` 后，正式 Release 成功也会自动发布。普通构建不读取签名私钥。
4. [发布任务](../.github/workflows/openwrt-publish.yml)校验全部压缩包，再签名和验签。先上传版本化软件包，再上传索引、公钥和安装脚本，最后检查公网下载。源目录为 `openwrt/<openwrt-24.10|openwrt-25.12|SNAPSHOT>/<DISTRIB_ARCH>/yumebox/`。`openwrt/feed.json` 列出版本、目标和公钥摘要。发布会拒绝较低构建号或未经迁移的密钥更换。
