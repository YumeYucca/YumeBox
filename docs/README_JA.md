<div align="center">
  <img src="Yume.png" width="80" height="80" alt="">

# YumeBox

Android、Windows、macOS、Linux に対応するオープンソースのプロキシクライアント<br>
ノードごとの遅延を比較し、接続ごとに適用されたルールと実際の経路を確認できます。

**[ダウンロード](https://yumebox.yumeyuka.moe/ja/download)** · [Android 版の使い方](https://yumebox.yumeyuka.moe/ja/guide/quickstart) · [デスクトップ版の使い方](https://yumebox.yumeyuka.moe/ja/guide/desktop) · [更新履歴](https://yumebox.yumeyuka.moe/ja/update/history)

[English](../README.md) · [简体中文](README_ZH.md) · **日本語** · [Русский](README_RU.md)

</div>

![現在の接続先、遅延、通信速度を表示する macOS 版と Android 版の YumeBox](preview.png)

## 初めて接続する

購読 URL または mihomo の YAML ファイルをご用意ください。YumeBox はプロキシサーバーや購読サービスを提供していません。

### Android 13 以上・ARM64

[安定版 APK](https://github.com/YumeYucca/YumeBox/releases/latest) は[ミラー](https://download.yumebox.yumeyuka.moe/)からも入手できます。初めての方には Geo データを含む `builtin` 版がおすすめです。軽量な `external` 版では別途 Geo データが必要です。

「プロファイル → 購読 → ＋」から設定を読み込み、カードをタップして「有効にする」を選びます。ホームで「開始」をタップし、VPN 接続を許可します。標準設定では root 権限は不要です。

### Windows・macOS・Linux

GitHub にログインし、成功した [Nightly ビルド](https://github.com/YumeYucca/YumeBox/actions/workflows/ci-channel.yml) の **Artifacts** からプレビュー版をダウンロードします。Intel・AMD の x64 なら `amd64`、Apple シリコンなどの ARM64 なら `arm64` を選びます。

「プロファイル」で購読 URL を貼り付けて Enter キーを押すか、YAML ファイルをウィンドウにドロップします。ホームで「ルール」を選び、「システムプロキシ」をオンにします。システムプロキシを使わないアプリには TUN をお試しください。

## プロキシを変更しても直接接続になるのはなぜ？

ブラウザーでサイトを開き、「接続」でドメイン名を検索します。Android では「設定 → 拡張リソース → 接続」を開きます。通信が終わっている場合は、デスクトップ版では「終了」、Android 版では「終了済み」に切り替えてください。

[デスクトップ版の画面例](../website/images/showcase/connections.webp)では、`i0.hdslb.com` への通信に `domestic_cdn_non_ip` というルールセットが適用されています。プロキシチェーンの `DIRECT → CNCDN` は、`CNCDN` グループで直接接続が選ばれたことを示しています。経路を変えるには、まず「プロキシ」でこのグループの設定を確認してください。

## Android 版のカスタマイズ

- アプリを再インストールせずに、Mihomo、Concord、clash-rs、meow-rs の間で[コアを切り替えられます](https://yumebox.yumeyuka.moe/ja/guide/kernel)。
- [VPN を使うアプリを選んだり](https://yumebox.yumeyuka.moe/ja/guide/access-control)、[自宅の Wi-Fi に接続したら VPN を停止し、離れたら再開するよう設定したり](https://yumebox.yumeyuka.moe/ja/guide/wifi-automation)できます。
- [YAML または JavaScript で設定を上書き](https://yumebox.yumeyuka.moe/ja/override/overview)すると、購読を更新しても独自のルールが残ります。

## プロジェクト

**ソースコード**　[Android](../android/) · [デスクトップ](../desktop/) · [ウェブサイト](../website/) · [ビルド手順](https://yumebox.yumeyuka.moe/ja/guide/build)

[貢献ガイド](../CONTRIBUTING.md) · [問題の報告](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe) · [プライバシー](../PRIVACY_POLICY.md) · [利用統計](https://analytics.yumebox.yumeyuka.moe/)

[AGPL-3.0](../LICENSE) · [サードパーティのライセンス](ThirdParty.md)
