<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**Быстрый прокси. Чистый дизайн.**

<a href="https://awesomemygo.dev/apps/yumebox"><img src="https://awesomemygo.dev/badge.svg" height="20" alt="В каталоге Awesome MyGo"></a>&nbsp;<a href="https://app.codacy.com/gh/YumeYucca/YumeBox/dashboard?utm_source=gh&amp;utm_medium=referral&amp;utm_content=&amp;utm_campaign=Badge_grade"><img src="https://app.codacy.com/project/badge/Grade/731d810dd0f6423bb61b7c140653bc32" height="20" alt="Codacy Badge"></a>

**[Скачать](https://yumebox.yumeyuka.moe/ru/download)** · [История версий](https://yumebox.yumeyuka.moe/ru/update/history)

[Более 21 000 скачиваний APK на GitHub](https://github.com/YumeYucca/YumeBox/releases) · [Подтверждение происхождения сборок APK](https://github.com/YumeYucca/YumeBox/attestations)

[English](../README.md) · [简体中文](README_ZH.md) · [日本語](README_JA.md) · **Русский**

</div>

![Интерфейс YumeBox на macOS и Android](preview.png)

Нативный интерфейс YumeBox для Windows, macOS и Linux создан с помощью [MyGo](https://github.com/egoist/mygo). Приложение вошло в каталог [Awesome MyGo](https://awesomemygo.dev/apps/yumebox).

## Спонсоры

Благодарим **Fengdu API Hub** за предоставление проекту токенов для работы с ИИ! **Попробовать →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## Как YumeBox снижает нагрузку при передаче трафика

На Android трафик пересылает нативная программа в отдельном процессе. Служба `VpnService` создаёт виртуальный сетевой интерфейс и передаёт его файловый дескриптор ядру прокси, которое напрямую читает и записывает пакеты. В режиме TUN ядро прокси само создаёт интерфейс и настраивает маршрутизацию. В режиме eBPF трафик перенаправляет программа, выполняемая в ядре Linux. Во всех трёх режимах пакеты идут в обход JVM. Меньше копирований данных и переключений контекста означает меньшие задержки и меньшую нагрузку на процессор.

Собственная оболочка YumeBox загружает ядра прокси через единый двоичный интерфейс (ABI). Адаптеры учитывают различия между ветками Mihomo и реализациями на Rust, такими как Concord, clash-rs и meow-rs. Поэтому клиенту не нужна отдельная логика пересылки для каждого ядра.

## Как YumeBox сохраняет стабильность

На Android ядро прокси и клиент работают в разных процессах. При сбое ядра передача трафика прерывается, но клиент может продолжать работу. Когда процесс ядра завершается, система освобождает его память и закрывает файловые дескрипторы.

В режиме `VpnService` клиент периодически проверяет состояние процесса ядра. Если процесс действительно завершился аварийно, клиент закрывает сеанс VPN и регистрирует ошибку. В режимах TUN и eBPF ядро работает как отдельный демон с правами root. Если после перезапуска клиента демон всё ещё работает, клиент может снова подключиться к нему и продолжить управление сеансом без перезапуска ядра.
