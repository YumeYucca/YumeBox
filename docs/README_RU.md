<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**Быстрый прокси. Чистый дизайн.**

<p>
  <a href="https://github.com/YumeYucca/YumeBox/stargazers"><img src="https://img.shields.io/github/stars/YumeYucca/YumeBox?style=flat-square&amp;logo=github&amp;label=Stars&amp;labelColor=24262b&amp;color=936116" height="20" alt="Звёзды на GitHub"></a>
  <a href="https://github.com/YumeYucca/YumeBox/releases/latest"><img src="https://img.shields.io/github/v/release/YumeYucca/YumeBox?style=flat-square&amp;label=Release&amp;labelColor=24262b&amp;color=256382&amp;sort=date" height="20" alt="Последний релиз на GitHub"></a>
  <a href="https://awesomemygo.dev/apps/yumebox"><img src="https://awesomemygo.dev/badge.svg" height="20" alt="В каталоге Awesome MyGo"></a>
</p>

**[Скачать](https://yumebox.yumeyuka.moe/ru/download)** · [История версий](https://yumebox.yumeyuka.moe/ru/update/history)

[English](../README.md) · [简体中文](README_ZH.md) · [日本語](README_JA.md) · **Русский**

</div>

![Интерфейс YumeBox на macOS и Android](preview.png)

## Спонсоры

Благодарим **Fengdu API Hub** за предоставление проекту токенов для работы с ИИ! **Попробовать →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## Как YumeBox снижает нагрузку при передаче трафика

На Android трафик пересылает нативная программа в отдельном процессе. Служба `VpnService` создаёт виртуальный сетевой интерфейс и передаёт его файловый дескриптор ядру прокси, которое напрямую читает и записывает пакеты. В режиме TUN ядро прокси само создаёт интерфейс и настраивает маршрутизацию. В режиме eBPF трафик перенаправляет программа, выполняемая в ядре Linux. Во всех трёх режимах пакеты идут в обход JVM. Меньше копирований данных и переключений контекста означает меньшие задержки и меньшую нагрузку на процессор.

Собственная оболочка YumeBox загружает ядра прокси через единый двоичный интерфейс (ABI). Адаптеры учитывают различия между ветками Mihomo и реализациями на Rust, такими как Concord, clash-rs и meow-rs. Поэтому клиенту не нужна отдельная логика пересылки для каждого ядра.

## Как YumeBox сохраняет стабильность

На Android ядро прокси и клиент работают в разных процессах. При сбое ядра передача трафика прерывается, но клиент может продолжать работу. Когда процесс ядра завершается, система освобождает его память и закрывает файловые дескрипторы.

В режиме `VpnService` клиент периодически проверяет состояние процесса ядра. Если процесс действительно завершился аварийно, клиент закрывает сеанс VPN и регистрирует ошибку. В режимах TUN и eBPF ядро работает как отдельный демон с правами root. Если после перезапуска клиента демон всё ещё работает, клиент может снова подключиться к нему и продолжить управление сеансом без перезапуска ядра.
