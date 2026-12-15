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

internal val ZhHansYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "分流与规则",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "连接、日志与规则",
                Routing = "分流",
            ),
        GeoX =
            YumeStrings_MetaFeature_GeoX(
                OnlineUpdateTitle = "更新Geo文件",
                OnlineUpdateSummary = "更新 GeoIP、GeoSite、Country、ASN 与 Model 文件，最近更新：%s",
            ),
        CustomRouting =
            YumeStrings_MetaFeature_CustomRouting(
                Title = "自定义分流",
                Summary = "需在订阅中启用自定义分流，并在此处勾选配置；未启用的分流不会生效",
                EditYaml = "编辑 YAML",
                ManualYamlPresetDiscarded = "已丢弃未保存的预设开关，以保护手写 YAML 内容",
                GroupTypeTitle = "策略组类型",
                GroupTypeUrlTest = "UrlTest",
                GroupTypeFallback = "Fallback",
                UrlTestRegionGroupTitle = "UrlTest 地区组",
                FallbackRegionGroupTitle = "Fallback 地区组",
                Region =
                    YumeStrings_MetaFeature_CustomRouting_Region(
                        HongKong = "香港自动组",
                        Taiwan = "台湾自动组",
                        Japan = "日本自动组",
                        Singapore = "新加坡自动组",
                        UnitedStates = "美国自动组",
                        Other = "冷门地区自动组",
                    ),
                Item =
                    YumeStrings_MetaFeature_CustomRouting_Item(
                        Proxy = "代理规则集",
                        Ads = "广告拦截",
                        China = "中国大陆直连",
                        Global = "境外地理规则",
                        Match = "兜底 MATCH",
                    ),
            ),
        RuntimeRules =
            YumeStrings_MetaFeature_RuntimeRules(
                Title = "规则",
                Summary = "查看并临时开关运行时规则",
            ),
        Download =
            YumeStrings_MetaFeature_Download(
                DialogTitle = "更新 GeoX",
                DownloadComplete = "下载完成：%d/%d",
            ),
    )

internal val ZhYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "分流與規則",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "連線、日誌與規則",
                Routing = "分流",
            ),
        GeoX =
            YumeStrings_MetaFeature_GeoX(
                OnlineUpdateTitle = "更新Geo檔案",
                OnlineUpdateSummary = "更新 GeoIP、GeoSite、Country、ASN 與 Model 檔案，最近更新：%s",
            ),
        CustomRouting =
            YumeStrings_MetaFeature_CustomRouting(
                Title = "自訂分流",
                Summary = "需在訂閱中啟用自訂分流，並在此處勾選設定；未啟用的分流不會生效",
                EditYaml = "編輯 YAML",
                ManualYamlPresetDiscarded = "已捨棄未儲存的預設切換，以保護手寫 YAML 內容",
                GroupTypeTitle = "策略組類型",
                GroupTypeUrlTest = "UrlTest",
                GroupTypeFallback = "Fallback",
                UrlTestRegionGroupTitle = "UrlTest 地區組",
                FallbackRegionGroupTitle = "Fallback 地區組",
                Region =
                    YumeStrings_MetaFeature_CustomRouting_Region(
                        HongKong = "香港自動群組",
                        Taiwan = "台灣自動群組",
                        Japan = "日本自動群組",
                        Singapore = "新加坡自動群組",
                        UnitedStates = "美國自動群組",
                        Other = "其他地區自動群組",
                    ),
                Item =
                    YumeStrings_MetaFeature_CustomRouting_Item(
                        Proxy = "代理規則集",
                        Ads = "廣告攔截",
                        China = "中國大陸直連",
                        Global = "境外地理規則",
                        Match = "最終 MATCH",
                    ),
            ),
        RuntimeRules =
            YumeStrings_MetaFeature_RuntimeRules(
                Title = "規則",
                Summary = "檢視並暫時開關執行中規則",
            ),
        Download =
            YumeStrings_MetaFeature_Download(
                DialogTitle = "線上更新 GeoX",
                DownloadComplete = "下載完成：%d/%d",
            ),
    )

internal val EnYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "Routing & Rules",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "Connections, logs, and rules",
                Routing = "Routing",
            ),
        GeoX =
            YumeStrings_MetaFeature_GeoX(
                OnlineUpdateTitle = "Update Geo Files",
                OnlineUpdateSummary = "Update GeoIP, GeoSite, Country, ASN, and Model files; last updated: %s",
            ),
        CustomRouting =
            YumeStrings_MetaFeature_CustomRouting(
                Title = "Custom Routing",
                Summary =
                    "Enable custom routing in the subscription and select a profile here; disabled profiles have no effect",
                EditYaml = "Edit YAML",
                ManualYamlPresetDiscarded = "Unsaved preset switches were discarded to protect manually edited YAML",
                GroupTypeTitle = "Group Types",
                GroupTypeUrlTest = "UrlTest",
                GroupTypeFallback = "Fallback",
                UrlTestRegionGroupTitle = "UrlTest Region Groups",
                FallbackRegionGroupTitle = "Fallback Region Groups",
                Region =
                    YumeStrings_MetaFeature_CustomRouting_Region(
                        HongKong = "Hong Kong Auto",
                        Taiwan = "Taiwan Auto",
                        Japan = "Japan Auto",
                        Singapore = "Singapore Auto",
                        UnitedStates = "United States Auto",
                        Other = "Other Regions Auto",
                    ),
                Item =
                    YumeStrings_MetaFeature_CustomRouting_Item(
                        Proxy = "Proxy Rules",
                        Ads = "Ad Blocking",
                        China = "Mainland China Direct",
                        Global = "Non-China Geo Rules",
                        Match = "Fallback MATCH",
                    ),
            ),
        RuntimeRules =
            YumeStrings_MetaFeature_RuntimeRules(
                Title = "Rules",
                Summary = "View and temporarily toggle runtime rules",
            ),
        Download =
            YumeStrings_MetaFeature_Download(
                DialogTitle = "Update GeoX Online",
                DownloadComplete = "Download complete: %d/%d",
            ),
    )

