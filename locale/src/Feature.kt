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

internal val ZhHansYumeStrings_Feature: YumeStrings_Feature =
    YumeStrings_Feature(
        Title = "实验室",
        ServiceStatus =
            YumeStrings_Feature_ServiceStatus(
                Section = "Sub-Store",
                SwitchStartSubStore = "启动 Sub-Store 服务",
                OpenSubStorePanel = "打开 Sub-Store 面板",
                AllowLan = "允许局域网访问",
                AutoCloseModeTitle = "自动关闭时间",
                RuntimeSection = "局域网与自动关闭",
                AutoCloseModeAlwaysOn = "常开",
                AutoCloseMode5Min = "5 分钟",
                AutoCloseMode10Min = "10 分钟",
                AutoClosed = "Sub-Store 已自动关闭",
            ),
        Panel =
            YumeStrings_Feature_Panel(
                Section = "面板",
                SelectPanel = "选择面板",
                OpenMode = "面板协议",
                OpenSection = "打开方式",
                Unknown = "未知面板",
                CreateShortcut = "创建快捷方式",
                CreateShortcutSummary = "把当前面板添加到桌面，点击图标即可打开",
                ShortcutTitle = "创建快捷方式",
                ShortcutName = "名称",
                ShortcutPickIcon = "选择图标",
                ShortcutResetIcon = "恢复默认",
            ),
        RemoteController =
            YumeStrings_Feature_RemoteController(
                Section = "外部控制",
                ModeTitle = "外部控制器",
                ModeSummary = "由本机接管远端内核（如软路由、局域网设备）的控制权，通过其 API 修改运行状态；开启后会暂停本机内核，请确保与后端网络可达",
                BackendSection = "后端与协议",
                BackendSummary = "选择要控制的后端及其通信协议，协议需与后端服务保持一致，切换后会立即应用",
                ManageSection = "后端管理",
                ControlBackend = "控制后端",
                AddBackend = "添加后端",
                EditBackend = "编辑后端",
                Name = "名称",
                Host = "IP / Host",
                Port = "端口",
                Secret = "密钥（可留空）",
                Protocol = "协议",
                PortRangeError = "端口范围必须是 1-65535",
                Connected = "连接成功：模式 %s",
                ConnectionFailed = "连接失败：%s",
                Delete = "删除",
            ),
        SubStore =
            YumeStrings_Feature_SubStore(
                Section = "资源",
                JavetLibraryReady = "更新运行库与资源",
                JavetLibraryDownload = "安装运行库与资源",
                JavetDownloadSuccess = "运行库安装完成",
                JavetDownloadFailed = "运行库安装失败",
                DownloadResourcesSummary = "安装会下载运行库与 Sub-Store 前端、后端资源",
                Not32Bit = "Sub-Store 不支持 32 位设备",
                DownloadSubStoreFirst = "请先下载 Sub-Store 资源",
                JavetNotReady = "请先下载安装运行库",
                FrontendDownloadSuccess = "Sub-Store 前端下载完成",
                FrontendDownloadFailed = "Sub-Store 前端下载失败",
                BackendDownloadSuccess = "Sub-Store 后端下载完成",
                BackendDownloadFailed = "Sub-Store 后端下载失败",
                DownloadError = "下载出错：%s",
            ),
        BackupRestore =
            YumeStrings_Feature_BackupRestore(
                Section = "数据备份",
                ExportTitle = "导出备份",
                ExportSummary = "导出设置、订阅、覆写和 Sub-Store 数据",
                RestoreTitle = "恢复备份",
                RestoreSummary = "选择备份文件，并按所选方式恢复其中的数据",
                ActionSection = "备份操作",
                RestoreStrategySection = "恢复方式",
                RestoreStrategyTitle = "选择处理方式",
                RestoreOverwrite = "覆盖",
                RestoreMerge = "合并",
                RestoreOverwriteSummary = "用备份替换现有设置和数据",
                RestoreMergeSummary = "保留现有数据并补充备份中的缺失项，冲突时保留本机内容",
                Cancel = "取消",
                RestoreDialog =
                    YumeStrings_Feature_BackupRestore_RestoreDialog(
                        Title = "恢复备份",
                        Message = "恢复会停止代理和 Sub-Store，再按所选方式处理现有数据",
                    ),
                Message =
                    YumeStrings_Feature_BackupRestore_Message(
                        ExportSuccess = "备份导出完成",
                        RestoreSuccess = "恢复完成，建议重启应用以刷新全部界面",
                    ),
                Error =
                    YumeStrings_Feature_BackupRestore_Error(
                        OpenOutputFailed = "无法写入备份文件",
                        OpenInputFailed = "无法读取备份文件",
                        OperationFailed = "操作失败：%s",
                    ),
            ),
    )

