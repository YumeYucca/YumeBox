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

internal val ZhHansYumeStrings_Component: YumeStrings_Component =
    YumeStrings_Component(
        ProfileCard =
            YumeStrings_Component_ProfileCard(
                Update = "更新",
                Export = "导出",
                Edit = "编辑",
                Preview = "预览",
                Delete = "删除",
                Share = "分享",
                ShareFile = "文件分享",
                ShareLink = "链接分享",
                Enable = "启用",
                Disable = "禁用",
                CurrentProfile = "当前配置",
                NotEnabled = "未启用",
                RemoteSubscription = "远程订阅",
                LocalFile = "本地文件",
                LocalConfig = "本地配置文件",
                ClickToUpdate = "点击更新获取订阅信息",
                Traffic = "流量：%s / %s (%d%%)",
                UsedTraffic = "已用：%s",
                ExpireAt = "到期：%s (剩余%d 天)",
                ExpireToday = "到期：今天",
                Expired = "已过期：%s",
                RemainingOfTotal = "/ %s",
                ExpireInDays = "%d 天后到期",
                ExpireInMonths = "%d 个月后到期",
                ExpireInYears = "%d 年后到期",
                ExpireInPermanent = "永不过期",
                ExpireTodayShort = "今天到期",
                ExpiredShort = "已过期",
                JustNow = "刚刚",
                MinutesAgo = "%d 分钟前",
                HoursAgo = "%d 小时前",
                DaysAgo = "%d 天前",
            ),
        WebView = YumeStrings_Component_WebView(InvalidUrl = "无效的 URL"),
        Selector =
            YumeStrings_Component_Selector(
                NotModify = "不修改",
                Enable = "启用",
                Disable = "禁用",
                Replace = "替换",
                Prepend = "前置",
                Append = "后置",
                Merge = "合并",
            ),
        Navigation = YumeStrings_Component_Navigation(Back = "返回"),
        Message =
            YumeStrings_Component_Message(
                Confirm = "确定",
                Hint = "提示",
                Error = "错误",
                Success = "成功",
            ),
        Button =
            YumeStrings_Component_Button(
                Cancel = "取消",
                Confirm = "确定",
                Clear = "清除",
                Copy = "复制",
            ),
        Flag = YumeStrings_Component_Flag(ContentDescription = "%s 旗帜"),
        Loading = YumeStrings_Component_Loading(Starting = "启动中"),
        ConfigInput =
            YumeStrings_Component_ConfigInput(
                PortLabel = "端口号 (留空表示不修改)",
                CountItems = "%d 项",
            ),
        BottomBar =
            YumeStrings_Component_BottomBar(
                Home = "首页",
                Proxy = "代理",
                Config = "配置",
                Setting = "设置",
            ),
        Editor =
            YumeStrings_Component_Editor(
                CountItems = "共 %d 项",
                Action = YumeStrings_Component_Editor_Action(Search = "搜索"),
                Dialog =
                    YumeStrings_Component_Editor_Dialog(
                        AddTitle = "添加条目",
                        EditTitle = "编辑条目",
                        ResetTitle = "重置确认",
                        ResetMessage = "清空所有条目并恢复为不修改状态",
                    ),
                Empty =
                    YumeStrings_Component_Editor_Empty(
                        Title = "暂无条目",
                        Hint = "点击右上角按钮添加",
                    ),
                Error =
                    YumeStrings_Component_Editor_Error(
                        KeyEmpty = "键不能为空",
                        KeyExists = "键已存在",
                    ),
                Rule =
                    YumeStrings_Component_Editor_Rule(
                        Type = "规则类型",
                        Target = "目标",
                        Content = "规则内容",
                        Src = "源 IP",
                        NoResolve = "不解析",
                        TargetReject = "REJECT",
                        TargetDirect = "DIRECT",
                        TargetMatch = "MATCH",
                        ErrorContentRequired = "规则内容不能为空",
                    ),
            ),
    )

