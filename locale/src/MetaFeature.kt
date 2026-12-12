package com.github.yumeyucca.yumebox.core.locale

internal val ZhHansYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "分流与规则",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "连接、日志与规则",
                LogsAndConnections = "日志与连接",
                LogsAndConnectionsSummary = "查看内核运行日志与当前连接，便于排查连接问题",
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
        AgeKey =
            YumeStrings_MetaFeature_AgeKey(
                Section = "Age 密钥",
                Summary = "生成用于 Age 加密的 X25519 或 mlkem768-x25519 密钥对，公钥可用于配置，私钥请妥善保管",
                X25519Title = "X25519",
                HybridTitle = "mlkem768-x25519",
                SecretKey = "私钥",
                PublicKey = "公钥",
                Generate = "生成",
                DerivePublicKey = "推导公钥",
                InvalidSecretKey = "私钥格式无效",
            ),
    )

internal val ZhYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "分流與規則",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "連線、日誌與規則",
                LogsAndConnections = "日誌與連線",
                LogsAndConnectionsSummary = "檢視核心執行日誌與目前連線，便於排查連線問題",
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
        AgeKey =
            YumeStrings_MetaFeature_AgeKey(
                Section = "Age 金鑰",
                Summary = "產生用於 Age 加密的 X25519 或 mlkem768-x25519 金鑰對，公鑰可用於設定，私鑰請妥善保管",
                X25519Title = "X25519",
                HybridTitle = "mlkem768-x25519",
                SecretKey = "私鑰",
                PublicKey = "公鑰",
                Generate = "產生",
                DerivePublicKey = "推導公鑰",
                InvalidSecretKey = "私鑰格式無效",
            ),
    )

internal val EnYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "Routing & Rules",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "Connections, logs, and rules",
                LogsAndConnections = "Logs & Connections",
                LogsAndConnectionsSummary =
                    "View kernel logs and current connections to troubleshoot connection issues",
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
        AgeKey =
            YumeStrings_MetaFeature_AgeKey(
                Section = "Age Keys",
                Summary =
                    "Generate an X25519 or mlkem768-x25519 key pair for Age encryption; use the public key in your configuration and keep the secret key safe",
                X25519Title = "X25519",
                HybridTitle = "mlkem768-x25519",
                SecretKey = "Secret Key",
                PublicKey = "Public Key",
                Generate = "Generate",
                DerivePublicKey = "Derive Public",
                InvalidSecretKey = "Invalid secret key",
            ),
    )

internal val JaYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "ルーティングとルール",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "接続、ログ、ルール",
                LogsAndConnections = "ログと接続",
                LogsAndConnectionsSummary = "カーネルログと現在の接続を確認し、接続の問題を調査できます",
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
        AgeKey =
            YumeStrings_MetaFeature_AgeKey(
                Section = "Age キー",
                Summary = "Age 暗号化用の X25519 または mlkem768-x25519 キーペアを生成します；公開鍵は設定に使用でき、秘密鍵は安全に保管してください",
                X25519Title = "X25519",
                HybridTitle = "mlkem768-x25519",
                SecretKey = "秘密鍵",
                PublicKey = "公開鍵",
                Generate = "生成",
                DerivePublicKey = "公開鍵を導出",
                InvalidSecretKey = "秘密鍵の形式が正しくありません",
            ),
    )

internal val RuYumeStrings_MetaFeature: YumeStrings_MetaFeature =
    YumeStrings_MetaFeature(
        Title = "Маршрутизация и правила",
        Section =
            YumeStrings_MetaFeature_Section(
                ConnectionAndTraffic = "Соединения, журналы и правила",
                LogsAndConnections = "Журналы и соединения",
                LogsAndConnectionsSummary = "Просмотр журналов ядра и текущих соединений для диагностики подключений",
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
        AgeKey =
            YumeStrings_MetaFeature_AgeKey(
                Section = "Ключи Age",
                Summary =
                    "Создайте пару ключей X25519 или mlkem768-x25519 для шифрования Age; открытый ключ можно использовать в конфигурации, а секретный ключ следует хранить в безопасности",
                X25519Title = "X25519",
                HybridTitle = "mlkem768-x25519",
                SecretKey = "Секретный ключ",
                PublicKey = "Открытый ключ",
                Generate = "Сгенерировать",
                DerivePublicKey = "Вывести открытый ключ",
                InvalidSecretKey = "Неверный секретный ключ",
            ),
    )
