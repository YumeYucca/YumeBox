/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 *
 */

package com.github.yumeyucca.yumebox.core.locale

internal val ZhHansYumeStrings_ProfilesPage: YumeStrings_ProfilesPage =
    YumeStrings_ProfilesPage(
        Title = "配置",
        Action =
            YumeStrings_ProfilesPage_Action(
                UpdateAll = "一键更新所有",
                AddProfile = "添加配置",
                Sort = "排序",
            ),
        Empty =
            YumeStrings_ProfilesPage_Empty(
                NoProfiles = "暂无配置文件",
                Hint = "点击右下角添加配置",
            ),
        Sheet =
            YumeStrings_ProfilesPage_Sheet(
                AddTitle = "添加配置文件",
                EditTitle = "编辑配置文件",
                Complete = "完成",
            ),
        Type =
            YumeStrings_ProfilesPage_Type(
                Title = "类型",
                Subscription = "订阅链接",
                LocalFile = "本地文件",
                QrScan = "扫码添加",
            ),
        Input =
            YumeStrings_ProfilesPage_Input(
                ProfileName = "名称",
                SubscriptionUrl = "订阅链接",
                SelectFile = "选择文件",
                NewProfile = "新配置",
                AgeSecretKey = "Age 私钥",
                Optional = "可选",
                Required = "必填",
            ),
        QrScanner =
            YumeStrings_ProfilesPage_QrScanner(
                NeedPermission = "需要相机权限",
                NeedCamera = "需要相机权限才能扫码",
                SelectFromAlbum = "从相册选择二维码图片",
                RecognizeSuccess = "识别成功",
                RecognizeFailed = "未能识别到二维码",
                RecognizeError = "识别失败：%s",
            ),
        Message = YumeStrings_ProfilesPage_Message(UnknownFile = "未知文件"),
        Validation =
            YumeStrings_ProfilesPage_Validation(
                EnterUrl = "请输入链接",
                SelectFile = "请选择文件",
                YamlOnly = "仅支持 .yaml 或 .yml 格式的配置文件",
            ),
        Progress = YumeStrings_ProfilesPage_Progress(Downloading = "下载中"),
        Button =
            YumeStrings_ProfilesPage_Button(
                Cancel = "取消",
                Confirm = "确定",
            ),
        DeleteDialog =
            YumeStrings_ProfilesPage_DeleteDialog(
                Title = "删除配置",
                Message = "确定要删除「%s」吗",
                Confirm = "删除",
            ),
        EditDialog = YumeStrings_ProfilesPage_EditDialog(Title = "编辑配置名称"),
        LinkSettings =
            YumeStrings_ProfilesPage_LinkSettings(
                Title = "链接设置",
                OpenMode = "打开方式",
                OpenModeInApp = "App 内打开",
                OpenModeExternal = "外部浏览器",
                DefaultLink = "默认链接",
                DefaultLinkSummary = "点击左上角快捷按钮时打开的链接",
                AddLink = "添加链接",
                EditLink = "编辑链接",
                Name = "名称",
                Url = "链接",
                Close = "关闭",
                Validation =
                    YumeStrings_ProfilesPage_LinkSettings_Validation(
                        EnterName = "请输入名称",
                        EnterUrl = "请输入链接",
                        InvalidUrl = "请输入有效的链接",
                    ),
            ),
        ShareDialog =
            YumeStrings_ProfilesPage_ShareDialog(
                Title = "分享配置",
                ShareFile = "分享配置文件",
                ShareLink = "分享订阅链接",
                NoLink = "该配置没有订阅链接",
                ImportedConfigMissing = "导入配置不存在：%s",
            ),
        SettingsDialog =
            YumeStrings_ProfilesPage_SettingsDialog(
                Title = "订阅设置",
                ChangeLink = "更改订阅链接",
                CustomRouting = "自定义分流",
                CustomRoutingSummary = "独立的分流规则",
                EnableCustomRouting = "启用自定义分流",
                OpenCustomRouting = "打开规则配置",
                NoDescription = "未设置说明",
                EditProfile = "编辑配置",
                OpenConfig = "编辑器打开",
                EditSettings = "订阅设置",
                SectionType = "设置类型",
                SectionSubscription = "订阅",
                SectionOverride = "覆写",
                SectionSubscriptionSummary = "配置名称、订阅链接与 Age 私钥",
                SectionOverrideSummary = "该配置启用的覆写，拖动可调整顺序",
                ProfileInfo = "订阅信息",
                ProfileStatus = "配置状态",
                ProfileEnabled = "启用配置",
                ProfileEnabledSummary = "关闭后该配置不参与运行",
                ConfigFile = "配置文件",
                ConfigFileSummary = "配置文件的更新时间与大小",
                UpdatedAt = "更新时间",
                ConfigFileSize = "配置文件大小",
                SaveFailed = "保存配置失败",
                ConfigMissing = "配置不存在：%s",
                AgeSecretKey = "Age 私钥",
                AgeSection = "Age",
                AgeSecretKeySummary = "用于解密 Age 加密的配置，留空则保持不变",
            ),
    )