internal val ZhYumeStrings_Feature: YumeStrings_Feature =
    YumeStrings_Feature(
        Title = "實驗室",
        ServiceStatus =
            YumeStrings_Feature_ServiceStatus(
                Section = "Sub-Store",
                SwitchStartSubStore = "啟動 Sub-Store 服務",
                OpenSubStorePanel = "開啟 Sub-Store 面板",
                AllowLan = "允許區域網路存取",
                AutoCloseModeTitle = "自動關閉時間",
                RuntimeSection = "區域網路與自動關閉",
                AutoCloseModeAlwaysOn = "常開",
                AutoCloseMode5Min = "5 分鐘",
                AutoCloseMode10Min = "10 分鐘",
                AutoClosed = "Sub-Store 已自動關閉",
            ),
        Panel =
            YumeStrings_Feature_Panel(
                Section = "面板",
                SelectPanel = "選擇面板",
                OpenMode = "面板通訊協定",
                OpenSection = "開啟方式",
                Unknown = "未知面板",
                CreateShortcut = "建立捷徑",
                CreateShortcutSummary = "將目前面板加入桌面，點擊圖示即可開啟",
                ShortcutTitle = "建立捷徑",
                ShortcutName = "名稱",
                ShortcutPickIcon = "選擇圖示",
                ShortcutResetIcon = "重設",
            ),
        RemoteController =
            YumeStrings_Feature_RemoteController(
                Section = "外部控制",
                ModeTitle = "外部控制器",
                ModeSummary = "由本機接管遠端核心（如軟路由、區域網路裝置）的控制權，透過其 API 修改執行狀態；開啟後會暫停本機核心，請確保與後端網路可達",
                BackendSection = "後端與通訊協定",
                BackendSummary = "選擇要控制的後端及其通訊協定，通訊協定需與後端服務一致，切換後會立即套用",
                ManageSection = "後端管理",
                ControlBackend = "控制後端",
                AddBackend = "新增後端",
                EditBackend = "編輯後端",
                Name = "名稱",
                Host = "IP / 主機",
                Port = "連接埠",
                Secret = "密鑰（可留空）",
                Protocol = "通訊協定",
                PortRangeError = "連接埠範圍必須是 1-65535",
                Connected = "連線成功：模式 %s",
                ConnectionFailed = "連線失敗：%s",
                Delete = "刪除",
            ),
        SubStore =
            YumeStrings_Feature_SubStore(
                Section = "資源",
                JavetLibraryReady = "更新執行階段與資源",
                JavetLibraryDownload = "安裝執行階段與資源",
                JavetDownloadSuccess = "執行階段安裝完成",
                JavetDownloadFailed = "執行階段安裝失敗",
                DownloadResourcesSummary = "安裝會下載執行階段與 Sub-Store 前端、後端資源",
                Not32Bit = "Sub-Store 不支援 32 位元裝置",
                DownloadSubStoreFirst = "請先下載 Sub-Store 資源",
                JavetNotReady = "請先下載並安裝執行階段",
                FrontendDownloadSuccess = "Sub-Store 前端下載完成",
                FrontendDownloadFailed = "Sub-Store 前端下載失敗",
                BackendDownloadSuccess = "Sub-Store 後端下載完成",
                BackendDownloadFailed = "Sub-Store 後端下載失敗",
                DownloadError = "下載出錯：%s",
            ),
        BackupRestore =
            YumeStrings_Feature_BackupRestore(
                Section = "資料備份",
                ExportTitle = "匯出備份",
                ExportSummary = "匯出設定、訂閱、覆寫與 Sub-Store 資料",
                RestoreTitle = "還原備份",
                RestoreSummary = "選擇備份檔案，並依所選方式還原其中的資料",
                ActionSection = "備份操作",
                RestoreStrategySection = "還原方式",
                RestoreStrategyTitle = "選擇處理方式",
                RestoreOverwrite = "覆蓋",
                RestoreMerge = "合併",
                RestoreOverwriteSummary = "以備份取代現有設定與資料",
                RestoreMergeSummary = "保留現有資料並補入備份中缺少的項目，衝突時保留本機內容",
                Cancel = "取消",
                RestoreDialog =
                    YumeStrings_Feature_BackupRestore_RestoreDialog(
                        Title = "還原備份",
                        Message = "還原會停止代理與 Sub-Store，再依所選方式處理現有資料",
                    ),
                Message =
                    YumeStrings_Feature_BackupRestore_Message(
                        ExportSuccess = "備份匯出完成",
                        RestoreSuccess = "還原完成，建議重新啟動應用以重新整理全部介面",
                    ),
                Error =
                    YumeStrings_Feature_BackupRestore_Error(
                        OpenOutputFailed = "無法寫入備份檔案",
                        OpenInputFailed = "無法讀取備份檔案",
                        OperationFailed = "操作失敗：%s",
                    ),
            ),
    )

