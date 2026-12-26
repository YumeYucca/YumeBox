<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**高性能なプロキシを、美しい UI で。**

<p>
  <a href="https://github.com/YumeYucca/YumeBox/stargazers"><img src="https://img.shields.io/github/stars/YumeYucca/YumeBox?style=flat-square&amp;logo=github&amp;label=Stars&amp;labelColor=24262b&amp;color=936116" height="20" alt="GitHub のスター数"></a>
  <a href="https://github.com/YumeYucca/YumeBox/releases/latest"><img src="https://img.shields.io/github/v/release/YumeYucca/YumeBox?style=flat-square&amp;label=Release&amp;labelColor=24262b&amp;color=256382&amp;sort=date" height="20" alt="GitHub の最新リリース"></a>
  <a href="https://awesomemygo.dev/apps/yumebox"><img src="https://awesomemygo.dev/badge.svg" height="20" alt="Awesome MyGo に掲載"></a>
</p>

**[ダウンロード](https://yumebox.yumeyuka.moe/ja/download)** · [更新履歴](https://yumebox.yumeyuka.moe/ja/update/history)

[English](../README.md) · [简体中文](README_ZH.md) · **日本語** · [Русский](README_RU.md)

</div>

![YumeBox の macOS 版と Android 版の画面](preview.png)

## スポンサー

本プロジェクトに AI トークンの利用枠をご提供いただいた **Fengdu API Hub** に感謝します！**今すぐ試す →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## 高速に動作する仕組み

Android 版では、独立したプロセスで動くネイティブバイナリがトラフィックを転送します。`VpnService` が仮想ネットワークインターフェースを作成し、そのファイル記述子をプロキシコアに渡すと、コアが直接パケットを読み書きします。TUN モードではコア自身が仮想インターフェースの作成とルーティングの設定を行い、eBPF モードでは Linux カーネル内の eBPF プログラムがトラフィックを転送先に振り分けます。どのモードでもパケットごとに JVM を経由する必要がなく、余分なデータコピーやコンテキストスイッチに伴う遅延と CPU 負荷を抑えます。

YumeBox 独自のシェルは、共通のバイナリインターフェース（ABI）を介してプロキシコアを読み込みます。Mihomo の各ブランチや Concord、clash-rs、meow-rs などの Rust 実装の違いはアダプターが吸収するため、クライアント側でコアごとに転送処理を実装する必要はありません。

## 安定して動作する仕組み

Android 版では、プロキシコアとクライアントが別々のプロセスで動作します。コアがクラッシュすると転送は中断しますが、クライアントは動作を続けられます。コアのプロセスが終了すると、OS がメモリを回収し、そのプロセスのファイル記述子を閉じます。

`VpnService` モードでは、クライアントがコアのプロセスを定期的に監視し、異常終了を確認すると VPN セッションを終了してエラーを記録します。TUN モードと eBPF モードでは、コアは root 権限を持つ独立したデーモンとして動作します。クライアントの再起動後もデーモンが稼働していれば、コアを再起動せずに再接続し、既存のセッションの管理を再開できます。
