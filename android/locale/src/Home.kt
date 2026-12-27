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

internal val ZhHansYumeStrings_Home: YumeStrings_Home =
    YumeStrings_Home(
        Message =
            YumeStrings_Home_Message(
                ConfigSwitched = "配置已切换",
                ConfigSwitchFailed = "配置切换失败：%s",
                Preparing = "正在准备",
                BuiltinGeoRequired = "Geo 数据未就绪，请检查可用空间并重启应用",
                StartFailed = "启动失败：%s",
                RuntimeUnavailable = "内核运行时不可用，请重试",
                StopFailed = "停止失败：%s",
            ),
        Control =
            YumeStrings_Home_Control(
                Start = "启动",
                Stop = "停止",
            ),
        NodeInfo = YumeStrings_Home_NodeInfo(DelayValue = "%dms"),
        Traffic =
            YumeStrings_Home_Traffic(
                UpShort = "UP",
                DownShort = "DOWN",
                Upload = "上传",
                Download = "下载",
                NoProfile = "无配置",
            ),
        Status =
            YumeStrings_Home_Status(
                Connecting = "连接中",
                Disconnecting = "断开中",
                Running = "运行中",
                Lost = "失联",
            ),
        Settings =
            YumeStrings_Home_Settings(
                Title = "编辑",
                Quote = "一言",
                Author = "作者",
                SidebarBlur = "侧边栏模糊",
                BlendMode = "混色模式",
                BlendNone = "无",
                BlendInfoThin = "信息 · 轻薄",
                BlendInfoRegular = "信息 · 标准",
                BlendColoredThin = "彩色 · 轻薄",
                BlendColoredRegular = "彩色 · 标准",
                BlendColoredThick = "彩色 · 厚重",
                BlendPuredRegular = "纯色 · 标准",
                BlendPuredThick = "纯色 · 厚重",
                BlendOverlayThin = "叠加 · 轻薄",
                BlendOverlayThick = "叠加 · 厚重",
                BlurRadius = "模糊半径",
                BlurUnavailable = "当前未启用背景模糊",
                Noise = "噪点",
                Brightness = "亮度",
                Contrast = "对比度",
                Saturation = "饱和度",
                ResetDefaults = "恢复默认设置",
                ExpandSidebar = "展开侧边栏",
                StatusBarSpacing = "增加状态栏间隔",
                ChangeWallpaper = "更换壁纸",
                Wallpaper = "壁纸",
            ),
        PreviewGuide =
            YumeStrings_Home_PreviewGuide(
                Title = "欢迎使用 YumeBox",
                Description = "点亮底部「启动」，一键连接",
                Next = "下一个",
                Start = "开始使用",
                WallpaperTitle = "更换壁纸",
                WallpaperDescription = "长按壁纸，从相册换图",
                SwipeTitle = "左右滑动",
                SwipeDescription = "横向滑动首页，切换代理、配置和设置页面",
                AddTitle = "设置系统壁纸",
                AddDescription = "开启开关并完成权限申请，让首页使用当前系统壁纸",
            ),
        Update =
            YumeStrings_Home_Update(
                Title = "发现新版本",
                Action = "更新",
                Later = "稍后",
                IconDescription = "发现新版本",
                NoNotes = "暂无更新说明",
                DownloadFailed = "下载更新失败，请稍后重试",
            ),
    )

