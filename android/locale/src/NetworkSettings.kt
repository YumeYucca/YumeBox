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

internal val ZhHansYumeStrings_NetworkSettings: YumeStrings_NetworkSettings =
    YumeStrings_NetworkSettings(
        Title = "网络设置",
        Section =
            YumeStrings_NetworkSettings_Section(
                VpnOptions = "服务配置",
                Advanced = "高级选项",
                ProxyOptions = "访问控制",
                Kernel = "内核",
            ),
        Advanced =
            YumeStrings_NetworkSettings_Advanced(
                DisableOverrideTitle = "禁用所有覆写",
                DisableOverrideSummary = "开启后直接运行原配置（含 Tun、eBPF 参数），不再应用任何覆写",
                ServiceOptionsSummary = "当前运行模式对应的服务参数",
            ),
        RunMode =
            YumeStrings_NetworkSettings_RunMode(
                SectionTitle = "运行模式",
                CurrentTitle = "当前模式",
                VpnServiceTitle = "Vpn Service",
                VpnServiceSummary = "系统 VPN 全局代理",
                TunTitle = "Tun",
                TunSummary = "需要 Root 的虚拟网卡",
                EbpfTitle = "eBPF",
                EbpfSummary = "需要 Root 的 eBPF 转发代理",
                Notice = "Vpn Service 兼容性最好；Tun、eBPF 性能更好，但需要 Root 权限",
            ),
        VpnOptions =
            YumeStrings_NetworkSettings_VpnOptions(
                ProtocolSectionTitle = "协议",
                ProtocolSectionSummary = "Vpn Service 使用的协议栈",
                NetworkSectionTitle = "网络",
                NetworkSectionSummary = "私有网络绕过、应用绕过与系统代理",
                DnsSectionTitle = "DNS 与 IPv6",
                DnsSectionSummary = "DNS 劫持与 IPv6 运行",
                BypassPrivateTitle = "绕过私有网络",
                DnsHijackTitle = "DNS 劫持",
                AllowBypassTitle = "允许应用绕过",
                EnableIpv6Title = "运行 IPv6",
                SystemProxyTitle = "VPN 系统代理",
            ),
        TunOptions =
            YumeStrings_NetworkSettings_TunOptions(
                Title = "Tun 配置",
                InterfaceSectionTitle = "网卡",
                InterfaceSectionSummary = "虚拟网卡名称与 MTU",
                ProtocolSectionTitle = "协议",
                ProtocolSectionSummary = "协议栈与 DNS 处理方式",
                RoutingSectionTitle = "路由",
                RoutingSectionSummary = "自动路由、严格路由、重定向与 IPv6",
                IfNameTitle = "虚拟网卡",
                MtuTitle = "MTU",
                StackTitle = "协议栈",
                StackSystem = "System",
                StackGVisor = "gVisor",
                StackMixed = "Mixed",
                StackMips = "MIPS",
                AutoRouteTitle = "自动路由",
                StrictRouteTitle = "严格路由",
                AutoRedirectTitle = "自动重定向",
                DnsModeTitle = "DNS 模式",
                DnsRedirHost = "RedirHost",
                DnsFakeIp = "FakeIP",
                Ipv6Title = "启用 IPv6",
            ),
        Kernel =
            YumeStrings_NetworkSettings_Kernel(
                VersionTitle = "内核版本",
                DownloadSummary = "从 GitHub 下载或更新内核，可多选",
                SelectionSummary = "下载后，在「当前内核」中选择要使用的版本。切换内核会重启正在运行的代理服务。",
                DownloadSelection = "已选 %d 项，共 %s。默认全选，取消勾选不需要的内核后，点右上角的 ✓ 下载并安装。",
                PreferredChannel = "连接方式",
                ActiveTitle = "当前内核",
                ControlChannelTitle = "控制通道",
                ControlChannelIpcFirst = "IPC 优先",
                ControlChannelHttp = "HTTP 优先",
                SectionSummary =
                    "YumeBox 通过控制通道切换节点、读取流量统计。这里的选择不影响代理流量的走向。\n\n" +
                        "IPC 指进程间通信。应用通过本机套接字直接连接内核，通常选「IPC 优先」即可。若 IPC 受限，可选「HTTP 优先」，通过控制器端口连接。\n\n" +
                        "连接失败时会尝试可用的备用通道。旧版内核仅支持 IPC。",
                BundledAlpha = "内置 Alpha",
                RefreshTitle = "重新获取列表",
                Fetching = "获取中",
                Installing = "下载中",
                DownloadTitle = "下载内核",
                FetchFailed = "获取内核失败",
                DownloadFailed = "下载内核失败",
                DownloadButton = "下载",
            ),
        ProxyOptions =
            YumeStrings_NetworkSettings_ProxyOptions(
                AccessControlModeTitle = "访问控制模式",
                AllowAll = "允许所有",
                AllowSelected = "允许选择",
                RejectSelected = "拒绝选择",
                ManageAccessControlTitle = "管理访问控制列表",
            ),
        WifiAutomation =
            YumeStrings_NetworkSettings_WifiAutomation(
                Title = "Wi-Fi 自动化",
                EnabledTitle = "启用",
                WifiNameHeading = "Wi-Fi 名称",
                NetworkChangeSection = "网络切换",
                OtherWifiTitle = "连接其他 Wi-Fi 时",
                NoWifiTitle = "未连接 Wi-Fi 时",
                AddCurrent = "添加当前 Wi-Fi",
                AddManual = "手动添加 Wi-Fi",
                Scan = "扫描 Wi-Fi",
                Scanning = "正在扫描 Wi-Fi",
                ScanEmpty = "未扫描到可添加的 Wi-Fi",
                ScanUnavailable = "无法扫描 Wi-Fi.请检查 Wi-Fi、位置权限和系统位置信息",
                ManualDialogTitle = "添加 Wi-Fi",
                EditDialogTitle = "编辑 Wi-Fi",
                ManualDialogLabel = "Wi-Fi 名称",
                StartAction = "启动 VPN",
                StopAction = "停止 VPN",
                KeepAction = "不操作",
                ActionTitle = "连接时",
                ProfileAction = "切换到配置",
                NoSwitchAction = "不切换",
                EmptyRules = "尚未添加 Wi-Fi 规则",
                VpnOnly = "Wi-Fi 自动化仅在 VPN 模式下可用",
                PermissionTitle = "允许读取 Wi-Fi 名称",
                PermissionMessage =
                    "Android 将 Wi-Fi 名称视为位置敏感信息.YumeBox 只在你开启自动化或点击扫描 Wi-Fi 时使用精确位置权限，在本机匹配规则或显示扫描结果；不会读取 GPS 或上传 Wi-Fi 名称",
                ApproximateTitle = "需要精确位置",
                ApproximateMessage = "大致位置仍会隐藏 Wi-Fi 名称.请允许精确位置后继续",
                DeniedTitle = "需要位置权限",
                DeniedMessage = "授予位置权限前，Wi-Fi 自动化会保持关闭",
                SettingsTitle = "在设置中启用位置权限",
                SettingsMessage = "系统不再显示权限请求.请在“应用信息 > 权限 > 位置”中选择“仅在使用应用期间允许”，并启用精确位置",
                LocationTitle = "开启系统位置信息",
                LocationMessage = "系统位置关闭时，Android 会隐藏 Wi-Fi 名称.YumeBox 不会读取 GPS",
                Grant = "授予权限",
                OpenSettings = "前往设置",
                TurnOnLocation = "开启位置信息",
                Added = "已添加 Wi-Fi 规则",
                Duplicate = "该 Wi-Fi 已在规则中",
                NoWifi = "未检测到 Wi-Fi 连接",
                Unavailable = "无法读取 Wi-Fi 名称.请检查位置权限和系统位置信息",
            ),
        Error =
            YumeStrings_NetworkSettings_Error(
                VpnDenied = "VPN 权限被拒绝",
                RootRequired = "Root 模式需要 YumeBox 已获取可用的 Root 权限",
            ),
    )

