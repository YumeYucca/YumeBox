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

internal val ZhHansYumeStrings_AccessControl: YumeStrings_AccessControl =
    YumeStrings_AccessControl(
        Title = "访问控制",
        Filter = "筛选",
        Display = "显示",
        Search =
            YumeStrings_AccessControl_Search(
                Placeholder = "搜索应用",
                Empty = "没有匹配的应用",
            ),
        AppList =
            YumeStrings_AccessControl_AppList(
                ScreenTitle = "应用列表",
                Title = "应用列表 (%d 已选择)",
                Loading = "加载中",
            ),
        Settings =
            YumeStrings_AccessControl_Settings(
                Summary = "应用级代理的分流控制",
                Enabled = "启用访问控制",
                EnabledSummary = "按应用列表决定哪些应用走代理",
                ModeTitle = "代理模式",
                Title = "访问控制设置",
                ShowSystemApps = "显示系统应用",
                SelectedFirst = "已选应用优先",
                SortMode = "排序方式",
                SortModeCurrent = "当前：%s",
                BatchOperation = "批量操作",
                SelectAll = "全选",
                DeselectAll = "全不选",
                Invert = "反选",
                ImportExport = "导入/导出",
                Import = "从剪贴板导入",
                Export = "导出到剪贴板",
                ImportSuccess = "导入成功：%d 个包名",
                ExportSuccess = "已复制 %d 个包名到剪贴板",
                ImportFailed = "导入失败",
                ImportExportSummary = "通过剪贴板导入或导出已选择的应用包名",
                ImportStrategy = "导入策略",
                ImportMerge = "合并",
                ImportOverwrite = "覆盖",
                RegionQuickSelect = "地区快捷选择",
                ChinaApps = "中国应用",
                OverseasApps = "非中国应用",
                RegionSelectResult = "已按「%s」快捷选择，共 %d 个",
            ),
        SortMode =
            YumeStrings_AccessControl_SortMode(
                PackageName = "包名",
                Label = "应用名称",
                InstallTime = "安装时间",
                UpdateTime = "更新时间",
            ),
        Button =
            YumeStrings_AccessControl_Button(
                Cancel = "取消",
                Confirm = "确定",
            ),
    )

internal val ZhYumeStrings_AccessControl: YumeStrings_AccessControl =
    YumeStrings_AccessControl(
        Title = "存取控制",
        Filter = "篩選",
        Display = "顯示",
        Search =
            YumeStrings_AccessControl_Search(
                Placeholder = "搜尋應用",
                Empty = "沒有符合的應用",
            ),
        AppList =
            YumeStrings_AccessControl_AppList(
                ScreenTitle = "應用列表",
                Title = "應用列表 (%d 已選取)",
                Loading = "載入中",
            ),
        Settings =
            YumeStrings_AccessControl_Settings(
                Summary = "應用級代理的分流控制",
                Enabled = "啟用存取控制",
                EnabledSummary = "依應用列表決定哪些應用走代理",
                ModeTitle = "代理模式",
                Title = "存取控制設定",
                ShowSystemApps = "顯示系統應用",
                SelectedFirst = "已選應用優先",
                SortMode = "排序方式",
                SortModeCurrent = "目前：%s",
                BatchOperation = "批次操作",
                SelectAll = "全選",
                DeselectAll = "全不選",
                Invert = "反選",
                ImportExport = "匯入/匯出",
                Import = "從剪貼簿匯入",
                Export = "匯出到剪貼簿",
                ImportSuccess = "匯入成功：%d 個套件名稱",
                ExportSuccess = "已複製 %d 個套件名稱到剪貼簿",
                ImportFailed = "匯入失敗",
                ImportExportSummary = "透過剪貼簿匯入或匯出已選取的應用程式套件名稱",
                ImportStrategy = "匯入策略",
                ImportMerge = "合併",
                ImportOverwrite = "覆蓋",
                RegionQuickSelect = "地區快速選取",
                ChinaApps = "中國應用",
                OverseasApps = "非中國應用",
                RegionSelectResult = "已依「%s」快速選取，共 %d 個",
            ),
        SortMode =
            YumeStrings_AccessControl_SortMode(
                PackageName = "套件名稱",
                Label = "應用名稱",
                InstallTime = "安裝時間",
                UpdateTime = "更新時間",
            ),
        Button =
            YumeStrings_AccessControl_Button(
                Cancel = "取消",
                Confirm = "確定",
            ),
    )

internal val EnYumeStrings_AccessControl: YumeStrings_AccessControl =
    YumeStrings_AccessControl(
        Title = "Access Control",
        Filter = "Filter",
        Display = "Display",
        Search =
            YumeStrings_AccessControl_Search(
                Placeholder = "Search apps",
                Empty = "No matching apps",
            ),
        AppList =
            YumeStrings_AccessControl_AppList(
                ScreenTitle = "App List",
                Title = "App List (%d selected)",
                Loading = "Loading",
            ),
        Settings =
            YumeStrings_AccessControl_Settings(
                Summary = "App-level proxy routing",
                Enabled = "Enable access control",
                EnabledSummary = "Choose which apps are routed through the proxy",
                ModeTitle = "Proxy mode",
                Title = "Access Control Settings",
                ShowSystemApps = "Show System Apps",
                SelectedFirst = "Selected Apps First",
                SortMode = "Sort Mode",
                SortModeCurrent = "Current: %s",
                BatchOperation = "Batch Operation",
                SelectAll = "Select All",
                DeselectAll = "Deselect All",
                Invert = "Invert",
                ImportExport = "Import/Export",
                Import = "Import from Clipboard",
                Export = "Export to Clipboard",
                ImportSuccess = "Imported: %d package names",
                ExportSuccess = "Copied %d package names to clipboard",
                ImportFailed = "Import failed",
                ImportExportSummary = "Import or export selected package names via the clipboard",
                ImportStrategy = "Import strategy",
                ImportMerge = "Merge",
                ImportOverwrite = "Overwrite",
                RegionQuickSelect = "Region Quick Select",
                ChinaApps = "China Apps",
                OverseasApps = "Non-China Apps",
                RegionSelectResult = "Quick selected by \\\"%s\\\", total %d",
            ),
        SortMode =
            YumeStrings_AccessControl_SortMode(
                PackageName = "Package Name",
                Label = "App Name",
                InstallTime = "Install Time",
                UpdateTime = "Update Time",
            ),
        Button =
            YumeStrings_AccessControl_Button(
                Cancel = "Cancel",
                Confirm = "Confirm",
            ),
    )

