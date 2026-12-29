<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**高性能なプロキシを、美しい UI で。**

プロファイルは、あなたとコアの間の約束です。一行のルールと画面上のスイッチが、同じ選択を表すこともあります。端末ごとに画面が変わっても、約束の意味は変わるべきではありません。

[![Awesome MyGo に掲載](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/yumebox)

**[ダウンロード](https://yumebox.yumeyuka.moe/ja/download)** · [インストールと更新](https://yumebox.yumeyuka.moe/ja/guide/install) · [更新履歴](https://yumebox.yumeyuka.moe/ja/update/history) · [OpenWrt](https://yumebox.yumeyuka.moe/ja/guide/install#openwrt) · [コード署名ポリシー](../CODE_SIGNING.md "Code signing policy")

[English](../README.md) · [简体中文](README_ZH.md) · **日本語** · [Русский](README_RU.md)

</div>

![YumeBox の macOS 版と Android 版の画面](preview.png)

YumeBox の Windows・macOS・Linux 版は、ネイティブ UI の構築に [MyGo](https://github.com/egoist/mygo) を使用しています。[Awesome MyGo](https://awesomemygo.dev/apps/yumebox) でも紹介されています。

## スポンサー

本プロジェクトに AI トークンの利用枠をご提供いただいた **Fengdu API Hub** に感謝します！**今すぐ試す →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## インストール方法

インストールスクリプトは最初に安定版を探します。対応する安定版がない場合は、`y` を入力するとテスト用の Nightly 版をインストールし、Enter だけを押すと中止します。

### Android

Android 13 以降の ARM64 端末で [APK をダウンロード](https://update.yumebox.yumeyuka.moe/api/downloads?platform=android&output=redirect)し、開いてインストールします。

### Windows

**手動でインストール**　[x64 または ARM64 用のパッケージをダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#windows)し、EXE を実行します。ポータブル版は ZIP をすべて展開します。

**PowerShell またはコマンドプロンプト**　次のコマンドで現在のユーザー向けにインストールします。

```powershell
powershell.exe -NoProfile -Command "irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex"
```

リポジトリをクローンした場合は、ルートで `.\install.cmd` を実行します。`.\install.cmd -Nightly -VerifyOnly` は Nightly 版のダウンロードと検証だけを行います。

### macOS

**手動でインストール**　[Apple シリコンまたは Intel 用の DMG をダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#macos)して開き、YumeBox を「アプリケーション」にドラッグします。

**またはターミナルでインストール**　Mac に合った PKG を自動で選択し、`/Applications` にインストールします。

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) && sh -c "$installer" yumebox-install
```

macOS 用パッケージは Apple の公証を受けていません。

### Linux

**スクリプトでインストール**　一般ユーザーで次のコマンドを実行します。ディストリビューションとアーキテクチャに応じて DEB、RPM、AppImage を自動選択します。

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) && sh -c "$installer" yumebox-install
```

**または手動でインストール**　[x64 または ARM64 用の Linux パッケージをダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#linux)します。

### OpenWrt

24.10、25.12、SNAPSHOT に対応しています。インストール後は LuCI の「サービス → YumeBox」から起動します。

**SSH でインストール**　ルーターに `root` としてログインし、次のコマンドを実行します。フィードは追加されません。

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) && ash -c "$installer" yumebox-install --archive
```

**または手動でインストール**　[ファームウェアと CPU に合うアーカイブをダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#openwrt)し、[オフラインインストールの手順](https://yumebox.yumeyuka.moe/ja/guide/install#openwrt)に従ってください。

署名付きフィードを使う場合は上のコマンドの `--archive` を `--feed-only` に置き換えて実行し、LuCI で `luci-app-yumebox` をインストールします。

### Web

[Web ダッシュボードを開く](https://yumeyucca.github.io/YumeBox/webpage/) · [セルフホスト用 ZIP をダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#web)

ブラウザーから起動済みの Mihomo コントローラーに接続します。クライアントのインストールは不要です。

## インストール方法

### Android

Android 13 以降の ARM64 端末で [APK をダウンロード](https://update.yumebox.yumeyuka.moe/api/downloads?platform=android&output=redirect)し、開いてインストールします。

### Windows

**手動でインストール**　[x64 または ARM64 用のパッケージをダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#windows)し、EXE を実行します。ポータブル版は ZIP をすべて展開します。

**または PowerShell でインストール**　次のコマンドを実行すると、現在のユーザー向けにインストールされます。

```powershell
irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex
```

### macOS

**手動でインストール**　[Apple シリコンまたは Intel 用の DMG をダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#macos)して開き、YumeBox を「アプリケーション」にドラッグします。

**またはターミナルでインストール**　Mac に合った PKG を自動で選択し、`/Applications` にインストールします。

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

macOS 用パッケージは Apple の公証を受けていません。

### Linux

**スクリプトでインストール**　一般ユーザーで次のコマンドを実行します。ディストリビューションとアーキテクチャに応じて DEB、RPM、AppImage を自動選択します。

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

**または手動でインストール**　[x64 または ARM64 用の Linux パッケージをダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#linux)します。

### OpenWrt

24.10、25.12、SNAPSHOT に対応しています。インストール後は LuCI の「サービス → YumeBox」から起動します。

**SSH でインストール**　ルーターに `root` としてログインし、次のコマンドを実行します。フィードは追加されません。

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  ash -c "$installer" yumebox-install --archive
```

**または手動でインストール**　[ファームウェアと CPU に合うアーカイブをダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#openwrt)し、[オフラインインストールの手順](https://yumebox.yumeyuka.moe/ja/guide/install#openwrt)に従ってください。

署名付きフィードを使う場合は上のコマンドの `--archive` を `--feed-only` に置き換えて実行し、LuCI で `luci-app-yumebox` をインストールします。

### Web

[Web ダッシュボードを開く](https://yumeyucca.github.io/YumeBox/webpage/) · [セルフホスト用 ZIP をダウンロード](https://yumebox.yumeyuka.moe/ja/guide/download#web)

ブラウザーから起動済みの Mihomo コントローラーに接続します。クライアントのインストールは不要です。

## 高速に動作する仕組み

Android 版では、独立したプロセスで動くネイティブバイナリがトラフィックを転送します。`VpnService` が仮想ネットワークインターフェースを作成し、そのファイル記述子をプロキシコアに渡すと、コアが直接パケットを読み書きします。TUN モードではコア自身が仮想インターフェースの作成とルーティングの設定を行い、eBPF モードでは Linux カーネル内の eBPF プログラムがトラフィックを転送先に振り分けます。どのモードでもパケットごとに JVM を経由する必要がなく、余分なデータコピーやコンテキストスイッチに伴う遅延と CPU 負荷を抑えます。

YumeBox 独自のシェルは、共通のバイナリインターフェース（ABI）を介してプロキシコアを読み込みます。Mihomo の各ブランチや Concord、clash-rs、meow-rs などの Rust 実装の違いはアダプターが吸収するため、クライアント側でコアごとに転送処理を実装する必要はありません。

## 安定して動作する仕組み

Android 版では、プロキシコアとクライアントが別々のプロセスで動作します。コアがクラッシュすると転送は中断しますが、クライアントは動作を続けられます。コアのプロセスが終了すると、OS がメモリを回収し、そのプロセスのファイル記述子を閉じます。

`VpnService` モードでは、クライアントがコアのプロセスを定期的に監視し、異常終了を確認すると VPN セッションを終了してエラーを記録します。TUN モードと eBPF モードでは、コアは root 権限を持つ独立したデーモンとして動作します。クライアントの再起動後もデーモンが稼働していれば、コアを再起動せずに再接続し、既存のセッションの管理を再開できます。