internal val ZhYumeStrings_NetworkSettings: YumeStrings_NetworkSettings =
    YumeStrings_NetworkSettings(
        Title = "網路設定",
        Section =
            YumeStrings_NetworkSettings_Section(
                VpnOptions = "服務設定",
                Advanced = "進階選項",
                ProxyOptions = "存取控制",
                Kernel = "核心",
            ),
        Advanced =
            YumeStrings_NetworkSettings_Advanced(
                DisableOverrideTitle = "停用所有覆寫",
                DisableOverrideSummary = "開啟後直接執行原設定（含 Tun、eBPF 參數），不再套用任何覆寫",
                ServiceOptionsSummary = "目前執行模式對應的服務參數",
            ),
        RunMode =
            YumeStrings_NetworkSettings_RunMode(
                SectionTitle = "執行模式",
                CurrentTitle = "目前模式",
                VpnServiceTitle = "Vpn Service",
                VpnServiceSummary = "系統 VPN 全域代理",
                TunTitle = "Tun",
                TunSummary = "需要 Root 的虛擬網卡",
                EbpfTitle = "eBPF",
                EbpfSummary = "需要 Root 的 eBPF 轉發代理",
                Notice = "Vpn Service 相容性最好；Tun、eBPF 效能更好，但需要 Root 權限",
            ),
        VpnOptions =
            YumeStrings_NetworkSettings_VpnOptions(
                ProtocolSectionTitle = "協定",
                ProtocolSectionSummary = "Vpn Service 使用的協定堆疊",
                NetworkSectionTitle = "網路",
                NetworkSectionSummary = "私有網路繞過、應用程式繞過與系統代理",
                DnsSectionTitle = "DNS 與 IPv6",
                DnsSectionSummary = "DNS 劫持與 IPv6 執行",
                BypassPrivateTitle = "略過私人網路",
                DnsHijackTitle = "DNS 劫持",
                AllowBypassTitle = "允許應用略過",
                EnableIpv6Title = "啟用 IPv6",
                SystemProxyTitle = "VPN 內建系統代理",
            ),
        TunOptions =
            YumeStrings_NetworkSettings_TunOptions(
                Title = "Tun 設定",
                InterfaceSectionTitle = "網卡",
                InterfaceSectionSummary = "虛擬網卡名稱與 MTU",
                ProtocolSectionTitle = "協定",
                ProtocolSectionSummary = "協定堆疊與 DNS 處理方式",
                RoutingSectionTitle = "路由",
                RoutingSectionSummary = "自動路由、嚴格路由、重新導向與 IPv6",
                IfNameTitle = "虛擬網卡",
                MtuTitle = "MTU",
                StackTitle = "協定堆疊",
                StackSystem = "System",
                StackGVisor = "gVisor",
                StackMixed = "Mixed",
                StackMips = "MIPS",
                AutoRouteTitle = "自動路由",
                StrictRouteTitle = "嚴格路由",
                AutoRedirectTitle = "自動重新導向",
                DnsModeTitle = "DNS 模式",
                DnsRedirHost = "RedirHost",
                DnsFakeIp = "FakeIP",
                Ipv6Title = "啟用 IPv6",
            ),
        Kernel =
            YumeStrings_NetworkSettings_Kernel(
                VersionTitle = "核心版本",
                DownloadSummary = "從 GitHub 下載或更新核心，可複選",
                SelectionSummary = "下載後，在「目前核心」中選擇要使用的版本。切換核心會重新啟動執行中的代理服務。",
                DownloadSelection = "已選 %d 項，共 %s。預設全選，取消勾選不需要的核心後，點右上角的 ✓ 下載並安裝。",
                PreferredChannel = "連線方式",
                ActiveTitle = "目前核心",
                ControlChannelTitle = "控制通道",
                ControlChannelIpcFirst = "IPC 優先",
                ControlChannelHttp = "HTTP 優先",
                SectionSummary =
                    "YumeBox 透過控制通道切換節點、讀取流量統計。這裡的選擇不影響代理流量的走向。\n\n" +
                        "IPC（行程間通訊）透過本機通訊端直接連接核心，通常選「IPC 優先」即可。若系統限制 IPC，可選「HTTP 優先」，透過控制器連接埠連線。\n\n" +
                        "連線失敗時會嘗試可用的備用通道。舊版核心僅支援 IPC。",
                BundledAlpha = "內建 Alpha",
                RefreshTitle = "重新取得清單",
                Fetching = "取得中",
                Installing = "下載中",
                DownloadTitle = "下載核心",
                FetchFailed = "取得核心失敗",
                DownloadFailed = "下載核心失敗",
                DownloadButton = "下載",
            ),
        ProxyOptions =
            YumeStrings_NetworkSettings_ProxyOptions(
                AccessControlModeTitle = "存取控制模式",
                AllowAll = "允許全部",
                AllowSelected = "允許所選",
                RejectSelected = "拒絕所選",
                ManageAccessControlTitle = "管理存取控制清單",
            ),
        WifiAutomation =
            YumeStrings_NetworkSettings_WifiAutomation(
                Title = "Wi-Fi 自動化",
                EnabledTitle = "啟用",
                WifiNameHeading = "Wi-Fi 名稱",
                NetworkChangeSection = "網路切換",
                OtherWifiTitle = "連線其他 Wi-Fi 時",
                NoWifiTitle = "未連線 Wi-Fi 時",
                AddCurrent = "新增目前 Wi-Fi",
                AddManual = "手動新增 Wi-Fi",
                Scan = "掃描 Wi-Fi",
                Scanning = "正在掃描 Wi-Fi",
                ScanEmpty = "未掃描到可新增的 Wi-Fi",
                ScanUnavailable = "無法掃描 Wi-Fi.請檢查 Wi-Fi、位置權限和系統位置資訊",
                ManualDialogTitle = "新增 Wi-Fi",
                EditDialogTitle = "編輯 Wi-Fi",
                ManualDialogLabel = "Wi-Fi 名稱",
                StartAction = "啟動 VPN",
                StopAction = "停止 VPN",
                KeepAction = "不操作",
                ActionTitle = "連線時",
                ProfileAction = "切換到設定檔",
                NoSwitchAction = "不切換",
                EmptyRules = "尚未新增 Wi-Fi 規則",
                VpnOnly = "Wi-Fi 自動化僅可用於 VPN 模式",
                PermissionTitle = "允許讀取 Wi-Fi 名稱",
                PermissionMessage =
                    "Android 將 Wi-Fi 名稱視為位置敏感資訊.YumeBox 只在你啟用自動化或點選掃描 Wi-Fi 時使用精確位置權限，在本機比對規則或顯示掃描結果；不會讀取 GPS 或上傳 Wi-Fi 名稱",
                ApproximateTitle = "需要精確位置",
                ApproximateMessage = "大致位置仍會隱藏 Wi-Fi 名稱.請允許精確位置後繼續",
                DeniedTitle = "需要位置權限",
                DeniedMessage = "授予位置權限前，Wi-Fi 自動化會保持關閉",
                SettingsTitle = "在設定中啟用位置權限",
                SettingsMessage = "系統不再顯示權限請求.請在「應用程式資訊 > 權限 > 位置」中選擇「僅在使用應用程式期間允許」，並啟用精確位置",
                LocationTitle = "開啟系統位置資訊",
                LocationMessage = "系統位置關閉時，Android 會隱藏 Wi-Fi 名稱.YumeBox 不會讀取 GPS",
                Grant = "授予權限",
                OpenSettings = "前往設定",
                TurnOnLocation = "開啟位置資訊",
                Added = "已新增 Wi-Fi 規則",
                Duplicate = "該 Wi-Fi 已在規則中",
                NoWifi = "未偵測到 Wi-Fi 連線",
                Unavailable = "無法讀取 Wi-Fi 名稱.請檢查位置權限和系統位置資訊",
            ),
        Error =
            YumeStrings_NetworkSettings_Error(
                VpnDenied = "VPN 權限被拒絕",
                RootRequired = "Root 模式需要 YumeBox 已取得可用的 Root 權限",
            ),
    )