internal val JaYumeStrings_AccessControl: YumeStrings_AccessControl =
    YumeStrings_AccessControl(
        Title = "アクセス制御",
        Filter = "フィルター",
        Display = "表示",
        Search =
            YumeStrings_AccessControl_Search(
                Placeholder = "アプリを検索",
                Empty = "一致するアプリがありません",
            ),
        AppList =
            YumeStrings_AccessControl_AppList(
                ScreenTitle = "アプリ一覧",
                Title = "アプリ一覧（%d 件選択中）",
                Loading = "読み込み中",
            ),
        Settings =
            YumeStrings_AccessControl_Settings(
                Summary = "アプリ単位のプロキシ制御",
                Enabled = "アクセス制御を有効にする",
                EnabledSummary = "アプリリストでプロキシ対象を決定します",
                ModeTitle = "プロキシモード",
                Title = "アクセス制御設定",
                ShowSystemApps = "システムアプリを表示",
                SelectedFirst = "選択済みを先頭に",
                SortMode = "並び替え",
                SortModeCurrent = "現在: %s",
                BatchOperation = "一括操作",
                SelectAll = "すべて選択",
                DeselectAll = "すべて解除",
                Invert = "選択を反転",
                ImportExport = "インポート/エクスポート",
                Import = "クリップボードからインポート",
                Export = "クリップボードへエクスポート",
                ImportSuccess = "インポート完了: パッケージ名 %d 件",
                ExportSuccess = "パッケージ名 %d 件をクリップボードにコピーしました",
                ImportFailed = "インポートに失敗しました",
                ImportExportSummary = "選択したパッケージ名をクリップボード経由でインポート/エクスポートします",
                ImportStrategy = "インポート方法",
                ImportMerge = "マージ",
                ImportOverwrite = "上書き",
                RegionQuickSelect = "地域クイック選択",
                ChinaApps = "中国向けアプリ",
                OverseasApps = "中国以外のアプリ",
                RegionSelectResult = "「%s」でクイック選択、合計 %d 件",
            ),
        SortMode =
            YumeStrings_AccessControl_SortMode(
                PackageName = "パッケージ名",
                Label = "アプリ名",
                InstallTime = "インストール日時",
                UpdateTime = "更新日時",
            ),
        Button =
            YumeStrings_AccessControl_Button(
                Cancel = "キャンセル",
                Confirm = "確定",
            ),
    )

internal val RuYumeStrings_AccessControl: YumeStrings_AccessControl =
    YumeStrings_AccessControl(
        Title = "Контроль доступа",
        Filter = "Фильтр",
        Display = "Отображение",
        Search =
            YumeStrings_AccessControl_Search(
                Placeholder = "Поиск приложений",
                Empty = "Нет подходящих приложений",
            ),
        AppList =
            YumeStrings_AccessControl_AppList(
                ScreenTitle = "Список приложений",
                Title = "Список приложений (выбрано: %d)",
                Loading = "Загрузка",
            ),
        Settings =
            YumeStrings_AccessControl_Settings(
                Summary = "Управление прокси по приложениям",
                Enabled = "Включить контроль доступа",
                EnabledSummary = "Выберите приложения для проксирования",
                ModeTitle = "Режим прокси",
                Title = "Настройки контроля доступа",
                ShowSystemApps = "Показывать системные приложения",
                SelectedFirst = "Выбранные сначала",
                SortMode = "Сортировка",
                SortModeCurrent = "Сейчас: %s",
                BatchOperation = "Пакетные действия",
                SelectAll = "Выбрать все",
                DeselectAll = "Снять выбор",
                Invert = "Инвертировать",
                ImportExport = "Импорт/экспорт",
                Import = "Импорт из буфера",
                Export = "Экспорт в буфер",
                ImportSuccess = "Импортировано имён пакетов: %d",
                ExportSuccess = "Скопировано имён пакетов в буфер: %d",
                ImportFailed = "Импорт не удался",
                ImportExportSummary = "Импорт и экспорт имён выбранных пакетов через буфер обмена",
                ImportStrategy = "Стратегия импорта",
                ImportMerge = "Объединить",
                ImportOverwrite = "Перезаписать",
                RegionQuickSelect = "Быстрый выбор по региону",
                ChinaApps = "Китайские приложения",
                OverseasApps = "Некитайские приложения",
                RegionSelectResult = "Быстрый выбор «%s», всего %d",
            ),
        SortMode =
            YumeStrings_AccessControl_SortMode(
                PackageName = "Имя пакета",
                Label = "Название приложения",
                InstallTime = "Время установки",
                UpdateTime = "Время обновления",
            ),
        Button =
            YumeStrings_AccessControl_Button(
                Cancel = "Отмена",
                Confirm = "Подтвердить",
            ),
    )
