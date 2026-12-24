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

internal val ZhHansYumeStrings_Connection: YumeStrings_Connection =
    YumeStrings_Connection(
        Title = "连接",
        Summary = "查看当前活动连接",
        Tab =
            YumeStrings_Connection_Tab(
                Active = "活动中",
                Closed = "已关闭",
            ),
        Search = "搜索",
        SearchHint = "搜索主机、进程",
        SortBy = "排序",
        Sort =
            YumeStrings_Connection_Sort(
                Time = "时间",
                Upload = "上传",
                Download = "下载",
                Host = "主机",
            ),
        ChainCount = "x%d",
        RelativeTime =
            YumeStrings_Connection_RelativeTime(
                JustNow = "刚刚",
                MinutesAgo = "%d 分钟前",
                HoursAgo = "%d 小时前",
                DaysAgo = "%d 天前",
                Date = "%02d-%02d",
            ),
        Detail =
            YumeStrings_Connection_Detail(
                Title = "连接详情",
                Action =
                    YumeStrings_Connection_Detail_Action(
                        Interrupting = "正在打断连接",
                        Interrupt = "打断连接",
                    ),
                Section =
                    YumeStrings_Connection_Detail_Section(
                        Info = "连接信息",
                        Rule = "规则",
                        Chain = "代理链路",
                    ),
                Label =
                    YumeStrings_Connection_Detail_Label(
                        Host = "目标主机",
                        Protocol = "协议",
                        Process = "进程",
                        SourceAddress = "源地址",
                        DestinationAddress = "目标地址",
                        Duration = "连接时长",
                        Upload = "上传",
                        Download = "下载",
                        Type = "类型",
                        Content = "内容",
                        Chain = "链路",
                    ),
            ),
        Loading = "加载中",
        Empty = "暂无活动连接",
        NoResults = "没有匹配的连接",
    )

internal val ZhYumeStrings_Connection: YumeStrings_Connection =
    YumeStrings_Connection(
        Title = "連線",
        Summary = "檢視目前作用中連線",
        Tab =
            YumeStrings_Connection_Tab(
                Active = "作用中",
                Closed = "已關閉",
            ),
        Search = "搜尋",
        SearchHint = "搜尋主機、程序",
        SortBy = "排序",
        Sort =
            YumeStrings_Connection_Sort(
                Time = "時間",
                Upload = "上傳",
                Download = "下載",
                Host = "主機",
            ),
        ChainCount = "x%d",
        RelativeTime =
            YumeStrings_Connection_RelativeTime(
                JustNow = "剛剛",
                MinutesAgo = "%d 分鐘前",
                HoursAgo = "%d 小時前",
                DaysAgo = "%d 天前",
                Date = "%02d-%02d",
            ),
        Detail =
            YumeStrings_Connection_Detail(
                Title = "連線詳情",
                Action =
                    YumeStrings_Connection_Detail_Action(
                        Interrupting = "正在中斷連線",
                        Interrupt = "中斷連線",
                    ),
                Section =
                    YumeStrings_Connection_Detail_Section(
                        Info = "連線資訊",
                        Rule = "規則",
                        Chain = "代理鏈路",
                    ),
                Label =
                    YumeStrings_Connection_Detail_Label(
                        Host = "目標主機",
                        Protocol = "協定",
                        Process = "程序",
                        SourceAddress = "來源位址",
                        DestinationAddress = "目標位址",
                        Duration = "連線時長",
                        Upload = "上傳",
                        Download = "下載",
                        Type = "類型",
                        Content = "內容",
                        Chain = "鏈路",
                    ),
            ),
        Loading = "載入中",
        Empty = "暫無作用中連線",
        NoResults = "沒有符合的連線",
    )

internal val EnYumeStrings_Connection: YumeStrings_Connection =
    YumeStrings_Connection(
        Title = "Connections",
        Summary = "View active connections",
        Tab =
            YumeStrings_Connection_Tab(
                Active = "Active",
                Closed = "Closed",
            ),
        Search = "Search",
        SearchHint = "Search host, process",
        SortBy = "Sort by",
        Sort =
            YumeStrings_Connection_Sort(
                Time = "Time",
                Upload = "Upload",
                Download = "Download",
                Host = "Host",
            ),
        ChainCount = "x%d",
        RelativeTime =
            YumeStrings_Connection_RelativeTime(
                JustNow = "Just now",
                MinutesAgo = "%d minutes ago",
                HoursAgo = "%d hours ago",
                DaysAgo = "%d days ago",
                Date = "%02d-%02d",
            ),
        Detail =
            YumeStrings_Connection_Detail(
                Title = "Connection Details",
                Action =
                    YumeStrings_Connection_Detail_Action(
                        Interrupting = "Interrupting connection",
                        Interrupt = "Interrupt connection",
                    ),
                Section =
                    YumeStrings_Connection_Detail_Section(
                        Info = "Connection Info",
                        Rule = "Rule",
                        Chain = "Proxy Chain",
                    ),
                Label =
                    YumeStrings_Connection_Detail_Label(
                        Host = "Host",
                        Protocol = "Protocol",
                        Process = "Process",
                        SourceAddress = "Source Address",
                        DestinationAddress = "Destination Address",
                        Duration = "Duration",
                        Upload = "Upload",
                        Download = "Download",
                        Type = "Type",
                        Content = "Content",
                        Chain = "Chain",
                    ),
            ),
        Loading = "Loading",
        Empty = "No active connections",
        NoResults = "No matching connections",
    )