internal val ZhYumeStrings_Home: YumeStrings_Home =
    YumeStrings_Home(
        Message =
            YumeStrings_Home_Message(
                ConfigSwitched = "設定檔已切換",
                ConfigSwitchFailed = "設定檔切換失敗：%s",
                Preparing = "準備中",
                BuiltinGeoRequired = "Geo 資料尚未就緒，請檢查可用空間並重新啟動應用程式",
                StartFailed = "啟動失敗：%s",
                RuntimeUnavailable = "核心執行環境不可用，請重試",
                StopFailed = "停止失敗：%s",
            ),
        Control =
            YumeStrings_Home_Control(
                Start = "啟動",
                Stop = "停止",
            ),
        NodeInfo = YumeStrings_Home_NodeInfo(DelayValue = "%dms"),
        Traffic =
            YumeStrings_Home_Traffic(
                UpShort = "UP",
                DownShort = "DOWN",
                Upload = "上傳",
                Download = "下載",
                NoProfile = "無設定檔",
            ),
        Status =
            YumeStrings_Home_Status(
                Connecting = "連線中",
                Disconnecting = "斷線中",
                Running = "執行中",
                Lost = "失聯",
            ),
        Settings =
            YumeStrings_Home_Settings(
                Title = "編輯",
                Quote = "一言",
                Author = "作者",
                SidebarBlur = "側邊欄模糊",
                BlendMode = "混色模式",
                BlendNone = "無",
                BlendInfoThin = "資訊 · 輕薄",
                BlendInfoRegular = "資訊 · 標準",
                BlendColoredThin = "彩色 · 輕薄",
                BlendColoredRegular = "彩色 · 標準",
                BlendColoredThick = "彩色 · 厚重",
                BlendPuredRegular = "純色 · 標準",
                BlendPuredThick = "純色 · 厚重",
                BlendOverlayThin = "疊加 · 輕薄",
                BlendOverlayThick = "疊加 · 厚重",
                BlurRadius = "模糊半徑",
                BlurUnavailable = "目前未啟用背景模糊",
                Noise = "雜訊",
                Brightness = "亮度",
                Contrast = "對比度",
                Saturation = "飽和度",
                ResetDefaults = "還原預設設定",
                ExpandSidebar = "展開側邊欄",
                StatusBarSpacing = "增加狀態列間隔",
                ChangeWallpaper = "更換桌布",
                Wallpaper = "桌布",
            ),
        PreviewGuide =
            YumeStrings_Home_PreviewGuide(
                Title = "歡迎使用 YumeBox",
                Description = "點亮底部「啟動」，一鍵連線",
                Next = "下一個",
                Start = "開始使用",
                WallpaperTitle = "更換桌布",
                WallpaperDescription = "長按桌布，從相簿換圖",
                SwipeTitle = "左右滑動",
                SwipeDescription = "橫向滑動首頁，切換代理、設定檔和設定頁面",
                AddTitle = "設定系統桌布",
                AddDescription = "開啟開關並完成權限申請，讓首頁使用目前的系統桌布",
            ),
        Update =
            YumeStrings_Home_Update(
                Title = "發現新版本",
                Action = "更新",
                Later = "稍後",
                IconDescription = "發現新版本",
                NoNotes = "暫無更新說明",
                DownloadFailed = "下載更新失敗，請稍後再試",
            ),
    )

internal val EnYumeStrings_Home: YumeStrings_Home =
    YumeStrings_Home(
        Message =
            YumeStrings_Home_Message(
                ConfigSwitched = "Config switched",
                ConfigSwitchFailed = "Config switch failed: %s",
                Preparing = "Preparing",
                BuiltinGeoRequired = "Geo data is unavailable. Check free storage and restart the app.",
                StartFailed = "Start failed: %s",
                RuntimeUnavailable = "Runtime is unavailable. Please try again",
                StopFailed = "Stop failed: %s",
            ),
        Control =
            YumeStrings_Home_Control(
                Start = "Start",
                Stop = "Stop",
            ),
        NodeInfo = YumeStrings_Home_NodeInfo(DelayValue = "%dms"),
        Traffic =
            YumeStrings_Home_Traffic(
                UpShort = "UP",
                DownShort = "DOWN",
                Upload = "UPLOAD",
                Download = "DOWNLOAD",
                NoProfile = "No Profile",
            ),
        Status =
            YumeStrings_Home_Status(
                Connecting = "Connecting",
                Disconnecting = "Disconnecting",
                Running = "Running",
                Lost = "Disconnected",
            ),
        Settings =
            YumeStrings_Home_Settings(
                Title = "Edit",
                Quote = "Quote",
                Author = "Author",
                SidebarBlur = "Sidebar blur",
                BlendMode = "Blend Mode",
                BlendNone = "None",
                BlendInfoThin = "Info Thin",
                BlendInfoRegular = "Info Regular",
                BlendColoredThin = "Colored Thin",
                BlendColoredRegular = "Colored Regular",
                BlendColoredThick = "Colored Thick",
                BlendPuredRegular = "Pured Regular",
                BlendPuredThick = "Pured Thick",
                BlendOverlayThin = "Overlay Thin",
                BlendOverlayThick = "Overlay Thick",
                BlurRadius = "Blur radius",
                BlurUnavailable = "Background blur is off",
                Noise = "Noise",
                Brightness = "Brightness",
                Contrast = "Contrast",
                Saturation = "Saturation",
                ResetDefaults = "Restore defaults",
                ExpandSidebar = "Expand sidebar",
                StatusBarSpacing = "Add status bar spacing",
                ChangeWallpaper = "Change wallpaper",
                Wallpaper = "Wallpaper",
            ),
        PreviewGuide =
            YumeStrings_Home_PreviewGuide(
                Title = "Welcome to YumeBox",
                Description = "Tap Start at the bottom to connect",
                Next = "Next",
                Start = "Get started",
                WallpaperTitle = "Change wallpaper",
                WallpaperDescription = "Long-press the wallpaper to pick from your album",
                SwipeTitle = "Swipe pages",
                SwipeDescription = "Swipe across Home to switch to Proxy, Profiles, and Settings",
                AddTitle = "Set System Wallpaper",
                AddDescription = "Enable the switch and grant access to use your current system wallpaper",
            ),
        Update =
            YumeStrings_Home_Update(
                Title = "New version available",
                Action = "Update",
                Later = "Later",
                IconDescription = "Update available",
                NoNotes = "No release notes",
                DownloadFailed = "Failed to download the update. Please try again later",
            ),
    )