internal val ZhYumeStrings_Component: YumeStrings_Component =
    YumeStrings_Component(
        ProfileCard =
            YumeStrings_Component_ProfileCard(
                Update = "更新",
                Export = "匯出",
                Edit = "編輯",
                Preview = "預覽",
                Delete = "刪除",
                Share = "分享",
                ShareFile = "檔案分享",
                ShareLink = "連結分享",
                Enable = "啟用",
                Disable = "停用",
                CurrentProfile = "目前設定檔",
                NotEnabled = "未啟用",
                RemoteSubscription = "遠端訂閱",
                LocalFile = "本機檔案",
                LocalConfig = "本機設定檔",
                ClickToUpdate = "點一下更新以取得訂閱資訊",
                Traffic = "流量：%s / %s (%d%%)",
                UsedTraffic = "已用：%s",
                ExpireAt = "到期：%s (剩餘 %d 天)",
                ExpireToday = "到期：今天",
                Expired = "已過期：%s",
                RemainingOfTotal = "/ %s",
                ExpireInDays = "%d 天後到期",
                ExpireInMonths = "%d 個月後到期",
                ExpireInYears = "%d 年後到期",
                ExpireInPermanent = "永不過期",
                ExpireTodayShort = "今天到期",
                ExpiredShort = "已過期",
                JustNow = "剛剛",
                MinutesAgo = "%d 分鐘前",
                HoursAgo = "%d 小時前",
                DaysAgo = "%d 天前",
            ),
        WebView = YumeStrings_Component_WebView(InvalidUrl = "無效的 URL"),
        Selector =
            YumeStrings_Component_Selector(
                NotModify = "不修改",
                Enable = "啟用",
                Disable = "停用",
                Replace = "取代",
                Prepend = "前置",
                Append = "後置",
                Merge = "合併",
            ),
        Navigation = YumeStrings_Component_Navigation(Back = "返回"),
        Message =
            YumeStrings_Component_Message(
                Confirm = "確定",
                Hint = "提示",
                Error = "錯誤",
                Success = "成功",
            ),
        Button =
            YumeStrings_Component_Button(
                Cancel = "取消",
                Confirm = "確定",
                Clear = "清除",
                Copy = "複製",
            ),
        Flag = YumeStrings_Component_Flag(ContentDescription = "%s 旗幟"),
        Loading = YumeStrings_Component_Loading(Starting = "啟動中"),
        ConfigInput =
            YumeStrings_Component_ConfigInput(
                PortLabel = "連接埠 (留空表示不修改)",
                CountItems = "%d 項",
            ),
        BottomBar =
            YumeStrings_Component_BottomBar(
                Home = "首頁",
                Proxy = "代理",
                Config = "設定檔",
                Setting = "設定",
            ),
        Editor =
            YumeStrings_Component_Editor(
                CountItems = "共 %d 項",
                Action = YumeStrings_Component_Editor_Action(Search = "搜尋"),
                Dialog =
                    YumeStrings_Component_Editor_Dialog(
                        AddTitle = "新增項目",
                        EditTitle = "編輯項目",
                        ResetTitle = "重設確認",
                        ResetMessage = "清空所有項目並恢復為不修改狀態",
                    ),
                Empty =
                    YumeStrings_Component_Editor_Empty(
                        Title = "暫無項目",
                        Hint = "點右上角按鈕新增",
                    ),
                Error =
                    YumeStrings_Component_Editor_Error(
                        KeyEmpty = "鍵不能為空",
                        KeyExists = "鍵已存在",
                    ),
                Rule =
                    YumeStrings_Component_Editor_Rule(
                        Type = "規則類型",
                        Target = "目標",
                        Content = "規則內容",
                        Src = "來源 IP",
                        NoResolve = "不解析",
                        TargetReject = "REJECT",
                        TargetDirect = "DIRECT",
                        TargetMatch = "MATCH",
                        ErrorContentRequired = "規則內容不能為空",
                    ),
            ),
    )