internal val EnYumeStrings_Feature: YumeStrings_Feature =
    YumeStrings_Feature(
        Title = "Lab",
        ServiceStatus =
            YumeStrings_Feature_ServiceStatus(
                Section = "Sub-Store",
                SwitchStartSubStore = "Start Sub-Store Service",
                OpenSubStorePanel = "Open Sub-Store Panel",
                AllowLan = "Allow LAN Access",
                AutoCloseModeTitle = "Auto-close timer",
                RuntimeSection = "LAN and auto-close",
                AutoCloseModeAlwaysOn = "Always On",
                AutoCloseMode5Min = "5 minutes",
                AutoCloseMode10Min = "10 minutes",
                AutoClosed = "Sub-Store auto closed",
            ),
        Panel =
            YumeStrings_Feature_Panel(
                Section = "Panel",
                SelectPanel = "Select Panel",
                OpenMode = "Panel protocol",
                OpenSection = "How to open",
                Unknown = "Unknown Panel",
                CreateShortcut = "Create shortcut",
                CreateShortcutSummary = "Add the current panel to the home screen and tap it to open",
                ShortcutTitle = "Create Shortcut",
                ShortcutName = "Name",
                ShortcutPickIcon = "Pick Icon",
                ShortcutResetIcon = "Reset",
            ),
        RemoteController =
            YumeStrings_Feature_RemoteController(
                Section = "External Control",
                ModeTitle = "External Controller",
                ModeSummary =
                    "Take over an external core (such as a soft router or a device on your LAN) and change its runtime state through its API; the local core pauses while enabled, so make sure the backend stays reachable",
                BackendSection = "Backend & Protocol",
                BackendSummary =
                    "Choose the backend to control and its communication protocol; the protocol must match the backend service and changes apply immediately",
                ManageSection = "Backend Management",
                ControlBackend = "Control Backend",
                AddBackend = "Add Backend",
                EditBackend = "Edit Backend",
                Name = "Name",
                Host = "IP / Host",
                Port = "Port",
                Secret = "Secret (optional)",
                Protocol = "Protocol",
                PortRangeError = "Port must be in range 1-65535",
                Connected = "Connected: mode %s",
                ConnectionFailed = "Connection failed: %s",
                Delete = "Delete",
            ),
        SubStore =
            YumeStrings_Feature_SubStore(
                Section = "Resources",
                JavetLibraryReady = "Update runtime and resources",
                JavetLibraryDownload = "Install runtime and resources",
                JavetDownloadSuccess = "Runtime installed",
                JavetDownloadFailed = "Runtime installation failed",
                DownloadResourcesSummary = "Installs the runtime plus the Sub-Store frontend and backend",
                Not32Bit = "Sub-Store does not support 32-bit devices",
                DownloadSubStoreFirst = "Please download Sub-Store resources first",
                JavetNotReady = "Download and install runtime first",
                FrontendDownloadSuccess = "Sub-Store frontend downloaded",
                FrontendDownloadFailed = "Sub-Store frontend download failed",
                BackendDownloadSuccess = "Sub-Store backend downloaded",
                BackendDownloadFailed = "Sub-Store backend download failed",
                DownloadError = "Download error: %s",
            ),
        BackupRestore =
            YumeStrings_Feature_BackupRestore(
                Section = "Data Backup",
                ExportTitle = "Export Backup",
                ExportSummary = "Export settings, profiles, overrides, and Sub-Store data",
                RestoreTitle = "Restore Backup",
                RestoreSummary = "Choose a backup file and restore its data using the selected method",
                ActionSection = "Backup actions",
                RestoreStrategySection = "Restore method",
                RestoreStrategyTitle = "How to handle existing data",
                RestoreOverwrite = "Overwrite",
                RestoreMerge = "Merge",
                RestoreOverwriteSummary = "Replace existing settings and data with the backup",
                RestoreMergeSummary = "Add missing backup items without replacing existing data",
                Cancel = "Cancel",
                RestoreDialog =
                    YumeStrings_Feature_BackupRestore_RestoreDialog(
                        Title = "Restore backup",
                        Message =
                            "Restore stops the proxy and Sub-Store, then applies the selected method to existing data",
                    ),
                Message =
                    YumeStrings_Feature_BackupRestore_Message(
                        ExportSuccess = "Backup exported successfully",
                        RestoreSuccess = "Restore complete. Restart the app to refresh all screens",
                    ),
                Error =
                    YumeStrings_Feature_BackupRestore_Error(
                        OpenOutputFailed = "Unable to write backup file",
                        OpenInputFailed = "Unable to read backup file",
                        OperationFailed = "Operation failed: %s",
                    ),
            ),
    )