internal val ZhYumeStrings_ProfilesPage: YumeStrings_ProfilesPage =
    YumeStrings_ProfilesPage(
        Title = "設定檔",
        Action =
            YumeStrings_ProfilesPage_Action(
                UpdateAll = "一鍵更新全部",
                AddProfile = "新增設定檔",
                Sort = "排序",
            ),
        Empty =
            YumeStrings_ProfilesPage_Empty(
                NoProfiles = "暫無設定檔",
                Hint = "點右下角新增設定檔",
            ),
        Sheet =
            YumeStrings_ProfilesPage_Sheet(
                AddTitle = "新增設定檔",
                EditTitle = "編輯設定檔",
                Complete = "完成",
            ),
        Type =
            YumeStrings_ProfilesPage_Type(
                Title = "類型",
                Subscription = "訂閱連結",
                LocalFile = "本機檔案",
                QrScan = "掃描 QR Code",
            ),
        Input =
            YumeStrings_ProfilesPage_Input(
                ProfileName = "名稱",
                SubscriptionUrl = "訂閱連結",
                SelectFile = "選擇檔案",
                NewProfile = "新設定檔",
                AgeSecretKey = "Age 私鑰",
                Optional = "可選",
                Required = "必填",
            ),
        QrScanner =
            YumeStrings_ProfilesPage_QrScanner(
                NeedPermission = "需要相機權限",
                NeedCamera = "需要相機權限才能掃描",
                SelectFromAlbum = "從相簿選擇 QR Code 圖片",
                RecognizeSuccess = "辨識成功",
                RecognizeFailed = "未能辨識到 QR Code",
                RecognizeError = "辨識失敗：%s",
            ),
        Message = YumeStrings_ProfilesPage_Message(UnknownFile = "未知檔案"),
        Validation =
            YumeStrings_ProfilesPage_Validation(
                EnterUrl = "請輸入連結",
                SelectFile = "請選擇檔案",
                YamlOnly = "僅支援 .yaml 或 .yml 格式",
            ),
        Progress = YumeStrings_ProfilesPage_Progress(Downloading = "下載中"),
        Button =
            YumeStrings_ProfilesPage_Button(
                Cancel = "取消",
                Confirm = "確定",
            ),
        DeleteDialog =
            YumeStrings_ProfilesPage_DeleteDialog(
                Title = "刪除設定檔",
                Message = "確定要刪除「%s」嗎",
                Confirm = "刪除",
            ),
        EditDialog = YumeStrings_ProfilesPage_EditDialog(Title = "編輯設定檔名稱"),
        LinkSettings =
            YumeStrings_ProfilesPage_LinkSettings(
                Title = "連結設定",
                OpenMode = "開啟方式",
                OpenModeInApp = "應用內開啟",
                OpenModeExternal = "外部瀏覽器",
                DefaultLink = "預設連結",
                DefaultLinkSummary = "點左上角捷徑按鈕時開啟的連結",
                AddLink = "新增連結",
                EditLink = "編輯連結",
                Name = "名稱",
                Url = "連結",
                Close = "關閉",
                Validation =
                    YumeStrings_ProfilesPage_LinkSettings_Validation(
                        EnterName = "請輸入名稱",
                        EnterUrl = "請輸入連結",
                        InvalidUrl = "請輸入有效的連結",
                    ),
            ),
        ShareDialog =
            YumeStrings_ProfilesPage_ShareDialog(
                Title = "分享設定檔",
                ShareFile = "分享設定檔",
                ShareLink = "分享訂閱連結",
                NoLink = "此設定檔沒有訂閱連結",
                ImportedConfigMissing = "匯入設定不存在：%s",
            ),
        SettingsDialog =
            YumeStrings_ProfilesPage_SettingsDialog(
                Title = "訂閱設定",
                ChangeLink = "變更訂閱連結",
                CustomRouting = "自訂分流",
                CustomRoutingSummary = "獨立的分流規則",
                EnableCustomRouting = "啟用自訂分流",
                OpenCustomRouting = "開啟規則設定",
                NoDescription = "未設定說明",
                EditProfile = "編輯設定檔",
                OpenConfig = "以編輯器開啟",
                EditSettings = "訂閱設定",
                SectionType = "設定類型",
                SectionSubscription = "訂閱",
                SectionOverride = "覆寫",
                SectionSubscriptionSummary = "設定檔名稱、訂閱連結與 Age 私鑰",
                SectionOverrideSummary = "此設定檔啟用的覆寫，拖曳可調整順序",
                ProfileInfo = "訂閱資訊",
                ProfileStatus = "設定檔狀態",
                ProfileEnabled = "啟用設定檔",
                ProfileEnabledSummary = "關閉後此設定檔不參與執行",
                ConfigFile = "設定檔",
                ConfigFileSummary = "設定檔的更新時間與大小",
                UpdatedAt = "更新時間",
                ConfigFileSize = "設定檔大小",
                SaveFailed = "儲存設定檔失敗",
                ConfigMissing = "設定檔不存在：%s",
                AgeSecretKey = "Age 私鑰",
                AgeSection = "Age",
                AgeSecretKeySummary = "用於解密 Age 加密的設定，留空則維持不變",
            ),
    )

