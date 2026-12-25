<div align="center">
  <img src="Yume.png" width="80" height="80" alt="">

# YumeBox

**Быстрый прокси. Чистый дизайн.**

На Android в режимах VpnService, TUN и eBPF трафик обрабатывает нативное ядро в отдельном процессе. Пакеты идут в обход JVM, а при завершении процесса система освобождает память ядра. Через единый интерфейс подключаются разные ветки и форки Mihomo, а также ядра на Rust, включая Concord, clash-rs и meow-rs.

**[Скачать](https://yumebox.yumeyuka.moe/ru/download)** · [Руководство для Android](https://yumebox.yumeyuka.moe/ru/guide/quickstart) · [Руководство для ПК](https://yumebox.yumeyuka.moe/ru/guide/desktop) · [История версий](https://yumebox.yumeyuka.moe/ru/update/history)

[English](../README.md) · [简体中文](README_ZH.md) · [日本語](README_JA.md) · **Русский**

</div>

![Интерфейс YumeBox на macOS и Android](preview.png)

| Платформа | Версия | Основные функции |
| --- | --- | --- |
| [Android 13+ · ARM64](../android/) | Стабильная | Смена ядра, маршрутизация по приложениям и автозапуск VPN в зависимости от сети Wi-Fi |
| [Windows · macOS · Linux](../desktop/) | Предварительная | Системный прокси, режим TUN и просмотр маршрутов соединений |

YumeBox не предоставляет прокси-серверы или подписки.

---

[Сборка из исходного кода](https://yumebox.yumeyuka.moe/ru/guide/build) · [Участие в проекте](../CONTRIBUTING.md) · [Сообщить об ошибке](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe)

[AGPL-3.0](../LICENSE) · [Конфиденциальность](../PRIVACY_POLICY.md) · [Сторонние компоненты и лицензии](ThirdParty.md)