internal val EnYumeStrings_Component: YumeStrings_Component =
    YumeStrings_Component(
        ProfileCard =
            YumeStrings_Component_ProfileCard(
                Update = "Update",
                Export = "Export",
                Edit = "Edit",
                Preview = "Preview",
                Delete = "Delete",
                Share = "Share",
                ShareFile = "Share file",
                ShareLink = "Share link",
                Enable = "Enable",
                Disable = "Disable",
                CurrentProfile = "Current profile",
                NotEnabled = "Not enabled",
                RemoteSubscription = "Remote Subscription",
                LocalFile = "Local File",
                LocalConfig = "Local Configuration",
                ClickToUpdate = "Click update to get subscription info",
                Traffic = "Traffic: %s / %s (%d%%)",
                UsedTraffic = "Used: %s",
                ExpireAt = "Expires: %s (%d days left)",
                ExpireToday = "Expires: Today",
                Expired = "Expired: %s",
                RemainingOfTotal = "/ %s",
                ExpireInDays = "%d days left",
                ExpireInMonths = "%d months left",
                ExpireInYears = "%d years left",
                ExpireInPermanent = "Permanent",
                ExpireTodayShort = "Expires today",
                ExpiredShort = "Expired",
                JustNow = "Just now",
                MinutesAgo = "%d min ago",
                HoursAgo = "%d hours ago",
                DaysAgo = "%d days ago",
            ),
        WebView = YumeStrings_Component_WebView(InvalidUrl = "Invalid URL"),
        Selector =
            YumeStrings_Component_Selector(
                NotModify = "Don't Modify",
                Enable = "Enable",
                Disable = "Disable",
                Replace = "Replace",
                Prepend = "Prepend",
                Append = "Append",
                Merge = "Merge",
            ),
        Navigation = YumeStrings_Component_Navigation(Back = "Back"),
        Message =
            YumeStrings_Component_Message(
                Confirm = "Confirm",
                Hint = "Hint",
                Error = "Error",
                Success = "Success",
            ),
        Button =
            YumeStrings_Component_Button(
                Cancel = "Cancel",
                Confirm = "Confirm",
                Clear = "Clear",
                Copy = "Copy",
            ),
        Flag = YumeStrings_Component_Flag(ContentDescription = "%s flag"),
        Loading = YumeStrings_Component_Loading(Starting = "Starting"),
        ConfigInput =
            YumeStrings_Component_ConfigInput(
                PortLabel = "Port (leave empty to not modify)",
                CountItems = "%d items",
            ),
        BottomBar =
            YumeStrings_Component_BottomBar(
                Home = "Home",
                Proxy = "Proxy",
                Config = "Config",
                Setting = "Settings",
            ),
        Editor =
            YumeStrings_Component_Editor(
                CountItems = "Total %d items",
                Action = YumeStrings_Component_Editor_Action(Search = "Search"),
                Dialog =
                    YumeStrings_Component_Editor_Dialog(
                        AddTitle = "Add Entry",
                        EditTitle = "Edit Entry",
                        ResetTitle = "Confirm Reset",
                        ResetMessage = "Clear all entries and restore to unmodified state",
                    ),
                Empty =
                    YumeStrings_Component_Editor_Empty(
                        Title = "No Entries",
                        Hint = "Click top-right button to add",
                    ),
                Error =
                    YumeStrings_Component_Editor_Error(
                        KeyEmpty = "Key cannot be empty",
                        KeyExists = "Key already exists",
                    ),
                Rule =
                    YumeStrings_Component_Editor_Rule(
                        Type = "Rule Type",
                        Target = "Target",
                        Content = "Rule Content",
                        Src = "Src IP",
                        NoResolve = "No Resolve",
                        TargetReject = "REJECT",
                        TargetDirect = "DIRECT",
                        TargetMatch = "MATCH",
                        ErrorContentRequired = "Rule content cannot be empty",
                    ),
            ),
    )

