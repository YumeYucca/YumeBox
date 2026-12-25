<div align="center">
  <img src="Yume.png" width="80" height="80" alt="">

# YumeBox

**高性能なプロキシを、美しい UI で。**

**[ダウンロード](https://yumebox.yumeyuka.moe/ja/download)** · [Android 版ガイド](https://yumebox.yumeyuka.moe/ja/guide/quickstart) · [デスクトップ版ガイド](https://yumebox.yumeyuka.moe/ja/guide/desktop) · [更新履歴](https://yumebox.yumeyuka.moe/ja/update/history)

[English](../README.md) · [简体中文](README_ZH.md) · **日本語** · [Русский](README_RU.md)

</div>

![YumeBox の macOS 版と Android 版の画面](preview.png)

## 高速に動作する仕組み

Android 版では、独立したプロセスで動くネイティブバイナリがトラフィックを転送します。`VpnService` が仮想ネットワークインターフェースを作成し、そのファイル記述子をプロキシコアに渡すと、コアが直接パケットを読み書きします。TUN モードではコア自身が仮想インターフェースの作成とルーティングの設定を行い、eBPF モードでは Linux カーネル内の eBPF プログラムがトラフィックを転送先に振り分けます。どのモードでもパケットごとに JVM を経由する必要がなく、余分なデータコピーやコンテキストスイッチに伴う遅延と CPU 負荷を抑えます。

YumeBox 独自のシェルは、共通のバイナリインターフェース（ABI）を介してプロキシコアを読み込みます。Mihomo の各ブランチや Concord、clash-rs、meow-rs などの Rust 実装の違いはアダプターが吸収するため、クライアント側でコアごとに転送処理を実装する必要はありません。

## 安定して動作する仕組み

Android 版では、プロキシコアとクライアントが別々のプロセスで動作します。コアがクラッシュすると転送は中断しますが、クライアントは動作を続けられます。コアのプロセスが終了すると、OS がメモリを回収し、そのプロセスのファイル記述子を閉じます。

`VpnService` モードでは、クライアントがコアのプロセスを定期的に監視し、異常終了を確認すると VPN セッションを終了してエラーを記録します。TUN モードと eBPF モードでは、コアは root 権限を持つ独立したデーモンとして動作します。クライアントの再起動後もデーモンが稼働していれば、コアを再起動せずに再接続し、既存のセッションの管理を再開できます。

| 対応 OS | リリース | 主な機能 |
| --- | --- | --- |
| [Android 13 以降 · ARM64](../android/) | 安定版 | コアの切り替え、アプリ別のルーティング、Wi-Fi に応じた自動起動・停止 |
| [Windows · macOS · Linux](../desktop/) | プレビュー版 | システムプロキシ、TUN モード、接続ごとのルールと経路の表示 |

YumeBox はプロキシサーバーやサブスクリプションを提供していません。

---

[ビルドガイド](https://yumebox.yumeyuka.moe/ja/guide/build) · [貢献ガイド](../CONTRIBUTING.md) · [問題の報告](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe)

[AGPL-3.0](../LICENSE) · [プライバシーポリシー](../PRIVACY_POLICY.md) · [サードパーティライセンス](ThirdParty.md)