internal val EnYumeStrings_ProfilesPage: YumeStrings_ProfilesPage =
    YumeStrings_ProfilesPage(
        Title = "Profiles",
        Action =
            YumeStrings_ProfilesPage_Action(
                UpdateAll = "Update All",
                AddProfile = "Add Profile",
                Sort = "Sort",
            ),
        Empty =
            YumeStrings_ProfilesPage_Empty(
                NoProfiles = "No profiles",
                Hint = "Click bottom-right to add profile",
            ),
        Sheet =
            YumeStrings_ProfilesPage_Sheet(
                AddTitle = "Add Profile",
                EditTitle = "Edit Profile",
                Complete = "Complete",
            ),
        Type =
            YumeStrings_ProfilesPage_Type(
                Title = "Type",
                Subscription = "Subscription URL",
                LocalFile = "Local File",
                QrScan = "Scan QR Code",
            ),
        Input =
            YumeStrings_ProfilesPage_Input(
                ProfileName = "Name",
                SubscriptionUrl = "Subscription URL",
                SelectFile = "Select file",
                NewProfile = "New Profile",
                AgeSecretKey = "Age Secret Key",
                Optional = "Optional",
                Required = "Required",
            ),
        QrScanner =
            YumeStrings_ProfilesPage_QrScanner(
                NeedPermission = "Camera permission required",
                NeedCamera = "Camera permission required for scanning",
                SelectFromAlbum = "Select QR code from album",
                RecognizeSuccess = "Recognition successful",
                RecognizeFailed = "Failed to recognize QR code",
                RecognizeError = "Recognition failed: %s",
            ),
        Message = YumeStrings_ProfilesPage_Message(UnknownFile = "Unknown file"),
        Validation =
            YumeStrings_ProfilesPage_Validation(
                EnterUrl = "Please enter URL",
                SelectFile = "Please select a file",
                YamlOnly = "Only .yaml or .yml format supported",
            ),
        Progress = YumeStrings_ProfilesPage_Progress(Downloading = "Downloading"),
        Button =
            YumeStrings_ProfilesPage_Button(
                Cancel = "Cancel",
                Confirm = "Confirm",
            ),
        DeleteDialog =
            YumeStrings_ProfilesPage_DeleteDialog(
                Title = "Delete Profile",
                Message = "Are you sure you want to delete '%s'",
                Confirm = "Delete",
            ),
        EditDialog = YumeStrings_ProfilesPage_EditDialog(Title = "Edit Profile Name"),
        LinkSettings =
            YumeStrings_ProfilesPage_LinkSettings(
                Title = "Link Settings",
                OpenMode = "Open Mode",
                OpenModeInApp = "In App",
                OpenModeExternal = "External Browser",
                DefaultLink = "Default Link",
                DefaultLinkSummary = "Link opened when clicking top-left shortcut button",
                AddLink = "Add Link",
                EditLink = "Edit Link",
                Name = "Name",
                Url = "URL",
                Close = "Close",
                Validation =
                    YumeStrings_ProfilesPage_LinkSettings_Validation(
                        EnterName = "Please enter name",
                        EnterUrl = "Please enter URL",
                        InvalidUrl = "Please enter a valid URL",
                    ),
            ),
        ShareDialog =
            YumeStrings_ProfilesPage_ShareDialog(
                Title = "Share Profile",
                ShareFile = "Share Config File",
                ShareLink = "Share Subscription Link",
                NoLink = "This profile has no subscription link",
                ImportedConfigMissing = "Imported config missing: %s",
            ),
        SettingsDialog =
            YumeStrings_ProfilesPage_SettingsDialog(
                Title = "Subscription Settings",
                ChangeLink = "Change Subscription Link",
                CustomRouting = "Custom Routing",
                CustomRoutingSummary = "Standalone routing rules",
                EnableCustomRouting = "Enable custom routing",
                OpenCustomRouting = "Open routing rules",
                NoDescription = "No description set",
                EditProfile = "Edit Profile",
                OpenConfig = "Open in Editor",
                EditSettings = "Subscription Settings",
                SectionType = "Settings Type",
                SectionSubscription = "Subscription",
                SectionOverride = "Overrides",
                SectionSubscriptionSummary = "Name, subscription link and Age secret key",
                SectionOverrideSummary = "Overrides applied to this profile; drag to reorder",
                ProfileInfo = "Subscription info",
                ProfileStatus = "Profile status",
                ProfileEnabled = "Enable profile",
                ProfileEnabledSummary = "When off, this profile is not used",
                ConfigFile = "Config file",
                ConfigFileSummary = "When the config file was updated and how large it is",
                UpdatedAt = "Updated",
                ConfigFileSize = "File size",
                SaveFailed = "Failed to save profile",
                ConfigMissing = "Config not found: %s",
                AgeSecretKey = "Age Secret Key",
                AgeSection = "Age",
                AgeSecretKeySummary = "Used to decrypt Age-encrypted configs; leave blank to keep the current key",
            ),
    )