internal val JaYumeStrings_Feature: YumeStrings_Feature =
    YumeStrings_Feature(
        Title = "ラボ",
        ServiceStatus =
            YumeStrings_Feature_ServiceStatus(
                Section = "Sub-Store",
                SwitchStartSubStore = "Sub-Store サービスを開始",
                OpenSubStorePanel = "Sub-Store パネルを開く",
                AllowLan = "LAN アクセスを許可",
                AutoCloseModeTitle = "自動クローズタイマー",
                RuntimeSection = "LAN と自動クローズ",
                AutoCloseModeAlwaysOn = "常時オン",
                AutoCloseMode5Min = "5 分",
                AutoCloseMode10Min = "10 分",
                AutoClosed = "Sub-Store を自動クローズしました",
            ),
        Panel =
            YumeStrings_Feature_Panel(
                Section = "パネル",
                SelectPanel = "パネルを選択",
                OpenMode = "パネルプロトコル",
                OpenSection = "開き方",
                Unknown = "不明なパネル",
                CreateShortcut = "ショートカットを作成",
                CreateShortcutSummary = "現在のパネルをホーム画面に追加し、タップで開けます",
                ShortcutTitle = "ショートカットを作成",
                ShortcutName = "名前",
                ShortcutPickIcon = "アイコンを選択",
                ShortcutResetIcon = "リセット",
            ),
        RemoteController =
            YumeStrings_Feature_RemoteController(
                Section = "外部制御",
                ModeTitle = "外部コントローラー",
                ModeSummary =
                    "外部のコア（ソフトルーターや LAN 上のデバイスなど）の制御をこの端末が引き継ぎ、API 経由で実行状態を変更します。有効にするとローカルコアは停止するため、バックエンドに到達できるネットワークで使用してください",
                BackendSection = "バックエンドとプロトコル",
                BackendSummary = "制御するバックエンドと通信プロトコルを選択します。プロトコルはバックエンドサービスと一致している必要があり、変更はすぐに反映されます",
                ManageSection = "バックエンド管理",
                ControlBackend = "制御バックエンド",
                AddBackend = "バックエンドを追加",
                EditBackend = "バックエンドを編集",
                Name = "名前",
                Host = "IP / ホスト",
                Port = "ポート",
                Secret = "シークレット（任意）",
                Protocol = "プロトコル",
                PortRangeError = "ポートは 1-65535 の範囲である必要があります",
                Connected = "接続しました：モード %s",
                ConnectionFailed = "接続に失敗しました：%s",
                Delete = "削除",
            ),
        SubStore =
            YumeStrings_Feature_SubStore(
                Section = "リソース",
                JavetLibraryReady = "ランタイムとリソースを更新",
                JavetLibraryDownload = "ランタイムとリソースをインストール",
                JavetDownloadSuccess = "ランタイムをインストールしました",
                JavetDownloadFailed = "ランタイムのインストールに失敗しました",
                DownloadResourcesSummary = "ランタイムと Sub-Store のフロントエンド・バックエンドをまとめてインストールします",
                Not32Bit = "Sub-Store は 32 ビット端末に対応していません",
                DownloadSubStoreFirst = "先に Sub-Store リソースをダウンロードしてください",
                JavetNotReady = "先にランタイムをインストールしてください",
                FrontendDownloadSuccess = "Sub-Store フロントエンドのダウンロードが完了しました",
                FrontendDownloadFailed = "Sub-Store フロントエンドのダウンロードに失敗しました",
                BackendDownloadSuccess = "Sub-Store バックエンドのダウンロードが完了しました",
                BackendDownloadFailed = "Sub-Store バックエンドのダウンロードに失敗しました",
                DownloadError = "ダウンロードエラー: %s",
            ),
        BackupRestore =
            YumeStrings_Feature_BackupRestore(
                Section = "データバックアップ",
                ExportTitle = "バックアップを書き出し",
                ExportSummary = "設定、プロファイル、上書き、Sub-Store データを書き出します",
                RestoreTitle = "バックアップを復元",
                RestoreSummary = "バックアップファイルを選び、選択した方法でデータを復元します",
                ActionSection = "バックアップ操作",
                RestoreStrategySection = "復元方法",
                RestoreStrategyTitle = "既存データの扱い",
                RestoreOverwrite = "上書き",
                RestoreMerge = "統合",
                RestoreOverwriteSummary = "現在の設定とデータをバックアップの内容で置き換えます",
                RestoreMergeSummary = "既存データを保持してバックアップの不足項目を追加し、競合時は端末側を優先します",
                Cancel = "キャンセル",
                RestoreDialog =
                    YumeStrings_Feature_BackupRestore_RestoreDialog(
                        Title = "バックアップを復元しますか",
                        Message = "復元するとプロキシと Sub-Store が停止し、選択した方法で既存データを処理します",
                    ),
                Message =
                    YumeStrings_Feature_BackupRestore_Message(
                        ExportSuccess = "バックアップをエクスポートしました",
                        RestoreSuccess = "復元が完了しました.すべての画面を更新するにはアプリを再起動してください",
                    ),
                Error =
                    YumeStrings_Feature_BackupRestore_Error(
                        OpenOutputFailed = "バックアップファイルを書き込めません",
                        OpenInputFailed = "バックアップファイルを読み込めません",
                        OperationFailed = "操作に失敗しました: %s",
                    ),
            ),
    )