internal val EnYumeStrings_NetworkSettings: YumeStrings_NetworkSettings =
    YumeStrings_NetworkSettings(
        Title = "Network Settings",
        Section =
            YumeStrings_NetworkSettings_Section(
                VpnOptions = "Service Options",
                Advanced = "Advanced",
                ProxyOptions = "Access Control",
                Kernel = "Kernel",
            ),
        Advanced =
            YumeStrings_NetworkSettings_Advanced(
                DisableOverrideTitle = "Disable All Overrides",
                DisableOverrideSummary =
                    "Runs the original config as-is, Tun/eBPF parameters included, no overrides applied",
                ServiceOptionsSummary = "Service parameters for the current run mode",
            ),
        RunMode =
            YumeStrings_NetworkSettings_RunMode(
                SectionTitle = "Run Mode",
                CurrentTitle = "Current mode",
                VpnServiceTitle = "Vpn Service",
                VpnServiceSummary = "System VPN, global proxy",
                TunTitle = "Tun",
                TunSummary = "Virtual network interface requiring root",
                EbpfTitle = "eBPF",
                EbpfSummary = "Root eBPF proxy",
                Notice = "Vpn Service is the most compatible; Tun/eBPF are faster but need root access",
            ),
        VpnOptions =
            YumeStrings_NetworkSettings_VpnOptions(
                ProtocolSectionTitle = "Protocol",
                ProtocolSectionSummary = "Network stack used by Vpn Service",
                NetworkSectionTitle = "Network",
                NetworkSectionSummary = "Private network bypass, app bypass and system proxy",
                DnsSectionTitle = "DNS & IPv6",
                DnsSectionSummary = "DNS hijack and IPv6",
                BypassPrivateTitle = "Bypass Private Networks",
                DnsHijackTitle = "DNS Hijack",
                AllowBypassTitle = "Allow App Bypass",
                EnableIpv6Title = "Enable IPv6",
                SystemProxyTitle = "VPN Built-in System Proxy",
            ),
        TunOptions =
            YumeStrings_NetworkSettings_TunOptions(
                Title = "Tun Options",
                InterfaceSectionTitle = "Interface",
                InterfaceSectionSummary = "Virtual interface name and MTU",
                ProtocolSectionTitle = "Protocol",
                ProtocolSectionSummary = "Network stack and DNS handling",
                RoutingSectionTitle = "Routing",
                RoutingSectionSummary = "Auto route, strict route, redirect and IPv6",
                IfNameTitle = "Virtual NIC",
                MtuTitle = "MTU",
                StackTitle = "Network Stack",
                StackSystem = "System",
                StackGVisor = "gVisor",
                StackMixed = "Mixed",
                StackMips = "MIPS",
                AutoRouteTitle = "Auto Route",
                StrictRouteTitle = "Strict Route",
                AutoRedirectTitle = "Auto Redirect",
                DnsModeTitle = "DNS Mode",
                DnsRedirHost = "RedirHost",
                DnsFakeIp = "FakeIP",
                Ipv6Title = "Enable IPv6",
            ),
        Kernel =
            YumeStrings_NetworkSettings_Kernel(
                VersionTitle = "Kernel versions",
                DownloadSummary = "Download or update one or more kernels from GitHub",
                SelectionSummary =
                    "After downloading, choose a version under Active kernel. Switching kernels restarts the proxy service if it’s running.",
                DownloadSelection =
                    "Selected %d · %s. All kernels are selected by default. Deselect any you don’t need, then tap ✓ at the top right to download and install.",
                PreferredChannel = "Connection method",
                ActiveTitle = "Active kernel",
                ControlChannelTitle = "Control channel",
                ControlChannelIpcFirst = "IPC First",
                ControlChannelHttp = "HTTP First",
                SectionSummary =
                    "YumeBox uses this channel to switch nodes and read traffic statistics. It does not affect how proxy traffic is routed.\n\n" +
                        "IPC (interprocess communication) connects directly to the kernel through a local socket. Leave IPC First selected unless your device restricts IPC. In that case, try HTTP First to connect through the controller port.\n\n" +
                        "If a connection fails, YumeBox tries the other channel when available. Older kernels only support IPC.",
                BundledAlpha = "Built-in Alpha",
                RefreshTitle = "Reload list",
                Fetching = "Fetching",
                Installing = "Downloading",
                DownloadTitle = "Download kernels",
                FetchFailed = "Failed to fetch kernels",
                DownloadFailed = "Failed to download kernels",
                DownloadButton = "Download",
            ),
        ProxyOptions =
            YumeStrings_NetworkSettings_ProxyOptions(
                AccessControlModeTitle = "Access Control Mode",
                AllowAll = "Allow All",
                AllowSelected = "Allow Selected",
                RejectSelected = "Reject Selected",
                ManageAccessControlTitle = "Manage Access Control",
            ),
        WifiAutomation =
            YumeStrings_NetworkSettings_WifiAutomation(
                Title = "Wi-Fi Automation",
                EnabledTitle = "Enable",
                WifiNameHeading = "Wi-Fi name",
                NetworkChangeSection = "Network changes",
                OtherWifiTitle = "When connected to other Wi-Fi",
                NoWifiTitle = "When Wi-Fi is disconnected",
                AddCurrent = "Add current Wi-Fi",
                AddManual = "Add Wi-Fi manually",
                Scan = "Scan Wi-Fi",
                Scanning = "Scanning Wi-Fi",
                ScanEmpty = "No Wi-Fi networks found",
                ScanUnavailable = "Unable to scan Wi-Fi. Check Wi-Fi, location permission, and system location",
                ManualDialogTitle = "Add Wi-Fi",
                EditDialogTitle = "Edit Wi-Fi",
                ManualDialogLabel = "Wi-Fi name",
                StartAction = "Start VPN",
                StopAction = "Stop VPN",
                KeepAction = "Do nothing",
                ActionTitle = "When connected",
                ProfileAction = "Switch to profile",
                NoSwitchAction = "Do not switch",
                EmptyRules = "No Wi-Fi rules",
                VpnOnly = "Wi-Fi automation is available only in VPN mode",
                PermissionTitle = "Allow reading Wi-Fi name",
                PermissionMessage =
                    "Android treats Wi-Fi names as location-sensitive information. YumeBox uses precise location only when you enable automation or tap Scan Wi-Fi, to match rules on this device or show scan results. It does not read GPS or upload Wi-Fi names",
                ApproximateTitle = "Precise location is required",
                ApproximateMessage =
                    "Approximate location still hides the Wi-Fi name. Allow precise location to continue",
                DeniedTitle = "Location permission is required",
                DeniedMessage = "Wi-Fi automation stays off until location permission is granted",
                SettingsTitle = "Enable location permission in Settings",
                SettingsMessage =
                    "Android will no longer show this permission request. In App info > Permissions > Location, choose Allow only while using the app and enable precise location",
                LocationTitle = "Turn on system location",
                LocationMessage = "Android hides Wi-Fi names while system location is off. YumeBox does not read GPS",
                Grant = "Grant permission",
                OpenSettings = "Open settings",
                TurnOnLocation = "Turn on location",
                Added = "Wi-Fi rule added",
                Duplicate = "This Wi-Fi is already in the rules",
                NoWifi = "No Wi-Fi connection found",
                Unavailable = "Wi-Fi name is unavailable. Check location permission and system location",
            ),
        Error =
            YumeStrings_NetworkSettings_Error(
                VpnDenied = "VPN permission denied",
                RootRequired = "Root mode requires YumeBox to have working root access",
            ),
    )