internal val JaYumeStrings_ProfilesPage: YumeStrings_ProfilesPage =
    YumeStrings_ProfilesPage(
        Title = "プロファイル",
        Action =
            YumeStrings_ProfilesPage_Action(
                UpdateAll = "すべて更新",
                AddProfile = "プロファイルを追加",
                Sort = "並び替え",
            ),
        Empty =
            YumeStrings_ProfilesPage_Empty(
                NoProfiles = "プロファイルがありません",
                Hint = "右下からプロファイルを追加",
            ),
        Sheet =
            YumeStrings_ProfilesPage_Sheet(
                AddTitle = "プロファイルを追加",
                EditTitle = "プロファイルを編集",
                Complete = "完了",
            ),
        Type =
            YumeStrings_ProfilesPage_Type(
                Title = "タイプ",
                Subscription = "購読 URL",
                LocalFile = "ローカルファイル",
                QrScan = "QR コードをスキャン",
            ),
        Input =
            YumeStrings_ProfilesPage_Input(
                ProfileName = "名前",
                SubscriptionUrl = "購読 URL",
                SelectFile = "ファイルを選択",
                NewProfile = "新規プロファイル",
                AgeSecretKey = "Age 秘密鍵",
                Optional = "任意",
                Required = "必須",
            ),
        QrScanner =
            YumeStrings_ProfilesPage_QrScanner(
                NeedPermission = "カメラ権限が必要です",
                NeedCamera = "スキャンにはカメラ権限が必要です",
                SelectFromAlbum = "アルバムから QR コードを選択",
                RecognizeSuccess = "認識に成功しました",
                RecognizeFailed = "QR コードを認識できませんでした",
                RecognizeError = "認識に失敗しました: %s",
            ),
        Message = YumeStrings_ProfilesPage_Message(UnknownFile = "不明なファイル"),
        Validation =
            YumeStrings_ProfilesPage_Validation(
                EnterUrl = "URL を入力してください",
                SelectFile = "ファイルを選択してください",
                YamlOnly = ".yaml または .yml 形式のみ対応",
            ),
        Progress = YumeStrings_ProfilesPage_Progress(Downloading = "ダウンロード中"),
        Button =
            YumeStrings_ProfilesPage_Button(
                Cancel = "キャンセル",
                Confirm = "確定",
            ),
        DeleteDialog =
            YumeStrings_ProfilesPage_DeleteDialog(
                Title = "プロファイルを削除",
                Message = "「%s」を削除しますか",
                Confirm = "削除",
            ),
        EditDialog = YumeStrings_ProfilesPage_EditDialog(Title = "プロファイル名を編集"),
        LinkSettings =
            YumeStrings_ProfilesPage_LinkSettings(
                Title = "リンク設定",
                OpenMode = "開き方",
                OpenModeInApp = "アプリ内",
                OpenModeExternal = "外部ブラウザ",
                DefaultLink = "既定リンク",
                DefaultLinkSummary = "左上のショートカットをタップしたときに開くリンク",
                AddLink = "リンクを追加",
                EditLink = "リンクを編集",
                Name = "名前",
                Url = "URL",
                Close = "閉じる",
                Validation =
                    YumeStrings_ProfilesPage_LinkSettings_Validation(
                        EnterName = "名前を入力してください",
                        EnterUrl = "URL を入力してください",
                        InvalidUrl = "有効な URL を入力してください",
                    ),
            ),
        ShareDialog =
            YumeStrings_ProfilesPage_ShareDialog(
                Title = "プロファイルを共有",
                ShareFile = "設定ファイルを共有",
                ShareLink = "購読リンクを共有",
                NoLink = "このプロファイルには購読リンクがありません",
                ImportedConfigMissing = "インポートした設定がありません: %s",
            ),
        SettingsDialog =
            YumeStrings_ProfilesPage_SettingsDialog(
                Title = "購読設定",
                ChangeLink = "購読リンクを変更",
                CustomRouting = "カスタムルーティング",
                CustomRoutingSummary = "独立したルーティングルール",
                EnableCustomRouting = "カスタムルーティングを有効化",
                OpenCustomRouting = "ルーティングルールを開く",
                NoDescription = "説明未設定",
                EditProfile = "プロファイルを編集",
                OpenConfig = "エディターで開く",
                EditSettings = "購読設定",
                SectionType = "設定種別",
                SectionSubscription = "購読",
                SectionOverride = "上書き",
                SectionSubscriptionSummary = "プロファイル名・購読リンク・Age 秘密鍵",
                SectionOverrideSummary = "このプロファイルに適用する上書き。ドラッグで並べ替え",
                ProfileInfo = "購読情報",
                ProfileStatus = "プロファイルの状態",
                ProfileEnabled = "プロファイルを有効化",
                ProfileEnabledSummary = "オフにすると、このプロファイルは使用されません",
                ConfigFile = "設定ファイル",
                ConfigFileSummary = "設定ファイルの更新日時とサイズ",
                UpdatedAt = "更新日時",
                ConfigFileSize = "ファイルサイズ",
                SaveFailed = "プロファイルの保存に失敗しました",
                ConfigMissing = "設定が見つかりません: %s",
                AgeSecretKey = "Age 秘密鍵",
                AgeSection = "Age",
                AgeSecretKeySummary = "Age 暗号化された設定の復号に使用します。空欄の場合は現在の鍵を維持します",
            ),
    )

