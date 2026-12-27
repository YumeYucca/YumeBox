# YumeBox 正式版与滚动 Nightly

在 `Moe` 分支手动运行 [Release](../../.github/workflows/release.yml)。默认选项 `plan` 仅预览正式版清单，不构建、不签名、不发布。选择 `stable` 才会发布全平台正式版。

| 选项 | GitHub Release 附件 | 其他渠道 |
| --- | ---: | --- |
| `stable` | 106 | 含 Android 更新清单 `latest.json`，切换 Latest，部署 Web 面板，发送 Telegram，按开关发布软件源 |
| `stable` 且 `PUBLISH_OPENWRT_REPO=true` | 257 | 另含 151 个原生软件源文件，供路由器安装与升级 |

正式版含 Android 1 份、Windows 4 份、Linux 8 份、macOS 6 份、独立 Web ZIP 1 份、82 份含面板的 [OpenWrt 离线包](../../openwrt/README.md)、Android 更新清单、`SHA256SUMS`、其签名和公钥。数量不含 GitHub 自动生成的源码归档。Geo、内核、构建工具和软件源站点等中间工件只在 Actions 中保留。

GitHub 发布正文链接到[官网下载页](https://yumebox.yumeyuka.moe/download?channel=stable)，从发布页进入时会选中对应的正式版标签。安装包仍托管在 GitHub；正文保留校验文件链接及该版更新日志。

### 在线 Web 面板

主仓库 `Moe` 分支发布正式版并验证 Latest 后，GitHub Actions 将该版 Web ZIP 部署到 [YumeBox Web](https://yumeyucca.github.io/YumeBox/webpage/)。PR、Nightly 和 `plan` 不更新线上面板。仓库 Settings → Pages 的来源应为 GitHub Actions，`github-pages` 环境需允许 `Moe` 部署。

默认仅发布 Web 面板，站点根目录跳转至 `webpage/`。启用 `PUBLISH_LINUX_REPO` 后，根目录改为软件源安装页，Web 地址不变。Pages 每次替换整个站点；若检测到已上线的 Linux 公钥，工作流会拒绝仅部署 Web，以免删除现有软件源。

### 版本与文件名

准备新版本时修改根目录 `product.properties` 的 `project.version.name`，同步 `desktop/mygo.json` 的 `version` 和 `versionName`。CI 检查基础版本和构建号起点。正式版按 `v1.1.0` 这样的独立标签永久保留，拒绝覆盖已有标签。新版本必须高于当前 Latest；已有 Android 清单时，构建号也必须递增。若发布后的公开下载校验失败，在 Actions 重跑失败的作业，无需重新发版。

完整历史的提交数记为 N。CI 构建号为 `project.version.code + 3 × N + 渠道偏移`，Nightly 和 PR 偏移为 0，正式版为 2。同一提交的正式版可覆盖安装在 Nightly 上。Nightly 和 PR 文件分别带 `-n.<短哈希>`、`-pr.<短哈希>`。PR 和仅验证 macOS 的运行不发布。

下载名采用 `YumeBox-平台[-固件系列][-架构]-v版本.扩展名`。`YumeBox-android-v1.1.0.apk` 内置 GeoIP、GeoSite 和 ASN 数据，初装与更新使用同一份 APK。`YumeBox-windows-amd64-v1.1.0.exe` 为安装版，同名 ZIP 是便携版。`YumeBox-web-v1.1.0.zip` 解压后可直接部署到静态服务器。原生软件源的包名和固定更新 URL 遵循各包管理器的约定。

本地在仓库根目录可用 PowerShell 预览正式版清单。软件源开关读取环境变量 `OPENWRT_FEED`。

```powershell
python scripts/version.py --ci --channel stable | python -X utf8 scripts/release/plan.py --stdin
```

正式版和每夜版发布后，**Website download index** 会把公开附件的文件名和大小更新到独立的 `release-index` 分支。官网按渠道选包，下载仍直连 GitHub Releases，不消耗访客的 GitHub API 配额。旧正式版链接按标签保留。若索引更新失败，可在 Actions 单独重跑此工作流，不必重新构建或发版。

## Nightly 和 Android 自动更新

[Nightly 工作流](../../.github/workflows/ci-channel.yml) 将主仓库 Moe、Yume、Dev 分支的构建串行发布到[固定标签 `pre-release`](https://github.com/YumeYucca/YumeBox/releases/tag/pre-release)，不切换 Latest。发布正文链接到[官网下载页的每夜版](https://yumebox.yumeyuka.moe/download?channel=nightly)。按 Android、桌面、Web/OpenWrt 三组分别比较构建号，只替换更新的组。其余附件和清单保留，`SHA256SUMS` 始终覆盖合并后的文件。各组实际提交见发布页的构建记录，勿手动修改正文中的隐藏清单或附件。仅正式版提供 GPG 签名及公钥。

除推送和手动运行外，每天北京时间 02:00 定时构建；相同构建号不会重复发布。为让已收到更新提示的用户继续下载，每次 Android 更新还保留上一版 APK，计入合并后的校验清单，不计入下表本次生成数。更早的 APK 失效时，新客户端将重新检查更新，确认后再下载。

| 构建范围 | 本次生成数 | 内容 |
| --- | ---: | --- |
| `android` | 3 | APK、更新清单、校验和 |
| `pages` | 12 | Web、10 个 OpenWrt 离线包、校验和 |
| `desktop` | 30 | 桌面 18 份及 pages 的全部文件 |
| `all` | 32 | desktop 的全部文件、APK 和更新清单 |

首次发布、只有草稿、缺少平台或附件时，主仓库下一次涉及构建的推送会自动选择 `all`。只有三个平台组和附件都完整时才按改动增量构建。定时和手动运行默认全量构建；手动选择 `macos_only` 只验证 macOS，不发布。已有附件校验和不符时停止发布，避免覆盖异常文件。

Android 直接读取[正式版清单](https://github.com/YumeYucca/YumeBox/releases/latest/download/latest.json)或 [Nightly 清单](https://github.com/YumeYucca/YumeBox/releases/download/pre-release/latest.json)，不查询 GitHub API。新版安装前校验 APK 大小和 SHA-256。

### 迁移旧版

旧版的更新地址已编译进 APK。首次发布新包并核对清单后，可在原域名 `update.yumebox.yumeyuka.moe` 上配置以下临时 HTTPS 302 跳转，保留域名和证书即可。下载走 GitHub，无需代理文件或继续向 R2 写入数据。

| 原路径 | 跳转目标 |
| --- | --- |
| `/releases/stable/latest.json` | `https://github.com/YumeYucca/YumeBox/releases/latest/download/latest.json` |
| `/releases/nightly/latest.json` | `https://github.com/YumeYucca/YumeBox/releases/download/pre-release/latest.json` |

两个目标都应先确认构建号高于旧客户端，并用原签名包验证覆盖安装。旧清单和书签中的 `/releases/<渠道>/YumeBox-external.apk`、`YumeBox-android.apk` 仍是文件直链，迁移期保留原文件或单独跳转到对应 APK，不能跳到网页。旧下载站首页可跳转到 [Releases](https://github.com/YumeYucca/YumeBox/releases)。若停用原更新域名，未迁移用户需要手动覆盖安装一次。确认迁移完成后再单独处理旧存储、域名绑定和访问密钥。

## 渠道现状

[v1.0.0](https://github.com/YumeYucca/YumeBox/releases/tag/v1.0.0) 的安装附件只有 Android 内置和外置 Geo 两个 APK。该标签没有 Linux 桌面文件，不能用于生成可提交的 AUR 配方。以下按工作区配置说明各渠道，是否上架以对应软件源实际可查为准。

| 渠道 | 已有配置 | 发布前要确认 |
| --- | --- | --- |
| [GitHub Actions](../../.github/workflows/reusable-package.yml) | PR、Nightly 和稳定版共用 Android、Windows、Linux、macOS 构建矩阵。[Nightly 实例](https://github.com/YumeYucca/YumeBox/actions/runs/51626363886) 已生成两个 Linux 架构的 CI 产物。 | CI 附件会过期。桌面稳定版要用新标签和公开的 Release 附件。 |
| [Telegram](../../.github/workflows/reusable-notify-telegram.yml) | GitHub 发布成功后只发送本次更新的 Android APK 和桌面安装包（Windows EXE、Linux AppImage、macOS DMG），不另发预览图或链接。PR、纯页面和没有更新的构建不发送。 | 需要对应的 Bot、会话和 API 配置。通知失败不阻塞 GitHub 发布。 |
| [Android 更新](../../scripts/release/assets.py) | 正式版和含 Android 的 Nightly 将 `latest.json` 与 APK 一起发布到 GitHub Releases。 | 上传完成后检查公开清单与本地文件是否相同。 |
| Windows、Linux 软件源 | 下文列出 WinGet、Scoop、APT 和 RPM 的准备工作。AppImage 可作为 Release 附件直接分发。 | 分别验证客户端安装、升级和卸载，再启用相应写入开关。 |
| macOS | 发布 amd64、arm64 的 DMG、PKG 和 ZIP，应用使用临时签名，未做 Apple 公证。 | 接入 Homebrew Cask 前先确认公开版本链接、签名、公证和 Gatekeeper 安装结果。 |
| [Android API](../../.github/workflows/publish-api.yml) | 单独手动发布 Maven 库到 GitHub Packages。 | 独立设置 API 版本和包写权限，应用发布不会触发。 |

仓库中未见 Flatpak / Flathub、Snap、F-Droid 或应用商店的提交配置。Linux 沙箱渠道需先验证代理设置、内核进程和特权服务的权限边界。Android 商店需先明确目标渠道的构建、签名与审核要求。

## 产物和签名

[安装包清单](../../scripts/release/assets.py) 定义下载名。CI 按清单检查文件并生成校验和及构建来源证明，上传后逐页核对草稿中的文件名和 SHA-256。核对失败时保留草稿，排查后再处理。

正式版必须完成 Linux 签名，Windows 签名可选。只允许受信任的发布者在审查过的 `Moe` 分支运行 Release。缺少必要凭据或验签失败会中止发布。

| 平台 | 必要设置 | 结果 |
| --- | --- | --- |
| Windows | 仓库变量 `WINDOWS_SIGNING=true`，Secrets `WINDOWS_PFX_BASE64` 和 `WINDOWS_PFX_PASSWORD` | Windows SDK SignTool 用证书给主程序、Mihomo、NSIS 卸载器及安装器做 Authenticode 签名，带 SHA-256 时间戳。便携 ZIP 内含已签名的程序。 |
| Linux | `linux-signing` 环境仅允许 `Moe` 分支，唯一的 Secret 是 `LINUX_GPG_KEY` | 稳定版发布作业签署两个架构的 RPM，再签署最终校验清单、APT Release 和 RPM repomd.xml。Release 附带公钥和校验清单签名。关闭 Pages 发布时，签名后的完整站点可从 `linux-repository` 产物下载。 |

Windows 需要受目标系统信任的代码签名证书。当前接入的是可导出 PFX 的证书，硬件令牌或云签名服务需要单独接入。Linux 使用独立的 OpenPGP 发布密钥。不要把个人 Git SSH 私钥作为应用或仓库签名凭据。

Linux 的[发布公钥](linux/yumebox-archive-key.asc)主指纹为 `8EA8 902E 6D02 CDDA 4435 C27D 96BE 8D6C 841C 46F2`。普通构建产物中的 RPM 尚未签名，正式安装包请使用 GitHub Release 或软件源。通过独立可信渠道核实完整指纹后，可在下载目录验证签名和选定安装包。

```bash
gpg --show-keys --fingerprint yumebox-archive-key.asc
# 确认指纹后执行
gpg --dearmor --output yumebox-archive-key.gpg yumebox-archive-key.asc
gpgv --keyring ./yumebox-archive-key.gpg SHA256SUMS.asc SHA256SUMS &&
  sha256sum --check --ignore-missing SHA256SUMS
```

维护者仅在轮换时更新 Secret。内容为 GnuPG `--export-secret-subkeys <签名子密钥完整指纹>!` 的二进制输出经单行 Base64 编码，子密钥无口令，任何能读取它的人都可以签名。主私钥留在受保护的备份里。当前子密钥于 2028-12-23 UTC 到期，提前用同一主密钥认证新子密钥，并在切换前向客户端分发更新的公钥。

## 软件源

[稳定版工作流](../../.github/workflows/reusable-publish-release.yml) 生成的 `distribution` 产物包含 WinGet 三份 YAML 和 Scoop 的 `yumebox.json`。稳定版公开后，[分发工作流](../../.github/workflows/reusable-distribution.yml) 按开关处理 WinGet 和 Scoop，[Release 的 Pages 作业](../../.github/workflows/release.yml) 部署 Web 面板和可选的 APT、RPM 软件源。

**AUR 已暂停。** 稳定版跳过配方生成、Arch 试打包和 AUR 提交，不需要 AUR 账号或密钥。Linux tar.gz 仍照常构建。原有[模板和恢复说明](aur/README.md)保留。

| 开关 | 首次准备 | 发布行为 |
| --- | --- | --- |
| `PUBLISH_WINGET` | 维护账号先 fork `microsoft/winget-pkgs`，配置 Secret `WINGET_TOKEN`，允许写入该 fork 并向上游提 PR | 提交 `YumeYucca.YumeBox` 的 x64、ARM64 安装清单。首次根据 PR 提示处理 CLA 和审核。已有相同分支但 PR 失败时先检查分支并手动续提。 |
| `PUBLISH_SCOOP` | 初始化 `YumeYucca/scoop-bucket` 默认分支，Secret `SCOOP_TOKEN` 仅需该仓库的内容写权限 | 更新 `bucket/yumebox.json`，持久化便携版的 `data` 目录。 |
| `PUBLISH_LINUX_REPO` | 确认签名公钥和软件源配置 | 在同一 Pages 站点同时发布 Web、OpenWrt 面板和签名的 APT/RPM 软件源。无需额外的存储桶、域名或发布令牌。 |

首次审查可以将 `distribution` 解压到本地并运行 `winget validate --manifest distribution/winget`。Windows x64 稳定版作业会在临时 runner 上执行静默安装、同版本更新和卸载。正式上架前另测旧版本升级、ARM64 安装、运行中的服务及配置保留。

各渠道实际发布成功后，用户可以按需选择一种方式安装。

```powershell
winget install --id YumeYucca.YumeBox -e

scoop bucket add yumeyucca https://github.com/YumeYucca/scoop-bucket
scoop install yumeyucca/yumebox
```

### GitHub Pages 上的 APT 与 RPM

DEB、RPM 的包内版本为 `<稳定版本>.<构建号>`，RPM 的 Release 字段为 `1`。签名前核对两个架构的包名、版本和架构，生成 APT 索引后再核对其中的版本与包路径。公开下载名只带稳定版本。

首次启用前确认 Pages 站点可整体替换，并在独立可信渠道公开主密钥指纹。启用后站点包含两个架构的 DEB、RPM、签名索引、公钥和[安装页面](linux/index.html)。`github-pages` 产物保留 7 天。部署前会核对 Pages 地址与最新稳定版标签，部署后核对线上面板与正式版首页的 SHA-256。只有部署作业获得 Pages 写权限。

站点保留当前稳定版，旧安装包保存在 [GitHub Releases](https://github.com/YumeYucca/YumeBox/releases)。[Pages 限制](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits)为站点 1 GB、每月流量软上限 100 GB。发布时会检查站点大小。若换版后客户端仍请求旧文件，刷新软件源缓存后重试。

首次部署成功后，打开 [Linux 软件源](https://yumeyucca.github.io/YumeBox/)，下载公钥和对应的源配置，核对公钥完整指纹与配置内容，再按页面步骤安装。曾添加旧源的用户需要替换旧配置，避免重复启用。

| 系统 | 源配置 | 刷新与安装 |
| --- | --- | --- |
| Debian / Ubuntu | [yumebox.sources](linux/yumebox.sources) 使用 `https://yumeyucca.github.io/YumeBox/apt` | `sudo apt update && sudo apt install yumebox` |
| Fedora | [yumebox.repo](linux/yumebox.repo) 使用 `https://yumeyucca.github.io/YumeBox/rpm/$basearch/` | `sudo dnf --refresh install yumebox` |

openSUSE 使用对应架构的 `rpm/x86_64/` 或 `rpm/aarch64/` 仓库，核实签名密钥后用 Zypper 安装。

Linux 图形环境需要 GTK 4.14 及以上和 WebKitGTK 6.0，特权服务还需要 systemd 与 polkit。