internal val JaYumeStrings_Connection: YumeStrings_Connection =
    YumeStrings_Connection(
        Title = "接続",
        Summary = "アクティブな接続を表示",
        Tab =
            YumeStrings_Connection_Tab(
                Active = "アクティブ",
                Closed = "終了済み",
            ),
        Search = "検索",
        SearchHint = "ホスト、プロセスを検索",
        SortBy = "並び替え",
        Sort =
            YumeStrings_Connection_Sort(
                Time = "時間",
                Upload = "アップロード",
                Download = "ダウンロード",
                Host = "ホスト",
            ),
        ChainCount = "x%d",
        RelativeTime =
            YumeStrings_Connection_RelativeTime(
                JustNow = "たった今",
                MinutesAgo = "%d 分前",
                HoursAgo = "%d 時間前",
                DaysAgo = "%d 日前",
                Date = "%02d-%02d",
            ),
        Detail =
            YumeStrings_Connection_Detail(
                Title = "接続の詳細",
                Action =
                    YumeStrings_Connection_Detail_Action(
                        Interrupting = "接続を切断中",
                        Interrupt = "接続を切断",
                    ),
                Section =
                    YumeStrings_Connection_Detail_Section(
                        Info = "接続情報",
                        Rule = "ルール",
                        Chain = "プロキシチェーン",
                    ),
                Label =
                    YumeStrings_Connection_Detail_Label(
                        Host = "ホスト",
                        Protocol = "プロトコル",
                        Process = "プロセス",
                        SourceAddress = "送信元アドレス",
                        DestinationAddress = "宛先アドレス",
                        Duration = "接続時間",
                        Upload = "アップロード",
                        Download = "ダウンロード",
                        Type = "種類",
                        Content = "内容",
                        Chain = "チェーン",
                    ),
            ),
        Loading = "読み込み中",
        Empty = "アクティブな接続はありません",
        NoResults = "一致する接続がありません",
    )

internal val RuYumeStrings_Connection: YumeStrings_Connection =
    YumeStrings_Connection(
        Title = "Соединения",
        Summary = "Просмотр активных соединений",
        Tab =
            YumeStrings_Connection_Tab(
                Active = "Активные",
                Closed = "Закрытые",
            ),
        Search = "Поиск",
        SearchHint = "Поиск хоста, процесса",
        SortBy = "Сортировка",
        Sort =
            YumeStrings_Connection_Sort(
                Time = "Время",
                Upload = "Отдача",
                Download = "Загрузка",
                Host = "Хост",
            ),
        ChainCount = "x%d",
        RelativeTime =
            YumeStrings_Connection_RelativeTime(
                JustNow = "Только что",
                MinutesAgo = "%d мин. назад",
                HoursAgo = "%d ч. назад",
                DaysAgo = "%d дн. назад",
                Date = "%02d-%02d",
            ),
        Detail =
            YumeStrings_Connection_Detail(
                Title = "Сведения о соединении",
                Action =
                    YumeStrings_Connection_Detail_Action(
                        Interrupting = "Прерывание соединения",
                        Interrupt = "Прервать соединение",
                    ),
                Section =
                    YumeStrings_Connection_Detail_Section(
                        Info = "Информация о соединении",
                        Rule = "Правило",
                        Chain = "Цепочка прокси",
                    ),
                Label =
                    YumeStrings_Connection_Detail_Label(
                        Host = "Хост",
                        Protocol = "Протокол",
                        Process = "Процесс",
                        SourceAddress = "Адрес источника",
                        DestinationAddress = "Адрес назначения",
                        Duration = "Длительность",
                        Upload = "Отдача",
                        Download = "Загрузка",
                        Type = "Тип",
                        Content = "Содержимое",
                        Chain = "Цепочка",
                    ),
            ),
        Loading = "Загрузка",
        Empty = "Нет активных соединений",
        NoResults = "Нет подходящих соединений",
    )
