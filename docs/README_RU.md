<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**Быстрый прокси. Чистый дизайн.**

[![В каталоге Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/yumebox)

**[Скачать](https://yumebox.yumeyuka.moe/ru/download)** · [Установка и обновление](https://yumebox.yumeyuka.moe/ru/guide/install) · [История версий](https://yumebox.yumeyuka.moe/ru/update/history) · [OpenWrt](https://yumebox.yumeyuka.moe/ru/guide/install#openwrt) · [Политика подписи кода](../CODE_SIGNING.md "Code signing policy")

[English](../README.md) · [简体中文](README_ZH.md) · [日本語](README_JA.md) · **Русский**

</div>

![Интерфейс YumeBox на macOS и Android](preview.png)

Нативный интерфейс YumeBox для Windows, macOS и Linux создан с помощью [MyGo](https://github.com/egoist/mygo). Приложение вошло в каталог [Awesome MyGo](https://awesomemygo.dev/apps/yumebox).

## Быстрая установка

- [![Android APK](https://img.shields.io/badge/Android-APK-27854a?logo=android&logoColor=white)](https://update.yumebox.yumeyuka.moe/api/downloads?channel=stable&platform=android&arch=arm64&format=apk&output=redirect) Android 13 и новее на ARM64. Нажмите на значок, скачайте APK и откройте его для установки.
- [![Windows EXE / ZIP](https://img.shields.io/badge/Windows-EXE%20%7C%20ZIP-0078D4)](https://yumebox.yumeyuka.moe/ru/guide/download#windows) Выберите x64 или ARM64. Запустите EXE или распакуйте переносную версию из ZIP.
- [![macOS DMG / PKG](https://img.shields.io/badge/macOS-DMG%20%7C%20PKG-555555?logo=apple&logoColor=white)](https://yumebox.yumeyuka.moe/ru/guide/download#macos) Откройте DMG для Apple silicon или Intel и перетащите YumeBox в «Программы». Пакеты не прошли нотариальное заверение Apple.
- [![Linux DEB / RPM / AppImage](https://img.shields.io/badge/Linux-DEB%20%7C%20RPM%20%7C%20AppImage-B65300?logo=linux&logoColor=white)](https://yumebox.yumeyuka.moe/ru/guide/download#linux) Поддерживаются x64 и ARM64. Скрипт ниже подберёт пакет для вашего дистрибутива.
- [![OpenWrt opkg / apk](https://img.shields.io/badge/OpenWrt-opkg%20%7C%20apk-0072A5?logo=openwrt&logoColor=white)](https://yumebox.yumeyuka.moe/ru/guide/download#openwrt) Выберите архив для своей архитектуры и прошивки (24.10, 25.12 или SNAPSHOT). После установки откройте «Службы → YumeBox» в LuCI.
- [![Web](https://img.shields.io/badge/Web-Dashboard-6253BD?logo=webassembly&logoColor=white)](https://yumeyucca.github.io/YumeBox/webpage/) Подключитесь к работающему контроллеру Mihomo в браузере. Устанавливать клиент не нужно. [Скачать ZIP для своего сервера](https://yumebox.yumeyuka.moe/ru/guide/download#web)

> [!NOTE]
> По умолчанию команды устанавливают стабильную версию. Если для вашей системы её ещё нет, скачайте вручную [сборку Nightly](https://yumebox.yumeyuka.moe/ru/guide/download?channel=nightly).

<details>
<summary><strong>Windows</strong> · Автоматическая установка (PowerShell)</summary>

Выполните эту команду в PowerShell для установки от имени текущего пользователя.

```powershell
irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex
```

</details>

<details>
<summary><strong>macOS</strong> · Автоматическая установка (Terminal)</summary>

Запустите команду в Терминале. Скрипт выберет PKG для вашего Mac и установит приложение в `/Applications`.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

</details>

<details>
<summary><strong>Linux</strong> · Автоматическая установка (Shell)</summary>

Выполните команду в терминале от имени обычного пользователя. Скрипт выберет DEB, RPM или AppImage с учётом дистрибутива и архитектуры.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

</details>

<details>
<summary><strong>OpenWrt</strong> · Автоматическая установка (SSH)</summary>

Подключитесь к маршрутизатору по SSH как root. Команда установит пакеты без добавления репозитория.

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  ash -c "$installer" yumebox-install --archive
```

Для обновления из подписанного репозитория замените `--archive` на `--feed-only`, затем установите `luci-app-yumebox` в LuCI.

</details>

## Спонсоры

Благодарим **Fengdu API Hub** за предоставление проекту токенов для работы с ИИ! **Попробовать →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## Быстрая установка

### Android

На устройстве ARM64 с Android 13 или новее [скачайте APK](https://update.yumebox.yumeyuka.moe/api/downloads?platform=android&output=redirect) и откройте его для установки.

### Windows

**Вручную** — [скачайте пакет для x64 или ARM64](https://yumebox.yumeyuka.moe/ru/guide/download#windows) и запустите EXE. Для переносной версии распакуйте ZIP целиком.

**Или через PowerShell** — выполните команду для установки от имени текущего пользователя.

```powershell
irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex
```

### macOS

**Вручную** — [скачайте DMG для Apple silicon или Intel](https://yumebox.yumeyuka.moe/ru/guide/download#macos), откройте его и перетащите YumeBox в «Программы».

**Или через Терминал** — скрипт выберет PKG для вашего Mac и установит приложение в `/Applications`.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

Пакеты для macOS не прошли нотариальное заверение Apple.

### Linux

**С помощью скрипта** — выполните команду от имени обычного пользователя. Скрипт выберет DEB, RPM или AppImage в зависимости от дистрибутива и архитектуры.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  sh -c "$installer" yumebox-install
```

**Или вручную** — [скачайте пакет Linux для x64 или ARM64](https://yumebox.yumeyuka.moe/ru/guide/download#linux).

### OpenWrt

Поддерживаются 24.10, 25.12 и SNAPSHOT. После установки откройте «Службы → YumeBox» в LuCI.

**Через SSH** — войдите на маршрутизатор как `root` и выполните команду. Пакеты установятся без добавления репозитория.

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) &&
  ash -c "$installer" yumebox-install --archive
```

**Или вручную** — [скачайте архив для своей прошивки и архитектуры](https://yumebox.yumeyuka.moe/ru/guide/download#openwrt) и следуйте [инструкции по установке без сети](https://yumebox.yumeyuka.moe/ru/guide/install#openwrt).

Чтобы использовать подписанный репозиторий, замените в команде выше `--archive` на `--feed-only`, затем установите `luci-app-yumebox` в LuCI.

### Web

[Открыть веб-панель](https://yumeyucca.github.io/YumeBox/webpage/) · [Скачать ZIP для своего сервера](https://yumebox.yumeyuka.moe/ru/guide/download#web)

Подключитесь к работающему контроллеру Mihomo в браузере. Устанавливать клиент не нужно.

## Как YumeBox снижает нагрузку при передаче трафика

На Android трафик пересылает нативная программа в отдельном процессе. Служба `VpnService` создаёт виртуальный сетевой интерфейс и передаёт его файловый дескриптор ядру прокси, которое напрямую читает и записывает пакеты. В режиме TUN ядро прокси само создаёт интерфейс и настраивает маршрутизацию. В режиме eBPF трафик перенаправляет программа, выполняемая в ядре Linux. Во всех трёх режимах пакеты идут в обход JVM. Меньше копирований данных и переключений контекста означает меньшие задержки и меньшую нагрузку на процессор.

Собственная оболочка YumeBox загружает ядра прокси через единый двоичный интерфейс (ABI). Адаптеры учитывают различия между ветками Mihomo и реализациями на Rust, такими как Concord, clash-rs и meow-rs. Поэтому клиенту не нужна отдельная логика пересылки для каждого ядра.

## Как YumeBox сохраняет стабильность

На Android ядро прокси и клиент работают в разных процессах. При сбое ядра передача трафика прерывается, но клиент может продолжать работу. Когда процесс ядра завершается, система освобождает его память и закрывает файловые дескрипторы.

В режиме `VpnService` клиент периодически проверяет состояние процесса ядра. Если процесс действительно завершился аварийно, клиент закрывает сеанс VPN и регистрирует ошибку. В режимах TUN и eBPF ядро работает как отдельный демон с правами root. Если после перезапуска клиента демон всё ещё работает, клиент может снова подключиться к нему и продолжить управление сеансом без перезапуска ядра.
