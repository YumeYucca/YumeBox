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

internal val ZhHansYumeStrings_Providers: YumeStrings_Providers =
    YumeStrings_Providers(
        Title = "外部资源",
        TabTitle = "资源",
        Loading = "正在获取外部资源",
        Action =
            YumeStrings_Providers_Action(
                UpdateAll = "更新全部",
                Refresh = "刷新",
                Update = "更新",
                Upload = "上传",
                Operation = "操作",
            ),
        Empty =
            YumeStrings_Providers_Empty(
                NotRunning = "代理未启动",
                NotRunningHint = "请先启动代理服务以查看外部资源",
                NoProviders = "暂无外部资源",
                NoProvidersHint = "当前配置未包含外部资源",
            ),
        Type =
            YumeStrings_Providers_Type(
                ProxyProviders = "代理提供者 (%d)",
                RuleProviders = "规则提供者 (%d)",
            ),
        VehicleType =
            YumeStrings_Providers_VehicleType(
                Http = "HTTP",
                File = "文件",
                Inline = "内联",
                Compatible = "兼容",
            ),
        Message =
            YumeStrings_Providers_Message(
                FetchFailed = "获取外部资源失败: %s",
                UpdateSuccess = "%s 更新成功",
                UpdateFailed = "更新失败: %s",
                AllUpdated = "全部更新完成",
                UploadSuccess = "%s 上传成功",
                UploadFailed = "上传失败: %s",
            ),
    )

internal val ZhYumeStrings_Providers: YumeStrings_Providers =
    YumeStrings_Providers(
        Title = "外部資源",
        TabTitle = "資源",
        Loading = "正在取得外部資源",
        Action =
            YumeStrings_Providers_Action(
                UpdateAll = "更新全部",
                Refresh = "重新整理",
                Update = "更新",
                Upload = "上傳",
                Operation = "操作",
            ),
        Empty =
            YumeStrings_Providers_Empty(
                NotRunning = "代理未啟動",
                NotRunningHint = "請先啟動代理服務以檢視外部資源",
                NoProviders = "暫無外部資源",
                NoProvidersHint = "目前設定檔未包含外部資源",
            ),
        Type =
            YumeStrings_Providers_Type(
                ProxyProviders = "代理提供者 (%d)",
                RuleProviders = "規則提供者 (%d)",
            ),
        VehicleType =
            YumeStrings_Providers_VehicleType(
                Http = "HTTP",
                File = "檔案",
                Inline = "內嵌",
                Compatible = "相容",
            ),
        Message =
            YumeStrings_Providers_Message(
                FetchFailed = "取得外部資源失敗: %s",
                UpdateSuccess = "%s 更新成功",
                UpdateFailed = "更新失敗: %s",
                AllUpdated = "全部更新完成",
                UploadSuccess = "%s 上傳成功",
                UploadFailed = "上傳失敗: %s",
            ),
    )

internal val EnYumeStrings_Providers: YumeStrings_Providers =
    YumeStrings_Providers(
        Title = "External Resources",
        TabTitle = "Resources",
        Loading = "Loading external resources",
        Action =
            YumeStrings_Providers_Action(
                UpdateAll = "Update All",
                Refresh = "Refresh",
                Update = "Update",
                Upload = "Upload",
                Operation = "Operation",
            ),
        Empty =
            YumeStrings_Providers_Empty(
                NotRunning = "Proxy not running",
                NotRunningHint = "Please start proxy service to view external resources",
                NoProviders = "No external resources",
                NoProvidersHint = "Current profile doesn't contain external resources",
            ),
        Type =
            YumeStrings_Providers_Type(
                ProxyProviders = "Proxy Providers (%d)",
                RuleProviders = "Rule Providers (%d)",
            ),
        VehicleType =
            YumeStrings_Providers_VehicleType(
                Http = "HTTP",
                File = "File",
                Inline = "Inline",
                Compatible = "Compatible",
            ),
        Message =
            YumeStrings_Providers_Message(
                FetchFailed = "Failed to fetch resources: %s",
                UpdateSuccess = "%s updated successfully",
                UpdateFailed = "Update failed: %s",
                AllUpdated = "All updated",
                UploadSuccess = "%s uploaded successfully",
                UploadFailed = "Upload failed: %s",
            ),
    )

internal val JaYumeStrings_Providers: YumeStrings_Providers =
    YumeStrings_Providers(
        Title = "外部リソース",
        TabTitle = "リソース",
        Loading = "外部リソースを取得中",
        Action =
            YumeStrings_Providers_Action(
                UpdateAll = "すべて更新",
                Refresh = "再読み込み",
                Update = "更新",
                Upload = "アップロード",
                Operation = "操作",
            ),
        Empty =
            YumeStrings_Providers_Empty(
                NotRunning = "プロキシが起動していません",
                NotRunningHint = "外部リソースを表示するにはプロキシを開始してください",
                NoProviders = "外部リソースがありません",
                NoProvidersHint = "現在のプロファイルに外部リソースがありません",
            ),
        Type =
            YumeStrings_Providers_Type(
                ProxyProviders = "プロキシプロバイダー (%d)",
                RuleProviders = "ルールプロバイダー (%d)",
            ),
        VehicleType =
            YumeStrings_Providers_VehicleType(
                Http = "HTTP",
                File = "ファイル",
                Inline = "インライン",
                Compatible = "互換",
            ),
        Message =
            YumeStrings_Providers_Message(
                FetchFailed = "リソースの取得に失敗しました: %s",
                UpdateSuccess = "%s を更新しました",
                UpdateFailed = "更新に失敗しました: %s",
                AllUpdated = "すべて更新しました",
                UploadSuccess = "%s をアップロードしました",
                UploadFailed = "アップロードに失敗しました: %s",
            ),
    )

internal val RuYumeStrings_Providers: YumeStrings_Providers =
    YumeStrings_Providers(
        Title = "Внешние ресурсы",
        TabTitle = "Ресурсы",
        Loading = "Загрузка внешних ресурсов",
        Action =
            YumeStrings_Providers_Action(
                UpdateAll = "Обновить все",
                Refresh = "Перезагрузить",
                Update = "Обновить",
                Upload = "Загрузить",
                Operation = "Действие",
            ),
        Empty =
            YumeStrings_Providers_Empty(
                NotRunning = "Прокси не запущен",
                NotRunningHint = "Запустите прокси, чтобы просмотреть внешние ресурсы",
                NoProviders = "Нет внешних ресурсов",
                NoProvidersHint = "В текущем профиле нет внешних ресурсов",
            ),
        Type =
            YumeStrings_Providers_Type(
                ProxyProviders = "Провайдеры прокси (%d)",
                RuleProviders = "Провайдеры правил (%d)",
            ),
        VehicleType =
            YumeStrings_Providers_VehicleType(
                Http = "HTTP",
                File = "Файл",
                Inline = "Встроенный",
                Compatible = "Совместимый",
            ),
        Message =
            YumeStrings_Providers_Message(
                FetchFailed = "Не удалось получить ресурсы: %s",
                UpdateSuccess = "%s успешно обновлён",
                UpdateFailed = "Обновление не удалось: %s",
                AllUpdated = "Все обновлены",
                UploadSuccess = "%s успешно загружен",
                UploadFailed = "Загрузка не удалась: %s",
            ),
    )
