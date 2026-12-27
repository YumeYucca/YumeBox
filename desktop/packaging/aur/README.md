# Arch Linux / AUR（已暂停）

当前 [Release](../../../.github/workflows/release.yml) 不生成 AUR 配方、不试打 Arch 包，也不提交 AUR。两个可复用工作流的 `build_aur` 输入默认均为 `false`，仅设置仓库变量 `PUBLISH_AUR` 不会恢复发布。以下内容供恢复时参考。

恢复时先在稳定版构建调用中显式传入 `build_aur: true`，让 CI 在 GitHub Release 公开前验证配方并生成 `yumebox-bin` 产物。试打失败会阻止该版本公开。首次人工审核通过且具备维护权限后，再考虑开启分发调用的 `build_aur`、传入 AUR 专用凭据和设置 `PUBLISH_AUR`。

按 [AUR 提交规则](https://wiki.archlinux.org/title/AUR_submission_guidelines)，上游提供源码且这里重新打包预编译文件，包名使用 `yumebox-bin`。它提供 `yumebox`，不能与同名原生包共存。首次提交前复查 [Arch 仓库](https://archlinux.org/packages/?q=yumebox) 和 [AUR](https://aur.archlinux.org/packages?K=yumebox)，已有包先联系维护者。yay 是 AUR 助手。**仅在 AUR 页面可查、来源可用后**，用户才能通过 `yay -S yumebox-bin` 安装。

[配方模板](PKGBUILD.in) 仅支持 x86_64。Linux arm64 的打包成功不能证明 Arch Linux ARM 的依赖或运行环境可用。[清单生成器](../../../scripts/release/manifests.py) 从稳定版完整的 `SHA256SUMS` 选取 `YumeBox-linux-amd64-v<版本>.tar.gz`，使用对应标签下的固定 URL。禁止把 Nightly、MyGo 本地归档或示例摘要作为正式来源。

主程序与 Mihomo、Geo 数据放在 `/opt/yumebox`，命令入口为 `/usr/bin/yumebox`。图形依赖按锁定的 MyGo 版本与 [GTK 4](https://archlinux.org/packages/extra/x86_64/gtk4/) 的 epoch 声明，保留 MyGo 默认的 [WebKitGTK 6.0](https://archlinux.org/packages/extra/x86_64/webkitgtk-6.0/) 依赖。原生窗口动态加载 gdk-pixbuf2 等系统库，只看 ELF 直接依赖会漏项。KDE 6 代理设置用 kconfig 和 dbus，GNOME 用 glib2 的 gsettings 及 [gsettings-system-schemas](https://archlinux.org/packages/extra/any/gsettings-system-schemas/files/) 提供的代理设置定义。特权服务按需使用 polkit 和 systemd，打包过程不会启用服务。

**本地重新生成** 在匹配稳定标签的源码根目录准备 `publish/SHA256SUMS`，使用空的输出目录。在已有 Python 和 makepkg 的环境运行以下命令，只生成文件。提交前按官方格式在配方顶部补充维护者信息。

```bash
BUILD_AUR=true YUME_VERSION="$(python3 scripts/version.py)" python3 scripts/release/manifests.py
mkdir -p build/aur
cp distribution/PKGBUILD build/aur/
(cd build/aur && makepkg --printsrcinfo > .SRCINFO)
```

**首次审核** 进入上面的 `build/aur` 目录，或解压同一次发布的 `yumebox-bin` 产物后进入配方目录。检查维护者行、版本、来源和校验值。在干净的 x86_64 Arch 环境中以普通用户执行以下命令。联网验证时使用空的源码缓存，构建前备齐依赖。

```bash
makepkg --verifysource
makepkg --printsrcinfo | diff -u .SRCINFO -
makepkg --cleanbuild --nosign
namcap PKGBUILD yumebox-bin-*.pkg.tar.zst
```

CI 在断网容器中运行 [makepkg](https://man.archlinux.org/man/makepkg.8.en)，解开生成的包，检查命令软链接、内核、桌面入口和图标，并把 `.SRCINFO` 中的版本、架构、来源和摘要与发布清单核对。容器使用 `--nodeps`，另需在 Arch 上验证依赖解析、实际启动、Geo 读取、升级和卸载。模板或依赖调整后使用 `makepkg --printsrcinfo > .SRCINFO` [重新生成元数据](https://wiki.archlinux.org/title/.SRCINFO)。同一个上游版本只修打包规则时递增 `pkgrel` 并单独审核，自动发布仅接受更新的上游版本或完全相同的重跑。

**提交范围** 审核后只把 `PKGBUILD` 与 `.SRCINFO` 提交到 AUR 包仓库的 `master` 分支。保留压缩包、编译结果和密钥在仓库之外。启用 `PUBLISH_AUR` 后，工作流会核对 GitHub 最新正式版的标签、附件地址、上传状态和摘要，缺失或不符时停止。自动提交用公开的 `AUR_NAME` 和 `AUR_EMAIL`，配方头注释会混淆邮箱，Git 提交仍会公开邮箱。

| 开关 | 首次准备 | 发布行为 |
| --- | --- | --- |
| `PUBLISH_AUR` | 用 AUR 维护账号登记 CI 专用 SSH 公钥，Secret `AUR_SSH_KEY` 配套，变量 `AUR_NAME` 和 `AUR_EMAIL` 用作公开提交身份，`AUR_KNOWN_HOSTS` 填经 [AUR 官网](https://aur.archlinux.org/) 指纹核对的完整 known_hosts 行 | 用 GitHub Ubuntu 运行器自带的 SSH 客户端推送 `yumebox-bin` 的打包规则。须使用该客户端支持的独立部署密钥。已存在的包须有维护权。 |