internal val JaYumeStrings_Component: YumeStrings_Component =
    YumeStrings_Component(
        ProfileCard =
            YumeStrings_Component_ProfileCard(
                Update = "更新",
                Export = "エクスポート",
                Edit = "編集",
                Preview = "プレビュー",
                Delete = "削除",
                Share = "共有",
                ShareFile = "ファイルを共有",
                ShareLink = "リンクを共有",
                Enable = "有効にする",
                Disable = "無効にする",
                CurrentProfile = "現在のプロファイル",
                NotEnabled = "未使用",
                RemoteSubscription = "リモート購読",
                LocalFile = "ローカルファイル",
                LocalConfig = "ローカル設定",
                ClickToUpdate = "更新をタップして購読情報を取得",
                Traffic = "通信量: %s / %s (%d%%)",
                UsedTraffic = "使用済み: %s",
                ExpireAt = "期限: %s (残り %d 日)",
                ExpireToday = "期限: 今日",
                Expired = "期限切れ: %s",
                RemainingOfTotal = "/ %s",
                ExpireInDays = "残り %d 日",
                ExpireInMonths = "残り %d ヶ月",
                ExpireInYears = "残り %d 年",
                ExpireInPermanent = "無期限",
                ExpireTodayShort = "今日まで",
                ExpiredShort = "期限切れ",
                JustNow = "たった今",
                MinutesAgo = "%d 分前",
                HoursAgo = "%d 時間前",
                DaysAgo = "%d 日前",
            ),
        WebView = YumeStrings_Component_WebView(InvalidUrl = "無効な URL"),
        Selector =
            YumeStrings_Component_Selector(
                NotModify = "変更しない",
                Enable = "有効",
                Disable = "無効",
                Replace = "置換",
                Prepend = "先頭に追加",
                Append = "末尾に追加",
                Merge = "マージ",
            ),
        Navigation = YumeStrings_Component_Navigation(Back = "戻る"),
        Message =
            YumeStrings_Component_Message(
                Confirm = "確認",
                Hint = "ヒント",
                Error = "エラー",
                Success = "成功",
            ),
        Button =
            YumeStrings_Component_Button(
                Cancel = "キャンセル",
                Confirm = "確定",
                Clear = "クリア",
                Copy = "コピー",
            ),
        Flag = YumeStrings_Component_Flag(ContentDescription = "%s の旗"),
        Loading = YumeStrings_Component_Loading(Starting = "開始中"),
        ConfigInput =
            YumeStrings_Component_ConfigInput(
                PortLabel = "ポート (空欄で変更しない)",
                CountItems = "%d 件",
            ),
        BottomBar =
            YumeStrings_Component_BottomBar(
                Home = "ホーム",
                Proxy = "プロキシ",
                Config = "設定",
                Setting = "設定",
            ),
        Editor =
            YumeStrings_Component_Editor(
                CountItems = "合計 %d 件",
                Action = YumeStrings_Component_Editor_Action(Search = "検索"),
                Dialog =
                    YumeStrings_Component_Editor_Dialog(
                        AddTitle = "項目を追加",
                        EditTitle = "項目を編集",
                        ResetTitle = "リセットの確認",
                        ResetMessage = "すべての項目を消去し、未変更状態に戻しますか",
                    ),
                Empty =
                    YumeStrings_Component_Editor_Empty(
                        Title = "項目がありません",
                        Hint = "右上のボタンで追加",
                    ),
                Error =
                    YumeStrings_Component_Editor_Error(
                        KeyEmpty = "キーは空にできません",
                        KeyExists = "キーは既に存在します",
                    ),
                Rule =
                    YumeStrings_Component_Editor_Rule(
                        Type = "ルール種別",
                        Target = "ターゲット",
                        Content = "ルール内容",
                        Src = "送信元 IP",
                        NoResolve = "解決しない",
                        TargetReject = "REJECT",
                        TargetDirect = "DIRECT",
                        TargetMatch = "MATCH",
                        ErrorContentRequired = "ルール内容は空にできません",
                    ),
            ),
    )

