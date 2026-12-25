<div align="center">
  <img src="Yume.png" width="80" height="80" alt="">

# YumeBox

Прокси-клиент с открытым исходным кодом для Android, Windows, macOS и Linux.<br>
Сравнивайте задержку узлов и проверяйте, какое правило определило маршрут каждого соединения.

**[Скачать](https://yumebox.yumeyuka.moe/ru/download)** · [Руководство для Android](https://yumebox.yumeyuka.moe/ru/guide/quickstart) · [Руководство для ПК](https://yumebox.yumeyuka.moe/ru/guide/desktop) · [История версий](https://yumebox.yumeyuka.moe/ru/update/history)

[English](../README.md) · [简体中文](README_ZH.md) · [日本語](README_JA.md) · **Русский**

</div>

![Текущий прокси, задержка и скорость передачи данных в YumeBox на macOS и Android](preview.png)

## Первое подключение

Подготовьте ссылку на подписку или профиль mihomo в формате YAML. YumeBox не предоставляет прокси-серверы и подписки.

### Android 13 и новее · ARM64

Скачайте [стабильную версию APK](https://github.com/YumeYucca/YumeBox/releases/latest) или воспользуйтесь [зеркалом](https://download.yumebox.yumeyuka.moe/). Для первой установки выберите `builtin` со встроенными базами Geo. Для компактной версии `external` базы понадобятся отдельно.

Откройте «Профили → Подписка → +», импортируйте профиль, нажмите на его карточку и выберите «Включить». На главном экране нажмите «Старт» и разрешите VPN-подключение. По умолчанию root-права не нужны.

### Windows · macOS · Linux

Войдите в GitHub и откройте успешную [сборку Nightly](https://github.com/YumeYucca/YumeBox/actions/workflows/ci-channel.yml). В разделе **Artifacts** скачайте предварительную версию для своей системы. Для Intel и AMD x64 выберите `amd64`, для Apple Silicon и других устройств ARM64 — `arm64`.

В разделе «Профили» вставьте ссылку и нажмите Enter или перетащите YAML-файл в окно. На главной странице выберите «Правила» и включите «Системный прокси». Для приложений, которые игнорируют системные настройки прокси, попробуйте TUN.

## Почему после смены прокси сайт по-прежнему открывается напрямую?

Откройте сайт в браузере и найдите его домен в разделе «Соединения». На Android откройте «Настройки → Ресурсы расширений → Соединения». Если соединение уже завершилось, перейдите на вкладку «Закрытые».

На [снимке экрана с ПК](../website/images/showcase/connections.webp) запрос к `i0.hdslb.com` попал под действие набора правил `domestic_cdn_non_ip`. Цепочка `DIRECT → CNCDN` показывает, что в группе `CNCDN` выбрано прямое подключение. Чтобы изменить маршрут, сначала проверьте настройки этой группы в разделе «Прокси».

## Настройка Android

- [Переключайтесь между ядрами](https://yumebox.yumeyuka.moe/ru/guide/kernel) Mihomo, Concord, clash-rs и meow-rs без переустановки приложения.
- [Выберите приложения для VPN](https://yumebox.yumeyuka.moe/ru/guide/access-control) или [настройте автоматическое отключение VPN дома](https://yumebox.yumeyuka.moe/ru/guide/wifi-automation) и повторное подключение при выходе из сети Wi-Fi.
- [Сохраните собственные правила в виде переопределений на YAML или JavaScript](https://yumebox.yumeyuka.moe/ru/override/overview), чтобы они действовали и после обновления подписки.

## Проект

**Исходный код**　[Android](../android/) · [Версия для ПК](../desktop/) · [Сайт](../website/) · [Сборка из исходного кода](https://yumebox.yumeyuka.moe/ru/guide/build)

[Как внести изменения](../CONTRIBUTING.md) · [Сообщить об ошибке](https://github.com/YumeYucca/YumeBox/issues) · [Telegram](https://t.me/Eden_Moe) · [Конфиденциальность](../PRIVACY_POLICY.md) · [Статистика](https://analytics.yumebox.yumeyuka.moe/)

[AGPL-3.0](../LICENSE) · [Сторонние компоненты и лицензии](ThirdParty.md)
