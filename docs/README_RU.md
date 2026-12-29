<div align="center">
  <img src="Yume.svg" width="96" height="96" alt="">

# YumeBox

**Быстрый прокси. Чистый дизайн.**

Профиль — это соглашение между вами и ядром. Одно и то же решение можно выразить строкой в файле правил или положением переключателя на экране. Интерфейс может меняться от устройства к устройству, а смысл соглашения должен оставаться прежним.

[![В каталоге Awesome MyGo](https://awesomemygo.dev/badge.svg)](https://awesomemygo.dev/apps/yumebox)

**[Скачать](https://yumebox.yumeyuka.moe/ru/download)** · [Установка и обновление](https://yumebox.yumeyuka.moe/ru/guide/install) · [История версий](https://yumebox.yumeyuka.moe/ru/update/history) · [OpenWrt](https://yumebox.yumeyuka.moe/ru/guide/install#openwrt) · [Политика подписи кода](../CODE_SIGNING.md "Code signing policy")

[English](../README.md) · [简体中文](README_ZH.md) · [日本語](README_JA.md) · **Русский**

</div>

![Интерфейс YumeBox на macOS и Android](preview.png)

Нативный интерфейс YumeBox для Windows, macOS и Linux создан с помощью [MyGo](https://github.com/egoist/mygo). Приложение вошло в каталог [Awesome MyGo](https://awesomemygo.dev/apps/yumebox).

## Спонсоры

Благодарим **Fengdu API Hub** за предоставление проекту токенов для работы с ИИ! **Попробовать →** [fengdu.online](https://fengdu.online/register?aff=WNN72ZNN6G47)

## Быстрая установка

Скрипты сначала ищут стабильную версию. Если её нет для вашего устройства, введите `y`, чтобы установить тестовую сборку Nightly, или нажмите Enter для отмены.

### Android

На устройстве ARM64 с Android 13 или новее [скачайте APK](https://update.yumebox.yumeyuka.moe/api/downloads?platform=android&output=redirect) и откройте его для установки.

### Windows

**Вручную** — [скачайте пакет для x64 или ARM64](https://yumebox.yumeyuka.moe/ru/guide/download#windows) и запустите EXE. Для переносной версии распакуйте ZIP целиком.

**PowerShell или командная строка** — выполните команду для установки от имени текущего пользователя.

```powershell
powershell.exe -NoProfile -Command "irm https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.ps1 | iex"
```

Если вы клонировали репозиторий, запустите `.\install.cmd` в его корне. Команда `.\install.cmd -Nightly -VerifyOnly` скачает и проверит сборку Nightly без установки.

### macOS

**Вручную** — [скачайте DMG для Apple silicon или Intel](https://yumebox.yumeyuka.moe/ru/guide/download#macos), откройте его и перетащите YumeBox в «Программы».

**Или через Терминал** — скрипт выберет PKG для вашего Mac и установит приложение в `/Applications`.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) && sh -c "$installer" yumebox-install
```

Пакеты для macOS не прошли нотариальное заверение Apple.

### Linux

**С помощью скрипта** — выполните команду от имени обычного пользователя. Скрипт выберет DEB, RPM или AppImage в зависимости от дистрибутива и архитектуры.

```sh
installer=$(curl -fsSL https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) && sh -c "$installer" yumebox-install
```

**Или вручную** — [скачайте пакет Linux для x64 или ARM64](https://yumebox.yumeyuka.moe/ru/guide/download#linux).

### OpenWrt

Поддерживаются 24.10, 25.12 и SNAPSHOT. После установки откройте «Службы → YumeBox» в LuCI.

**Через SSH** — войдите на маршрутизатор как `root` и выполните команду. Пакеты установятся без добавления репозитория.

```sh
installer=$(wget -O - https://raw.githubusercontent.com/YumeYucca/YumeBox/Moe/install.sh) && ash -c "$installer" yumebox-install --archive
```

**Или вручную** — [скачайте архив для своей прошивки и архитектуры](https://yumebox.yumeyuka.moe/ru/guide/download#openwrt) и следуйте [инструкции по установке без сети](https://yumebox.yumeyuka.moe/ru/guide/install#openwrt).

Чтобы использовать подписанный репозиторий, замените в команде выше `--archive` на `--feed-only`, затем установите `luci-app-yumebox` в LuCI.

### Web

[Открыть веб-панель](https://yumeyucca.github.io/YumeBox/webpage/) · [Скачать ZIP для своего сервера](https://yumebox.yumeyuka.moe/ru/guide/download#web)

Подключитесь к работающему контроллеру Mihomo в браузере. Устанавливать клиент не нужно.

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