internal val JaYumeStrings_NetworkSettings: YumeStrings_NetworkSettings =
    YumeStrings_NetworkSettings(
        Title = "ネットワーク設定",
        Section =
            YumeStrings_NetworkSettings_Section(
                VpnOptions = "サービス設定",
                Advanced = "詳細",
                ProxyOptions = "アクセス制御",
                Kernel = "カーネル",
            ),
        Advanced =
            YumeStrings_NetworkSettings_Advanced(
                DisableOverrideTitle = "すべての上書きを無効化",
                DisableOverrideSummary = "有効にすると元の設定をそのまま実行します（Tun・eBPF 込み、オーバーライドなし）",
                ServiceOptionsSummary = "現在の実行モードに対応するサービス設定",
            ),
        RunMode =
            YumeStrings_NetworkSettings_RunMode(
                SectionTitle = "実行モード",
                CurrentTitle = "現在のモード",
                VpnServiceTitle = "Vpn Service",
                VpnServiceSummary = "システム VPN による全体プロキシ",
                TunTitle = "Tun",
                TunSummary = "Root が必要な仮想ネットワークインターフェース",
                EbpfTitle = "eBPF",
                EbpfSummary = "Root eBPF プロキシ",
                Notice = "Vpn Service は最も互換性が高いです。Tun・eBPF は Root 権限が必要で高速です",
            ),
        VpnOptions =
            YumeStrings_NetworkSettings_VpnOptions(
                ProtocolSectionTitle = "プロトコル",
                ProtocolSectionSummary = "Vpn Service が使用するプロトコルスタック",
                NetworkSectionTitle = "ネットワーク",
                NetworkSectionSummary = "プライベートネットワーク、アプリのバイパス、システムプロキシ",
                DnsSectionTitle = "DNS と IPv6",
                DnsSectionSummary = "DNS ハイジャックと IPv6",
                BypassPrivateTitle = "プライベートネットワークをバイパス",
                DnsHijackTitle = "DNS ハイジャック",
                AllowBypassTitle = "アプリのバイパスを許可",
                EnableIpv6Title = "IPv6 を有効化",
                SystemProxyTitle = "VPN 内蔵システムプロキシ",
            ),
        TunOptions =
            YumeStrings_NetworkSettings_TunOptions(
                Title = "Tun 設定",
                InterfaceSectionTitle = "インターフェース",
                InterfaceSectionSummary = "仮想インターフェース名と MTU",
                ProtocolSectionTitle = "プロトコル",
                ProtocolSectionSummary = "プロトコルスタックと DNS の処理",
                RoutingSectionTitle = "ルーティング",
                RoutingSectionSummary = "自動ルート、厳格ルート、リダイレクト、IPv6",
                IfNameTitle = "仮想 NIC",
                MtuTitle = "MTU",
                StackTitle = "ネットワークスタック",
                StackSystem = "System",
                StackGVisor = "gVisor",
                StackMixed = "Mixed",
                StackMips = "MIPS",
                AutoRouteTitle = "自動ルート",
                StrictRouteTitle = "厳密ルート",
                AutoRedirectTitle = "自動リダイレクト",
                DnsModeTitle = "DNS モード",
                DnsRedirHost = "RedirHost",
                DnsFakeIp = "FakeIP",
                Ipv6Title = "IPv6 を有効化",
            ),
        Kernel =
            YumeStrings_NetworkSettings_Kernel(
                VersionTitle = "カーネルのバージョン",
                DownloadSummary = "GitHub からカーネルをダウンロード・更新します（複数選択可）",
                SelectionSummary = "ダウンロード後、「使用中のカーネル」でバージョンを選びます。切り替えると、実行中のプロキシサービスが再起動します。",
                DownloadSelection = "%d 件を選択中（合計 %s）。初期状態ではすべて選択されています。不要な項目を外し、右上の ✓ でダウンロードしてインストールします。",
                PreferredChannel = "接続方法",
                ActiveTitle = "使用中のカーネル",
                ControlChannelTitle = "制御チャネル",
                ControlChannelIpcFirst = "IPC 優先",
                ControlChannelHttp = "HTTP 優先",
                SectionSummary =
                    "YumeBox は制御チャネルを使ってノードを切り替え、通信量を取得します。プロキシの通信経路には影響しません。\n\n" +
                        "IPC（プロセス間通信）はローカルソケットでカーネルに直接接続します。通常は「IPC 優先」を選びます。端末で IPC が制限される場合は「HTTP 優先」でコントローラーのポートに接続できます。\n\n" +
                        "接続に失敗すると、利用可能な別のチャネルを試します。旧版のカーネルは IPC のみ対応しています。",
                BundledAlpha = "内蔵 Alpha",
                RefreshTitle = "一覧を再取得",
                Fetching = "取得中",
                Installing = "ダウンロード中",
                DownloadTitle = "カーネルをダウンロード",
                FetchFailed = "カーネルの取得に失敗しました",
                DownloadFailed = "カーネルのダウンロードに失敗しました",
                DownloadButton = "ダウンロード",
            ),
        ProxyOptions =
            YumeStrings_NetworkSettings_ProxyOptions(
                AccessControlModeTitle = "アクセス制御モード",
                AllowAll = "すべて許可",
                AllowSelected = "選択のみ許可",
                RejectSelected = "選択を拒否",
                ManageAccessControlTitle = "アクセス制御を管理",
            ),
        WifiAutomation =
            YumeStrings_NetworkSettings_WifiAutomation(
                Title = "Wi-Fi 自動化",
                EnabledTitle = "有効にする",
                WifiNameHeading = "Wi-Fi 名",
                NetworkChangeSection = "ネットワークの切替",
                OtherWifiTitle = "他の Wi-Fi に接続したとき",
                NoWifiTitle = "Wi-Fi 未接続時",
                AddCurrent = "現在の Wi-Fi を追加",
                AddManual = "Wi-Fi を手動追加",
                Scan = "Wi-Fi をスキャン",
                Scanning = "Wi-Fi をスキャンしています",
                ScanEmpty = "追加できる Wi-Fi が見つかりません",
                ScanUnavailable = "Wi-Fi をスキャンできません.Wi-Fi、位置情報の許可、システムの位置情報を確認してください",
                ManualDialogTitle = "Wi-Fi を追加",
                EditDialogTitle = "Wi-Fi を編集",
                ManualDialogLabel = "Wi-Fi 名",
                StartAction = "VPN を開始",
                StopAction = "VPN を停止",
                KeepAction = "何もしない",
                ActionTitle = "接続時",
                ProfileAction = "プロファイルに切り替え",
                NoSwitchAction = "切り替えない",
                EmptyRules = "Wi-Fi ルールはありません",
                VpnOnly = "Wi-Fi 自動化は VPN モードでのみ利用できます",
                PermissionTitle = "Wi-Fi 名の読み取りを許可",
                PermissionMessage =
                    "Android では Wi-Fi 名は位置情報に関連する情報です.YumeBox は自動化を有効にするか Wi-Fi スキャンをタップしたときだけ、端末上でのルール照合または結果表示のために正確な位置情報を使用します.GPS の読み取りや Wi-Fi 名の送信は行いません",
                ApproximateTitle = "正確な位置情報が必要です",
                ApproximateMessage = "おおよその位置情報では Wi-Fi 名が非表示のままです.正確な位置情報を許可してください",
                DeniedTitle = "位置情報の許可が必要です",
                DeniedMessage = "許可されるまで Wi-Fi 自動化はオフのままです",
                SettingsTitle = "設定で位置情報を許可",
                SettingsMessage = "Android はこの許可を再表示しません.アプリ情報の位置情報で「アプリの使用中のみ許可」と正確な位置情報を有効にしてください",
                LocationTitle = "システムの位置情報をオンにする",
                LocationMessage = "システムの位置情報がオフの場合、Android は Wi-Fi 名を隠します.YumeBox は GPS を読み取りません",
                Grant = "許可する",
                OpenSettings = "設定を開く",
                TurnOnLocation = "位置情報をオンにする",
                Added = "Wi-Fi ルールを追加しました",
                Duplicate = "この Wi-Fi はすでにルールにあります",
                NoWifi = "Wi-Fi 接続が見つかりません",
                Unavailable = "Wi-Fi 名を取得できません.位置情報の許可とシステム位置情報を確認してください",
            ),
        Error =
            YumeStrings_NetworkSettings_Error(
                VpnDenied = "VPN 権限が拒否されました",
                RootRequired = "Root モードには YumeBox の利用可能な Root 権限が必要です",
            ),
    )

