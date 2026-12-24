# YumeBox

[English](../README.md) · [简体中文](README_ZH.md) · [日本語](README_JA.md) · **Русский**

YumeBox — прокси-клиент с открытым исходным кодом для **Android, Windows, macOS и Linux**. Сравнивайте задержку узлов и проверяйте, по какому правилу и через какой прокси прошёл запрос. Для работы нужен свой URL подписки или профиль mihomo в формате YAML. YumeBox не предоставляет серверы и подписки.

[Скачать](https://yumebox.yumeyuka.moe/ru/download) · [Инструкция для ПК](https://yumebox.yumeyuka.moe/ru/guide/desktop) · [Инструкция для Android](https://yumebox.yumeyuka.moe/ru/guide/quickstart) · [История версий](https://yumebox.yumeyuka.moe/ru/update/history)

![Выбранный прокси, задержка и трафик в YumeBox на macOS и Android](preview.png)

## Установка

| Платформа | Пакет |
| --- | --- |
| Android 13 и новее, ARM64 | Скачайте APK из [Releases](https://github.com/YumeYucca/YumeBox/releases/latest) или с [зеркала](https://download.yumebox.yumeyuka.moe/). Для первой установки выберите `builtin` со встроенными базами Geo. В компактной версии `external` базы загружаются отдельно. |
| Windows | Запустите установщик EXE или полностью распакуйте переносную версию из ZIP. |
| macOS | Откройте DMG и перетащите YumeBox в «Программы» или установите пакет PKG. |
| Linux | Доступны DEB, RPM, AppImage и tar.gz. Нужны GTK 4.14 или новее и WebKitGTK 6.0. |

Чтобы получить **предварительную версию для ПК**, войдите в GitHub, откройте успешную [сборку Nightly](https://github.com/YumeYucca/YumeBox/actions/workflows/ci-channel.yml) и выберите пакет в разделе **Artifacts**. Для процессоров Intel и AMD x64 выбирайте `amd64`, для Apple Silicon и других устройств ARM64 — `arm64`.

## Проверка первого соединения

- **На ПК** откройте «Профили», вставьте ссылку на подписку и нажмите Enter или перетащите YAML-файл в окно. На странице «Главная» выберите «Правила» и включите «Системный прокси». Для приложений, которые игнорируют системный прокси, включите TUN.
- **На Android** откройте «Профили → Подписка → +». Добавьте ссылку, файл или QR-код. Нажмите на карточку профиля и выберите «Включить». На главном экране нажмите «Старт» и разрешите VPN-подключение. Режим Vpn Service работает без root-прав.

Откройте сайт в браузере и найдите домен в списке соединений. На Android перейдите в «Настройки → Ресурсы расширений → Соединения». В сведениях о запросе проверьте правило и цепочку прокси. `DIRECT` означает прямое соединение.

## Возможности Android

- [Переключайте ядра](https://yumebox.yumeyuka.moe/ru/guide/kernel) в приложении. Поддерживаются Mihomo и три ядра на Rust — Concord, clash-rs и meow-rs. Доступные версии указаны в списке загрузок.
- [Выбирайте приложения для VPN](https://yumebox.yumeyuka.moe/ru/guide/access-control) или [включайте VPN автоматически при смене сети Wi-Fi](https://yumebox.yumeyuka.moe/ru/guide/wifi-automation).
- Сохраняйте свои правила отдельно в виде [переопределений YAML или JavaScript](https://yumebox.yumeyuka.moe/ru/override/overview). Они применяются при каждом обновлении подписки.

## Сборка из исходного кода

Подготовьте инструменты по [инструкции](https://yumebox.yumeyuka.moe/ru/guide/build). Для ПК нужен Go 1.27.5, для Android — отдельная версия MetaCubeX Go с патчами. Из корня репозитория выполните команду для своей платформы.

| Платформа | Команда |
| --- | --- |
| Android, отладочный APK с базами Geo | `python scripts/build.py android --variant debug --builtin` |
| Windows x64 | `python scripts/build.py windows-amd64` |
| Linux x64 | `python scripts/build.py linux-amd64` |
| macOS, обе архитектуры | `python scripts/build.py macos` |

Для Windows и Linux на ARM64 замените `amd64` на `arm64`. Пакеты для ПК находятся в `desktop/dist/`, отладочный APK — в `android/output_apk/debug/`.

## Проект

[Android](../android/) · [Версия для ПК](../desktop/) · [Сайт](../website/) · [Как внести изменения](../CONTRIBUTING.md) · [Сообщить об ошибке](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe) · [Конфиденциальность](../PRIVACY_POLICY.md) · [Статистика](https://analytics.yumebox.yumeyuka.moe/)

Лицензия проекта — [AGPL-3.0](../LICENSE). См. также [лицензии сторонних компонентов](ThirdParty.md).