internal val JaYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "ルーティングとルール",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "接続、ログ、ルール",
                Routing = "ルーティング",
            ),
        GeoX =
            YumeStrings_MetaFeature_GeoX(
                OnlineUpdateTitle = "Geo ファイルを更新",
                OnlineUpdateSummary = "GeoIP、GeoSite、Country、ASN、Model ファイルを更新します；最終更新：%s",
            ),
        CustomRouting =
            YumeStrings_MetaFeature_CustomRouting(
                Title = "カスタムルーティング",
                Summary = "サブスクリプションでカスタムルーティングを有効にし、ここで設定を選択してください；無効な分流は反映されません",
                EditYaml = "YAML を編集",
                ManualYamlPresetDiscarded = "手動編集した YAML を保護するため、未保存のプリセット変更を破棄しました",
                GroupTypeTitle = "グループ種別",
                GroupTypeUrlTest = "UrlTest",
                GroupTypeFallback = "Fallback",
                UrlTestRegionGroupTitle = "UrlTest 地域グループ",
                FallbackRegionGroupTitle = "Fallback 地域グループ",
                Region =
                    YumeStrings_MetaFeature_CustomRouting_Region(
                        HongKong = "香港自動グループ",
                        Taiwan = "台湾自動グループ",
                        Japan = "日本自動グループ",
                        Singapore = "シンガポール自動グループ",
                        UnitedStates = "米国自動グループ",
                        Other = "その他の地域自動グループ",
                    ),
                Item =
                    YumeStrings_MetaFeature_CustomRouting_Item(
                        Proxy = "プロキシルール",
                        Ads = "広告ブロック",
                        China = "中国本土を直接接続",
                        Global = "中国国外の地域ルール",
                        Match = "最終 MATCH",
                    ),
            ),
        RuntimeRules =
            YumeStrings_MetaFeature_RuntimeRules(
                Title = "ルール",
                Summary = "実行中ルールの確認と一時的な切り替え",
            ),
        Download =
            YumeStrings_MetaFeature_Download(
                DialogTitle = "GeoX をオンライン更新",
                DownloadComplete = "ダウンロード完了: %d/%d",
            ),
    )

internal val RuYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "Маршрутизация и правила",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "Соединения, журналы и правила",
                Routing = "Маршрутизация",
            ),
        GeoX =
            YumeStrings_MetaFeature_GeoX(
                OnlineUpdateTitle = "Обновить Geo-файлы",
                OnlineUpdateSummary = "Обновляет файлы GeoIP, GeoSite, Country, ASN и Model; последнее обновление: %s",
            ),
        CustomRouting =
            YumeStrings_MetaFeature_CustomRouting(
                Title = "Своя маршрутизация",
                Summary =
                    "Включите свою маршрутизацию в подписке и выберите профиль здесь; отключённые профили не применяются",
                EditYaml = "Редактировать YAML",
                ManualYamlPresetDiscarded =
                    "Несохранённые изменения пресета отменены для защиты YAML, отредактированного вручную",
                GroupTypeTitle = "Типы групп",
                GroupTypeUrlTest = "UrlTest",
                GroupTypeFallback = "Fallback",
                UrlTestRegionGroupTitle = "Региональные группы UrlTest",
                FallbackRegionGroupTitle = "Региональные группы Fallback",
                Region =
                    YumeStrings_MetaFeature_CustomRouting_Region(
                        HongKong = "Автовыбор Гонконга",
                        Taiwan = "Автовыбор Тайваня",
                        Japan = "Автовыбор Японии",
                        Singapore = "Автовыбор Сингапура",
                        UnitedStates = "Автовыбор США",
                        Other = "Автовыбор других регионов",
                    ),
                Item =
                    YumeStrings_MetaFeature_CustomRouting_Item(
                        Proxy = "Правила прокси",
                        Ads = "Блокировка рекламы",
                        China = "Материковый Китай напрямую",
                        Global = "Геоправила вне Китая",
                        Match = "Финальный MATCH",
                    ),
            ),
        RuntimeRules =
            YumeStrings_MetaFeature_RuntimeRules(
                Title = "Правила",
                Summary = "Просмотр и временное переключение правил",
            ),
        Download =
            YumeStrings_MetaFeature_Download(
                DialogTitle = "Онлайн-обновление GeoX",
                DownloadComplete = "Загрузка завершена: %d/%d",
            ),
    )