internal val RuYumeStrings_Feature: YumeStrings_Feature =
    YumeStrings_Feature(
        Title = "Лаборатория",
        ServiceStatus =
            YumeStrings_Feature_ServiceStatus(
                Section = "Sub-Store",
                SwitchStartSubStore = "Запустить службу Sub-Store",
                OpenSubStorePanel = "Открыть панель Sub-Store",
                AllowLan = "Разрешить доступ по LAN",
                AutoCloseModeTitle = "Таймер автозакрытия",
                RuntimeSection = "LAN и автозакрытие",
                AutoCloseModeAlwaysOn = "Всегда включено",
                AutoCloseMode5Min = "5 минут",
                AutoCloseMode10Min = "10 минут",
                AutoClosed = "Sub-Store автоматически закрыт",
            ),
        Panel =
            YumeStrings_Feature_Panel(
                Section = "Панель",
                SelectPanel = "Выбрать панель",
                OpenMode = "Протокол панели",
                OpenSection = "Способ открытия",
                Unknown = "Неизвестная панель",
                CreateShortcut = "Создать ярлык",
                CreateShortcutSummary = "Добавляет текущую панель на главный экран, открывается нажатием",
                ShortcutTitle = "Создать ярлык",
                ShortcutName = "Имя",
                ShortcutPickIcon = "Выбрать иконку",
                ShortcutResetIcon = "Сбросить",
            ),
        RemoteController =
            YumeStrings_Feature_RemoteController(
                Section = "Внешнее управление",
                ModeTitle = "Внешний контроллер",
                ModeSummary =
                    "Устройство берёт на себя управление внешним ядром (например, soft-роутером или устройством в локальной сети) и меняет его состояние через API; локальное ядро при этом приостанавливается, поэтому бэкенд должен быть доступен по сети",
                BackendSection = "Бэкенд и протокол",
                BackendSummary =
                    "Выберите управляемый бэкенд и протокол связи; протокол должен соответствовать сервису бэкенда, изменения применяются сразу",
                ManageSection = "Управление бэкендами",
                ControlBackend = "Управляющий бэкенд",
                AddBackend = "Добавить бэкенд",
                EditBackend = "Изменить бэкенд",
                Name = "Имя",
                Host = "IP / хост",
                Port = "Порт",
                Secret = "Секрет (необязательно)",
                Protocol = "Протокол",
                PortRangeError = "Порт должен быть в диапазоне 1-65535",
                Connected = "Подключено: режим %s",
                ConnectionFailed = "Ошибка подключения: %s",
                Delete = "Удалить",
            ),
        SubStore =
            YumeStrings_Feature_SubStore(
                Section = "Ресурсы",
                JavetLibraryReady = "Обновить среду выполнения и ресурсы",
                JavetLibraryDownload = "Установить среду выполнения и ресурсы",
                JavetDownloadSuccess = "Среда выполнения установлена",
                JavetDownloadFailed = "Не удалось установить среду выполнения",
                DownloadResourcesSummary = "Устанавливает среду выполнения, а также фронтенд и бэкенд Sub-Store",
                Not32Bit = "Sub-Store не поддерживает 32-битные устройства",
                DownloadSubStoreFirst = "Сначала скачайте ресурсы Sub-Store",
                JavetNotReady = "Сначала скачайте и установите среду выполнения",
                FrontendDownloadSuccess = "Фронтенд Sub-Store скачан",
                FrontendDownloadFailed = "Не удалось скачать фронтенд Sub-Store",
                BackendDownloadSuccess = "Бэкенд Sub-Store скачан",
                BackendDownloadFailed = "Не удалось скачать бэкенд Sub-Store",
                DownloadError = "Ошибка загрузки: %s",
            ),
        BackupRestore =
            YumeStrings_Feature_BackupRestore(
                Section = "Резервное копирование",
                ExportTitle = "Экспорт резервной копии",
                ExportSummary = "Экспорт настроек, профилей, переопределений и данных Sub-Store",
                RestoreTitle = "Восстановить резервную копию",
                RestoreSummary = "Выберите файл резервной копии и восстановите данные выбранным способом",
                ActionSection = "Действия с резервной копией",
                RestoreStrategySection = "Способ восстановления",
                RestoreStrategyTitle = "Обработка существующих данных",
                RestoreOverwrite = "Заменить",
                RestoreMerge = "Объединить",
                RestoreOverwriteSummary = "Заменить текущие настройки и данные резервной копией",
                RestoreMergeSummary = "Добавить недостающие данные из копии, сохранив существующие",
                Cancel = "Отмена",
                RestoreDialog =
                    YumeStrings_Feature_BackupRestore_RestoreDialog(
                        Title = "Восстановить резервную копию",
                        Message =
                            "Восстановление остановит прокси и Sub-Store, затем применит выбранный способ к существующим данным",
                    ),
                Message =
                    YumeStrings_Feature_BackupRestore_Message(
                        ExportSuccess = "Резервная копия успешно экспортирована",
                        RestoreSuccess =
                            "Восстановление завершено. Перезапустите приложение, чтобы обновить все экраны",
                    ),
                Error =
                    YumeStrings_Feature_BackupRestore_Error(
                        OpenOutputFailed = "Не удалось записать файл резервной копии",
                        OpenInputFailed = "Не удалось прочитать файл резервной копии",
                        OperationFailed = "Операция не удалась: %s",
                    ),
            ),
    )