internal val RuYumeStrings_ProfilesPage: YumeStrings_ProfilesPage =
    YumeStrings_ProfilesPage(
        Title = "Профили",
        Action =
            YumeStrings_ProfilesPage_Action(
                UpdateAll = "Обновить все",
                AddProfile = "Добавить профиль",
                Sort = "Сортировка",
            ),
        Empty =
            YumeStrings_ProfilesPage_Empty(
                NoProfiles = "Нет профилей",
                Hint = "Нажмите справа снизу, чтобы добавить профиль",
            ),
        Sheet =
            YumeStrings_ProfilesPage_Sheet(
                AddTitle = "Добавить профиль",
                EditTitle = "Изменить профиль",
                Complete = "Готово",
            ),
        Type =
            YumeStrings_ProfilesPage_Type(
                Title = "Тип",
                Subscription = "URL подписки",
                LocalFile = "Локальный файл",
                QrScan = "Сканировать QR-код",
            ),
        Input =
            YumeStrings_ProfilesPage_Input(
                ProfileName = "Имя",
                SubscriptionUrl = "URL подписки",
                SelectFile = "Выбрать файл",
                NewProfile = "Новый профиль",
                AgeSecretKey = "Секретный ключ Age",
                Optional = "Необязательно",
                Required = "Обязательно",
            ),
        QrScanner =
            YumeStrings_ProfilesPage_QrScanner(
                NeedPermission = "Требуется доступ к камере",
                NeedCamera = "Для сканирования нужен доступ к камере",
                SelectFromAlbum = "Выбрать QR-код из альбома",
                RecognizeSuccess = "Распознавание успешно",
                RecognizeFailed = "Не удалось распознать QR-код",
                RecognizeError = "Ошибка распознавания: %s",
            ),
        Message = YumeStrings_ProfilesPage_Message(UnknownFile = "Неизвестный файл"),
        Validation =
            YumeStrings_ProfilesPage_Validation(
                EnterUrl = "Введите URL",
                SelectFile = "Выберите файл",
                YamlOnly = "Поддерживаются только форматы .yaml или .yml",
            ),
        Progress = YumeStrings_ProfilesPage_Progress(Downloading = "Загрузка"),
        Button =
            YumeStrings_ProfilesPage_Button(
                Cancel = "Отмена",
                Confirm = "Подтвердить",
            ),
        DeleteDialog =
            YumeStrings_ProfilesPage_DeleteDialog(
                Title = "Удалить профиль",
                Message = "Удалить «%s»",
                Confirm = "Удалить",
            ),
        EditDialog = YumeStrings_ProfilesPage_EditDialog(Title = "Изменить имя профиля"),
        LinkSettings =
            YumeStrings_ProfilesPage_LinkSettings(
                Title = "Настройки ссылок",
                OpenMode = "Способ открытия",
                OpenModeInApp = "В приложении",
                OpenModeExternal = "Во внешнем браузере",
                DefaultLink = "Ссылка по умолчанию",
                DefaultLinkSummary = "Ссылка, открываемая при нажатии ярлыка слева сверху",
                AddLink = "Добавить ссылку",
                EditLink = "Изменить ссылку",
                Name = "Имя",
                Url = "URL",
                Close = "Закрыть",
                Validation =
                    YumeStrings_ProfilesPage_LinkSettings_Validation(
                        EnterName = "Введите имя",
                        EnterUrl = "Введите URL",
                        InvalidUrl = "Введите действительный URL",
                    ),
            ),
        ShareDialog =
            YumeStrings_ProfilesPage_ShareDialog(
                Title = "Поделиться профилем",
                ShareFile = "Поделиться файлом конфигурации",
                ShareLink = "Поделиться ссылкой подписки",
                NoLink = "У этого профиля нет ссылки подписки",
                ImportedConfigMissing = "Импортированная конфигурация отсутствует: %s",
            ),
        SettingsDialog =
            YumeStrings_ProfilesPage_SettingsDialog(
                Title = "Настройки подписки",
                ChangeLink = "Изменить ссылку подписки",
                CustomRouting = "Своя маршрутизация",
                CustomRoutingSummary = "Отдельные правила маршрутизации",
                EnableCustomRouting = "Включить свою маршрутизацию",
                OpenCustomRouting = "Открыть правила маршрутизации",
                NoDescription = "Описание не задано",
                EditProfile = "Изменить профиль",
                OpenConfig = "Открыть в редакторе",
                EditSettings = "Настройки подписки",
                SectionType = "Тип настроек",
                SectionSubscription = "Подписка",
                SectionOverride = "Переопределения",
                SectionSubscriptionSummary = "Имя, ссылка подписки и ключ Age",
                SectionOverrideSummary = "Переопределения для этого профиля; перетащите для изменения порядка",
                ProfileInfo = "Информация о подписке",
                ProfileStatus = "Состояние профиля",
                ProfileEnabled = "Включить профиль",
                ProfileEnabledSummary = "Если выключено, профиль не используется",
                ConfigFile = "Файл конфигурации",
                ConfigFileSummary = "Время обновления и размер файла конфигурации",
                UpdatedAt = "Обновлено",
                ConfigFileSize = "Размер файла",
                SaveFailed = "Не удалось сохранить профиль",
                ConfigMissing = "Конфигурация не найдена: %s",
                AgeSecretKey = "Секретный ключ Age",
                AgeSection = "Age",
                AgeSecretKeySummary =
                    "Используется для расшифровки конфигураций Age; оставьте пустым, чтобы сохранить текущий ключ",
            ),
    )