internal val RuYumeStrings_NetworkSettings: YumeStrings_NetworkSettings =
    YumeStrings_NetworkSettings(
        Title = "Сетевые настройки",
        Section =
            YumeStrings_NetworkSettings_Section(
                VpnOptions = "Параметры службы",
                Advanced = "Дополнительно",
                ProxyOptions = "Контроль доступа",
                Kernel = "Ядро",
            ),
        Advanced =
            YumeStrings_NetworkSettings_Advanced(
                DisableOverrideTitle = "Отключить все переопределения",
                DisableOverrideSummary = "Запускает исходный конфиг как есть, включая Tun и eBPF, без переопределений",
                ServiceOptionsSummary = "Параметры службы для текущего режима работы",
            ),
        RunMode =
            YumeStrings_NetworkSettings_RunMode(
                SectionTitle = "Режим работы",
                CurrentTitle = "Текущий режим",
                VpnServiceTitle = "Vpn Service",
                VpnServiceSummary = "Системный VPN, глобальный прокси",
                TunTitle = "Tun",
                TunSummary = "Виртуальный сетевой интерфейс, требующий root",
                EbpfTitle = "eBPF",
                EbpfSummary = "Root eBPF прокси",
                Notice = "Vpn Service — самый совместимый; Tun/eBPF быстрее, но нужны root-права",
            ),
        VpnOptions =
            YumeStrings_NetworkSettings_VpnOptions(
                ProtocolSectionTitle = "Протокол",
                ProtocolSectionSummary = "Стек протоколов, используемый Vpn Service",
                NetworkSectionTitle = "Сеть",
                NetworkSectionSummary = "Обход частных сетей, обход приложений и системный прокси",
                DnsSectionTitle = "DNS и IPv6",
                DnsSectionSummary = "Перехват DNS и IPv6",
                BypassPrivateTitle = "Обходить частные сети",
                DnsHijackTitle = "Перехват DNS",
                AllowBypassTitle = "Разрешить обход приложениями",
                EnableIpv6Title = "Включить IPv6",
                SystemProxyTitle = "Встроенный системный прокси VPN",
            ),
        TunOptions =
            YumeStrings_NetworkSettings_TunOptions(
                Title = "Параметры Tun",
                InterfaceSectionTitle = "Интерфейс",
                InterfaceSectionSummary = "Имя виртуального интерфейса и MTU",
                ProtocolSectionTitle = "Протокол",
                ProtocolSectionSummary = "Стек протоколов и обработка DNS",
                RoutingSectionTitle = "Маршрутизация",
                RoutingSectionSummary = "Автомаршрут, строгий маршрут, перенаправление и IPv6",
                IfNameTitle = "Виртуальный NIC",
                MtuTitle = "MTU",
                StackTitle = "Сетевой стек",
                StackSystem = "System",
                StackGVisor = "gVisor",
                StackMixed = "Mixed",
                StackMips = "MIPS",
                AutoRouteTitle = "Автомаршрут",
                StrictRouteTitle = "Строгий маршрут",
                AutoRedirectTitle = "Автоперенаправление",
                DnsModeTitle = "Режим DNS",
                DnsRedirHost = "RedirHost",
                DnsFakeIp = "FakeIP",
                Ipv6Title = "Включить IPv6",
            ),
        Kernel =
            YumeStrings_NetworkSettings_Kernel(
                VersionTitle = "Версии ядра",
                DownloadSummary = "Скачайте или обновите одно или несколько ядер с GitHub",
                SelectionSummary =
                    "После загрузки выберите версию в разделе «Активное ядро». При смене ядра работающая служба прокси перезапустится.",
                DownloadSelection =
                    "Выбрано %d · %s. По умолчанию выбраны все ядра. Снимите лишние отметки и нажмите ✓ вверху справа для загрузки и установки.",
                PreferredChannel = "Способ подключения",
                ActiveTitle = "Активное ядро",
                ControlChannelTitle = "Канал управления",
                ControlChannelIpcFirst = "Сначала IPC",
                ControlChannelHttp = "Сначала HTTP",
                SectionSummary =
                    "YumeBox использует этот канал для переключения узлов и получения статистики. Выбор канала не влияет на маршрутизацию трафика.\n\n" +
                        "IPC (межпроцессное взаимодействие) связывает приложение с ядром через локальный сокет. Обычно подходит «Сначала IPC». Если система ограничивает IPC, выберите «Сначала HTTP» для подключения через порт контроллера.\n\n" +
                        "При сбое YumeBox пробует другой канал, если он доступен. Старые ядра поддерживают только IPC.",
                BundledAlpha = "Встроенное Alpha",
                RefreshTitle = "Обновить список",
                Fetching = "Получение",
                Installing = "Загрузка",
                DownloadTitle = "Скачать ядра",
                FetchFailed = "Не удалось получить ядра",
                DownloadFailed = "Не удалось скачать ядра",
                DownloadButton = "Скачать",
            ),
        ProxyOptions =
            YumeStrings_NetworkSettings_ProxyOptions(
                AccessControlModeTitle = "Режим контроля доступа",
                AllowAll = "Разрешить все",
                AllowSelected = "Разрешить выбранные",
                RejectSelected = "Запретить выбранные",
                ManageAccessControlTitle = "Управление контролем доступа",
            ),
        WifiAutomation =
            YumeStrings_NetworkSettings_WifiAutomation(
                Title = "Автоматизация Wi-Fi",
                EnabledTitle = "Включить",
                WifiNameHeading = "Имя Wi-Fi",
                NetworkChangeSection = "Смена сети",
                OtherWifiTitle = "При подключении к другой Wi-Fi",
                NoWifiTitle = "Когда Wi-Fi отключён",
                AddCurrent = "Добавить текущий Wi-Fi",
                AddManual = "Добавить Wi-Fi вручную",
                Scan = "Сканировать Wi-Fi",
                Scanning = "Сканирование Wi-Fi",
                ScanEmpty = "Сети Wi-Fi не найдены",
                ScanUnavailable =
                    "Не удалось сканировать Wi-Fi. Проверьте Wi-Fi, разрешение на местоположение и системное местоположение",
                ManualDialogTitle = "Добавить Wi-Fi",
                EditDialogTitle = "Изменить Wi-Fi",
                ManualDialogLabel = "Имя Wi-Fi",
                StartAction = "Запустить VPN",
                StopAction = "Остановить VPN",
                KeepAction = "Ничего не делать",
                ActionTitle = "При подключении",
                ProfileAction = "Переключиться на профиль",
                NoSwitchAction = "Не переключать",
                EmptyRules = "Нет правил Wi-Fi",
                VpnOnly = "Автоматизация Wi-Fi доступна только в режиме VPN",
                PermissionTitle = "Разрешить чтение имени Wi-Fi",
                PermissionMessage =
                    "Android считает имена Wi-Fi данными, связанными с местоположением. YumeBox использует точное местоположение только при включении автоматизации или нажатии «Сканировать Wi-Fi», чтобы сопоставить правила на этом устройстве или показать результаты. GPS не читается, имена Wi-Fi не отправляются",
                ApproximateTitle = "Требуется точное местоположение",
                ApproximateMessage =
                    "Приблизительное местоположение скрывает имя Wi-Fi. Разрешите точное местоположение",
                DeniedTitle = "Требуется разрешение на местоположение",
                DeniedMessage = "Автоматизация Wi-Fi останется выключенной до выдачи разрешения",
                SettingsTitle = "Включите разрешение в настройках",
                SettingsMessage =
                    "Android больше не покажет этот запрос. В информации о приложении разрешите местоположение только во время использования и включите точное местоположение",
                LocationTitle = "Включите системное местоположение",
                LocationMessage =
                    "При выключенном системном местоположении Android скрывает имена Wi-Fi. YumeBox не читает GPS",
                Grant = "Разрешить",
                OpenSettings = "Открыть настройки",
                TurnOnLocation = "Включить местоположение",
                Added = "Правило Wi-Fi добавлено",
                Duplicate = "Этот Wi-Fi уже есть в правилах",
                NoWifi = "Подключение Wi-Fi не найдено",
                Unavailable = "Имя Wi-Fi недоступно. Проверьте разрешение и системное местоположение",
            ),
        Error =
            YumeStrings_NetworkSettings_Error(
                VpnDenied = "Разрешение VPN отклонено",
                RootRequired = "Для root-режима у YumeBox должен быть рабочий root-доступ",
            ),
    )
