<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**高性能なプロキシを、美しい UI で。**

<a href="https://awesomemygo.dev/apps/yumebox"><img src="https://awesomemygo.dev/badge.svg" height="20" alt="Awesome MyGo に掲載"></a>&nbsp;<a href="https://app.codacy.com/gh/YumeYucca/YumeBox/dashboard?utm_source=gh&amp;utm_medium=referral&amp;utm_content=&amp;utm_campaign=Badge_grade"><img src="https://app.codacy.com/project/badge/Grade/731d810dd0f6423bb61b7c140653bc32" height="20" alt="Codacy Badge"></a>

**[ダウンロード](https://yumebox.yumeyuka.moe/ja/download)** · [更新履歴](https://yumebox.yumeyuka.moe/ja/update/history)

[GitHub で APK を累計 21,000 回以上ダウンロード](https://github.com/YumeYucca/YumeBox/releases) · [APK のビルド来歴証明](https://github.com/YumeYucca/YumeBox/attestations)

[English](../README.md) · [简体中文](README_ZH.md) · **日本語** · [Русский](README_RU.md)

</div>

![YumeBox の macOS 版と Android 版の画面](preview.png)

YumeBox の Windows・macOS・Linux 版は、ネイティブ UI の構築に [MyGo](https://github.com/egoist/mygo) を使用しています。[Awesome MyGo](https://awesomemygo.dev/apps/yumebox) でも紹介されています。

## スポンサー

本プロジェクトに AI トークンの利用枠をご提供いただいた **Fengdu API Hub** に感謝します！**今すぐ試す →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## 高速に動作する仕組み

Android 版では、独立したプロセスで動くネイティブバイナリがトラフィックを転送します。`VpnService` が仮想ネットワークインターフェースを作成し、そのファイル記述子をプロキシコアに渡すと、コアが直接パケットを読み書きします。TUN モードではコア自身が仮想インターフェースの作成とルーティングの設定を行い、eBPF モードでは Linux カーネル内の eBPF プログラムがトラフィックを転送先に振り分けます。どのモードでもパケットごとに JVM を経由する必要がなく、余分なデータコピーやコンテキストスイッチに伴う遅延と CPU 負荷を抑えます。

YumeBox 独自のシェルは、共通のバイナリインターフェース（ABI）を介してプロキシコアを読み込みます。Mihomo の各ブランチや Concord、clash-rs、meow-rs などの Rust 実装の違いはアダプターが吸収するため、クライアント側でコアごとに転送処理を実装する必要はありません。

## 安定して動作する仕組み

Android 版では、プロキシコアとクライアントが別々のプロセスで動作します。コアがクラッシュすると転送は中断しますが、クライアントは動作を続けられます。コアのプロセスが終了すると、OS がメモリを回収し、そのプロセスのファイル記述子を閉じます。

`VpnService` モードでは、クライアントがコアのプロセスを定期的に監視し、異常終了を確認すると VPN セッションを終了してエラーを記録します。TUN モードと eBPF モードでは、コアは root 権限を持つ独立したデーモンとして動作します。クライアントの再起動後もデーモンが稼働していれば、コアを再起動せずに再接続し、既存のセッションの管理を再開できます。
