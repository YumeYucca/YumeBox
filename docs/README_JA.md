# YumeBox

[English](../README.md) · [简体中文](README_ZH.md) · **日本語** · [Русский](README_RU.md)

YumeBox は **Android、Windows、macOS、Linux** に対応するオープンソースのプロキシクライアントです。ノードごとの遅延を比較したり、通信に適用されたルールや経路を調べたりできます。購読 URL または mihomo の YAML ファイルをご用意ください。プロキシサーバーや購読サービスは提供していません。

[ダウンロード](https://yumebox.yumeyuka.moe/ja/download) · [デスクトップ入門](https://yumebox.yumeyuka.moe/ja/guide/desktop) · [Android 入門](https://yumebox.yumeyuka.moe/ja/guide/quickstart) · [更新履歴](https://yumebox.yumeyuka.moe/ja/update/history)

![macOS と Android で接続先、遅延、通信量を表示した YumeBox](preview.png)

## インストール

| OS | パッケージ |
| --- | --- |
| Android 13 以上・ARM64 | [Releases](https://github.com/YumeYucca/YumeBox/releases/latest) または[ミラー](https://download.yumebox.yumeyuka.moe/)から APK を入手します。初回は Geo データを含む `builtin` 版がおすすめです。軽量な `external` 版では別途 Geo データが必要です。 |
| Windows | セットアップ用の EXE を実行するか、ポータブル ZIP をすべて展開します。 |
| macOS | DMG を開き、YumeBox を「アプリケーション」にドラッグします。PKG でもインストールできます。 |
| Linux | DEB、RPM、AppImage、tar.gz を用意しています。GTK 4.14 以上と WebKitGTK 6.0 が必要です。 |

**デスクトップのプレビュー版**は GitHub にログインし、成功した [Nightly ビルド](https://github.com/YumeYucca/YumeBox/actions/workflows/ci-channel.yml) の **Artifacts** から入手します。Intel・AMD の x64 は `amd64`、Apple シリコンなどの ARM64 端末は `arm64` を選びます。

## 最初の接続を確認する

- **デスクトップ**　「プロファイル」に購読 URL を貼り付けて Enter キーを押すか、YAML ファイルをウィンドウにドロップします。「ホーム」で「ルール」を選び、「システムプロキシ」をオンにします。システムプロキシを使わないアプリには TUN を利用できます。
- **Android**　「プロファイル → 購読 → ＋」でリンク、ファイル、QR コードのいずれかを読み込みます。保存したカードで「有効にする」を選び、「ホーム」で「開始」をタップして VPN 接続を許可します。既定の Vpn Service では Root 権限は不要です。

ブラウザーでサイトを開き、「接続」でドメイン名を検索してください。Android の場合は「設定 → 拡張リソース → 接続」を開きます。記録を選ぶとルールとプロキシチェーンを確認できます。`DIRECT` は直接接続です。

## Android の機能

- [アプリ内でコアを切り替える](https://yumebox.yumeyuka.moe/ja/guide/kernel)。Mihomo と Rust 製の Concord、clash-rs、meow-rs に対応します。利用可能なバージョンはアプリ内の一覧で確認できます。
- [VPN を使うアプリの選択](https://yumebox.yumeyuka.moe/ja/guide/access-control)や [Wi-Fi ごとの自動切り替え](https://yumebox.yumeyuka.moe/ja/guide/wifi-automation)ができます。
- [YAML または JavaScript で設定を上書き](https://yumebox.yumeyuka.moe/ja/override/overview)すると、購読を更新しても自分のルールが残ります。

## ソースからビルド

[ビルド手順](https://yumebox.yumeyuka.moe/ja/guide/build)に従い、デスクトップ用には Go 1.27.5、Android 用には専用のパッチを適用した MetaCubeX Go を用意します。リポジトリのルートで対象のコマンドを実行します。

| 対象 | コマンド |
| --- | --- |
| Android デバッグ版、Geo データ同梱 | `python scripts/build.py android --variant debug --builtin` |
| Windows x64 | `python scripts/build.py windows-amd64` |
| Linux x64 | `python scripts/build.py linux-amd64` |
| macOS 両アーキテクチャ | `python scripts/build.py macos` |

Windows・Linux の ARM64 版では `amd64` を `arm64` に変更します。生成先はデスクトップが `desktop/dist/`、Android デバッグ版が `android/output_apk/debug/` です。

## プロジェクト

[Android](../android/) · [デスクトップ](../desktop/) · [ウェブサイト](../website/) · [貢献ガイド](../CONTRIBUTING.md) · [問題の報告](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe) · [プライバシー](../PRIVACY_POLICY.md) · [利用統計](https://analytics.yumebox.yumeyuka.moe/)

本プロジェクトのライセンスは [AGPL-3.0](../LICENSE) です。[サードパーティのライセンス](ThirdParty.md)もご覧ください。