internal val JaYumeStrings_Home: YumeStrings_Home =
    YumeStrings_Home(
        Message =
            YumeStrings_Home_Message(
                ConfigSwitched = "設定を切り替えました",
                ConfigSwitchFailed = "設定の切り替えに失敗しました: %s",
                Preparing = "準備中",
                BuiltinGeoRequired = "Geo データを使用できません。空き容量を確認し、アプリを再起動してください。",
                StartFailed = "開始に失敗しました: %s",
                RuntimeUnavailable = "ランタイムを利用できません.もう一度お試しください",
                StopFailed = "停止に失敗しました: %s",
            ),
        Control =
            YumeStrings_Home_Control(
                Start = "開始",
                Stop = "停止",
            ),
        NodeInfo = YumeStrings_Home_NodeInfo(DelayValue = "%dms"),
        Traffic =
            YumeStrings_Home_Traffic(
                UpShort = "UP",
                DownShort = "DOWN",
                Upload = "アップロード",
                Download = "ダウンロード",
                NoProfile = "プロファイルなし",
            ),
        Status =
            YumeStrings_Home_Status(
                Connecting = "接続中",
                Disconnecting = "切断中",
                Running = "実行中",
                Lost = "切断されました",
            ),
        Settings =
            YumeStrings_Home_Settings(
                Title = "編集",
                Quote = "一言",
                Author = "作者",
                SidebarBlur = "サイドバーのぼかし",
                BlendMode = "ブレンドモード",
                BlendNone = "なし",
                BlendInfoThin = "情報・薄め",
                BlendInfoRegular = "情報・標準",
                BlendColoredThin = "カラー・薄め",
                BlendColoredRegular = "カラー・標準",
                BlendColoredThick = "カラー・濃いめ",
                BlendPuredRegular = "単色・標準",
                BlendPuredThick = "単色・濃いめ",
                BlendOverlayThin = "オーバーレイ・薄め",
                BlendOverlayThick = "オーバーレイ・濃いめ",
                BlurRadius = "ぼかしの半径",
                BlurUnavailable = "背景のぼかしはオフです",
                Noise = "ノイズ",
                Brightness = "明るさ",
                Contrast = "コントラスト",
                Saturation = "彩度",
                ResetDefaults = "初期設定に戻す",
                ExpandSidebar = "サイドバーを展開",
                StatusBarSpacing = "ステータスバーの余白を追加",
                ChangeWallpaper = "壁紙を変更",
                Wallpaper = "壁紙",
            ),
        PreviewGuide =
            YumeStrings_Home_PreviewGuide(
                Title = "YumeBox へようこそ",
                Description = "下部の「開始」をタップして接続します",
                Next = "次へ",
                Start = "はじめる",
                WallpaperTitle = "壁紙を変更",
                WallpaperDescription = "壁紙を長押ししてアルバムから選びます",
                SwipeTitle = "ページをスワイプ",
                SwipeDescription = "ホームを横にスワイプしてプロキシ、プロファイル、設定を切り替え",
                AddTitle = "システム壁紙を設定",
                AddDescription = "スイッチをオンにして権限を許可すると、現在のシステム壁紙を使用できます",
            ),
        Update =
            YumeStrings_Home_Update(
                Title = "新しいバージョンがあります",
                Action = "更新",
                Later = "後で",
                IconDescription = "新しいバージョンがあります",
                NoNotes = "更新内容はありません",
                DownloadFailed = "更新のダウンロードに失敗しました。後でもう一度お試しください",
            ),
    )