internal val RuYumeStrings_Component: YumeStrings_Component =
    YumeStrings_Component(
        ProfileCard =
            YumeStrings_Component_ProfileCard(
                Update = "Обновить",
                Export = "Экспорт",
                Edit = "Изменить",
                Preview = "Просмотр",
                Delete = "Удалить",
                Share = "Поделиться",
                ShareFile = "Поделиться файлом",
                ShareLink = "Поделиться ссылкой",
                Enable = "Включить",
                Disable = "Отключить",
                CurrentProfile = "Текущий профиль",
                NotEnabled = "Не включено",
                RemoteSubscription = "Удалённая подписка",
                LocalFile = "Локальный файл",
                LocalConfig = "Локальная конфигурация",
                ClickToUpdate = "Нажмите «Обновить», чтобы получить сведения о подписке",
                Traffic = "Трафик: %s / %s (%d%%)",
                UsedTraffic = "Использовано: %s",
                ExpireAt = "Истекает: %s (осталось %d дн.)",
                ExpireToday = "Истекает: сегодня",
                Expired = "Истекло: %s",
                RemainingOfTotal = "/ %s",
                ExpireInDays = "осталось %d дн",
                ExpireInMonths = "осталось %d мес",
                ExpireInYears = "осталось %d г",
                ExpireInPermanent = "Бессрочно",
                ExpireTodayShort = "истекает сегодня",
                ExpiredShort = "истёк",
                JustNow = "Только что",
                MinutesAgo = "%d мин. назад",
                HoursAgo = "%d ч. назад",
                DaysAgo = "%d дн. назад",
            ),
        WebView = YumeStrings_Component_WebView(InvalidUrl = "Недействительный URL"),
        Selector =
            YumeStrings_Component_Selector(
                NotModify = "Не изменять",
                Enable = "Включить",
                Disable = "Отключить",
                Replace = "Заменить",
                Prepend = "В начало",
                Append = "В конец",
                Merge = "Объединить",
            ),
        Navigation = YumeStrings_Component_Navigation(Back = "Назад"),
        Message =
            YumeStrings_Component_Message(
                Confirm = "Подтвердить",
                Hint = "Подсказка",
                Error = "Ошибка",
                Success = "Успешно",
            ),
        Button =
            YumeStrings_Component_Button(
                Cancel = "Отмена",
                Confirm = "Подтвердить",
                Clear = "Очистить",
                Copy = "Копировать",
            ),
        Flag = YumeStrings_Component_Flag(ContentDescription = "Флаг %s"),
        Loading = YumeStrings_Component_Loading(Starting = "Запуск"),
        ConfigInput =
            YumeStrings_Component_ConfigInput(
                PortLabel = "Порт (оставьте пустым, чтобы не менять)",
                CountItems = "Элементов: %d",
            ),
        BottomBar =
            YumeStrings_Component_BottomBar(
                Home = "Главная",
                Proxy = "Прокси",
                Config = "Профили",
                Setting = "Настройки",
            ),
        Editor =
            YumeStrings_Component_Editor(
                CountItems = "Всего %d",
                Action = YumeStrings_Component_Editor_Action(Search = "Поиск"),
                Dialog =
                    YumeStrings_Component_Editor_Dialog(
                        AddTitle = "Добавить запись",
                        EditTitle = "Изменить запись",
                        ResetTitle = "Подтвердить сброс",
                        ResetMessage = "Очистить все записи и вернуть неизменённое состояние",
                    ),
                Empty =
                    YumeStrings_Component_Editor_Empty(
                        Title = "Нет записей",
                        Hint = "Нажмите кнопку справа сверху, чтобы добавить",
                    ),
                Error =
                    YumeStrings_Component_Editor_Error(
                        KeyEmpty = "Ключ не может быть пустым",
                        KeyExists = "Ключ уже существует",
                    ),
                Rule =
                    YumeStrings_Component_Editor_Rule(
                        Type = "Тип правила",
                        Target = "Цель",
                        Content = "Содержимое правила",
                        Src = "IP источника",
                        NoResolve = "Не разрешать",
                        TargetReject = "REJECT",
                        TargetDirect = "DIRECT",
                        TargetMatch = "MATCH",
                        ErrorContentRequired = "Содержимое правила не может быть пустым",
                    ),
            ),
    )