internal val RuYumeStrings_Home: YumeStrings_Home =
    YumeStrings_Home(
        Message =
            YumeStrings_Home_Message(
                ConfigSwitched = "Профиль переключён",
                ConfigSwitchFailed = "Не удалось переключить профиль: %s",
                Preparing = "Подготовка",
                BuiltinGeoRequired = "Данные Geo недоступны. Проверьте свободное место и перезапустите приложение.",
                StartFailed = "Не удалось запустить: %s",
                RuntimeUnavailable = "Среда выполнения недоступна. Повторите попытку",
                StopFailed = "Не удалось остановить: %s",
            ),
        Control =
            YumeStrings_Home_Control(
                Start = "Старт",
                Stop = "Стоп",
            ),
        NodeInfo = YumeStrings_Home_NodeInfo(DelayValue = "%dms"),
        Traffic =
            YumeStrings_Home_Traffic(
                UpShort = "UP",
                DownShort = "DOWN",
                Upload = "ОТПРАВКА",
                Download = "СКАЧИВАНИЕ",
                NoProfile = "Нет профиля",
            ),
        Status =
            YumeStrings_Home_Status(
                Connecting = "Подключение",
                Disconnecting = "Отключение",
                Running = "Работает",
                Lost = "Связь потеряна",
            ),
        Settings =
            YumeStrings_Home_Settings(
                Title = "Редактировать",
                Quote = "Цитата",
                Author = "Автор",
                SidebarBlur = "Размытие боковой панели",
                BlendMode = "Смешивание",
                BlendNone = "Нет",
                BlendInfoThin = "Инфо · лёгкий",
                BlendInfoRegular = "Инфо · обычный",
                BlendColoredThin = "Цвет · лёгкий",
                BlendColoredRegular = "Цвет · обычный",
                BlendColoredThick = "Цвет · плотный",
                BlendPuredRegular = "Чистый · обычный",
                BlendPuredThick = "Чистый · плотный",
                BlendOverlayThin = "Наложение · лёгкое",
                BlendOverlayThick = "Наложение · плотное",
                BlurRadius = "Радиус размытия",
                BlurUnavailable = "Размытие фона отключено",
                Noise = "Шум",
                Brightness = "Яркость",
                Contrast = "Контраст",
                Saturation = "Насыщенность",
                ResetDefaults = "Восстановить настройки по умолчанию",
                ExpandSidebar = "Развернуть боковую панель",
                StatusBarSpacing = "Добавить отступ под строкой состояния",
                ChangeWallpaper = "Сменить обои",
                Wallpaper = "Обои",
            ),
        PreviewGuide =
            YumeStrings_Home_PreviewGuide(
                Title = "Добро пожаловать в YumeBox",
                Description = "Нажмите «Старт» внизу, чтобы подключиться",
                Next = "Далее",
                Start = "Начать",
                WallpaperTitle = "Сменить обои",
                WallpaperDescription = "Удерживайте обои, чтобы выбрать изображение из альбома",
                SwipeTitle = "Листайте страницы",
                SwipeDescription = "Смахивайте по главному экрану, чтобы перейти к прокси, профилям и настройкам",
                AddTitle = "Установить системные обои",
                AddDescription =
                    "Включите переключатель и предоставьте доступ для использования текущих системных обоев",
            ),
        Update =
            YumeStrings_Home_Update(
                Title = "Доступна новая версия",
                Action = "Обновить",
                Later = "Позже",
                IconDescription = "Доступно обновление",
                NoNotes = "Описание обновления отсутствует",
                DownloadFailed = "Не удалось скачать обновление. Повторите попытку позже",
            ),
    )
