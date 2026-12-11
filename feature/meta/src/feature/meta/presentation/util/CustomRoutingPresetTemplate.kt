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

package com.github.yumeyucca.yumebox.feature.meta.presentation.util

import com.github.yumeyucca.yumebox.common.util.ProxyGroupIconMatcher
import com.github.yumeyucca.yumebox.core.locale.YumeTxt

internal object OfficialMrs {
    val ruleProviderIntervalSeconds = 86_400
    val urlTestIntervalSeconds = 300
    val urlTestUrl = "https://www.gstatic.com/generate_204"
    val nodeExcludeFilter = "(?i)GB|Traffic|Expire|Premium|频道|订阅|ISP|流量|到期|重置"
    val geositeUrlTemplate = "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/meta/geo/geosite/%s.mrs"
    val geoipUrlTemplate = "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/meta/geo/geoip/%s.mrs"
    val autoGroupName = "Auto"
    val fallbackGroupName = "Fallback"
    val proxyPolicy = "Proxy"
    val directPolicy = "DIRECT"
    val rejectPolicy = "REJECT"
    val matchRule = "MATCH,Proxy"

    fun ruleProviderPath(providerId: String): String = "./providers/rules/$providerId.mrs"
}

private fun regionFilter(keywords: String): String = "(?i)($keywords)"

data class OverridePresetTemplateSelection(
    val urlTestRegions: Set<OverridePresetRegion> = emptySet(),
    val fallbackRegions: Set<OverridePresetRegion> = emptySet(),
    val enabledItems: Set<OverridePresetItem> = defaultEnabledPresetItems(),
    val healthCheckGroups: Set<OfficialMrsHealthCheckGroupType> = setOf(OfficialMrsHealthCheckGroupType.UrlTest),
)

data class OverridePresetTemplateContentAnalysis(
    val selection: OverridePresetTemplateSelection,
    val matchesTemplateExactly: Boolean,
)

enum class OverridePresetRegion(definition: RegionDefinition) {
    HK(region("HK", "香港|HK|Hong Kong|\\x{1F1ED}\\x{1F1F0}", flagIcon("Hong_Kong"))),
    TW(region("TW", "台湾|TW|Taiwan|\\x{1F1F9}\\x{1F1FC}", flagIcon("China_Taiwan"))),
    JP(region("JP", "日本|JP|Japan|东京|大阪|\\x{1F1EF}\\x{1F1F5}", flagIcon("Japan"))),
    SG(region("SG", "新加坡|SG|Singapore|狮城|\\x{1F1F8}\\x{1F1EC}", flagIcon("Singapore"))),
    US(region("US", "美国|US|United States|America|洛杉矶|硅谷|\\x{1F1FA}\\x{1F1F8}", flagIcon("United_States"))),
    Other(
        region(
            label = "Other",
            icon = commonIcon("WorldMap"),
        )
    );

    val groupName: String = definition.groupName
    val fallbackGroupName: String = definition.fallbackGroupName
    val filter: String? = definition.keywords?.let(::regionFilter)
    val excludeFilter: String?
        get() = if (this == Other) popularExclude else null

    val icon: String = definition.icon.url()

    /**
     * Human label. A lambda, not a string: [YumeTxt] values read the locale that is active right now, so evaluating one
     * while this enum initialises would freeze that language for good.
     */
    val label: () -> String = {
        when (this) {
            HK -> YumeTxt.MetaFeature.CustomRouting.Region.HongKong
            TW -> YumeTxt.MetaFeature.CustomRouting.Region.Taiwan
            JP -> YumeTxt.MetaFeature.CustomRouting.Region.Japan
            SG -> YumeTxt.MetaFeature.CustomRouting.Region.Singapore
            US -> YumeTxt.MetaFeature.CustomRouting.Region.UnitedStates
            Other -> YumeTxt.MetaFeature.CustomRouting.Region.Other
        }
    }

    private val keywords: String? = definition.keywords

    private companion object {
        val popularExclude: String by lazy {
            regionFilter(entries.mapNotNull { region -> region.keywords }.joinToString("|"))
        }
    }
}

enum class OverridePresetItem(definition: PresetItemDefinition) {
    Proxy(
        route(
            id = "proxy",
            title = "代理规则集",
            summary = "启用 proxy 规则集并走 ${OfficialMrs.proxyPolicy}.",
            icon = commonIcon("Proxy"),
            sources = listOf(source(OfficialMrs.proxyPolicy, "proxy")),
        )
    ),
    Ads(
        route(
            id = "ads",
            title = "广告拦截",
            summary = "启用 category-ads-all 并走 ${OfficialMrs.rejectPolicy}.",
            icon = commonIcon("AdBlock"),
            sources = listOf(source(OfficialMrs.rejectPolicy, "category-ads-all")),
        )
    ),
    Google(service("google", "Google", commonIcon("Google"), includeIp = true)),
    Telegram(service("telegram", "Telegram", commonIcon("Telegram"), includeIp = true)),
    WhatsApp(service("whatsapp", "WhatsApp", commonIcon("WhatsApp"))),
    Line(service("line", "LINE", commonIcon("Line"), groupName = "LINE")),
    Twitter(service("twitter", "Twitter / X", commonIcon("Twitter"), groupName = "Twitter", includeIp = true)),
    TikTok(service("tiktok", "TikTok", commonIcon("TikTok"))),
    Speedtest(service("speedtest", "Speedtest", commonIcon("Speedtest"))),
    GitHub(service("github", "GitHub", commonIcon("GitHub"))),
    Discord(service("discord", "Discord", commonIcon("Discord"))),
    Reddit(service("reddit", "Reddit", commonIcon("Reddit"))),
    Facebook(service("facebook", "Facebook", commonIcon("Facebook"), includeIp = true)),
    Instagram(service("instagram", "Instagram", commonIcon("Instagram"))),
    Threads(service("threads", "Threads", commonIcon("Threads"))),
    Microsoft(service("microsoft", "Microsoft", commonIcon("Microsoft"))),
    Bing(service("bing", "Bing", commonIcon("Bing"))),
    Apple(service("apple", "Apple", commonIcon("Apple"))),
    YouTube(service("youtube", "YouTube", commonIcon("YouTube"))),
    Netflix(service("netflix", "Netflix", commonIcon("Netflix"))),
    Disney(service("disney", "Disney", commonIcon("Disney"))),
    Hbo(service("hbo", "HBO", commonIcon("HBO"))),
    PrimeVideo(service("primevideo", "Prime Video", commonIcon("PrimeVideo"), groupName = "PrimeVideo")),
    Tvb(service("tvb", "TVB", commonIcon("TVB"))),
    MyTvSuper(service("mytvsuper", "MyTVSuper", commonIcon("MyTVSUPER"))),
    Dazn(service("dazn", "DAZN", commonIcon("DAZN"))),
    Spotify(service("spotify", "Spotify", commonIcon("Spotify"))),
    Amazon(service("amazon", "Amazon", commonIcon("Amazon"))),
    PayPal(service("paypal", "PayPal", commonIcon("PayPal"))),
    Cloudflare(service("cloudflare", "Cloudflare", commonIcon("Cloudflare"))),
    Zoom(service("zoom", "Zoom", commonIcon("Zoom"))),
    Wikimedia(service("wikimedia", "Wikimedia", commonIcon("Wikipedia"))),
    Bilibili(service("bilibili", "Bilibili", commonIcon("Bilibili"))),
    BiliIntl(service("biliintl", "BiliIntl", commonIcon("Bilibili"))),
    Bahamut(service("bahamut", "Bahamut", commonIcon("Bahamut"))),
    Dmm(service("dmm", "DMM", commonIcon("DMM"))),
    Abema(service("abema", "Abema", commonIcon("AbemaTV"))),
    Ehentai(service("ehentai", "EHentai", commonIcon("EHentai"))),
    OpenAI(service("openai", "OpenAI", commonIcon("ChatGPT"))),
    Anthropic(
        service(
            "anthropic",
            "Claude / Anthropic",
            commonIcon("Claude"),
            groupName = "Claude",
        )
    ),
    OneDrive(service("onedrive", "OneDrive", commonIcon("OneDrive"))),
    Pixiv(service("pixiv", "Pixiv", commonIcon("Pixiv"))),
    Niconico(service("niconico", "Niconico", commonIcon("NicoNico"))),
    Steam(service("steam", "Steam", commonIcon("Steam"))),
    Cn(
        route(
            id = "cn",
            title = "中国大陆直连",
            summary = "启用 cn 域名和 IP 规则并走 ${OfficialMrs.directPolicy}.",
            icon = flagIcon("China"),
            sources =
                listOf(
                    source(OfficialMrs.directPolicy, "cn"),
                    source(OfficialMrs.directPolicy, "cn", OfficialMrsRuleBehavior.IpCidr),
                ),
        )
    ),
    GeolocationNotCn(
        route(
            id = "geolocation_not_cn",
            title = "境外地理规则",
            summary = "启用 geolocation-!cn 并走 ${OfficialMrs.proxyPolicy}.",
            icon = commonIcon("Global"),
            sources = listOf(source(OfficialMrs.proxyPolicy, "geolocation-!cn")),
        )
    ),
    Match(
        route(
            id = "match",
            title = "兜底 MATCH",
            summary = "末尾追加 ${OfficialMrs.matchRule}.",
            icon = commonIcon("Final"),
            fixedRule = OfficialMrs.matchRule,
        )
    );

    val id: String = definition.id
    val title: String = definition.title
    val summary: String = definition.summary
    val icon: String? = definition.icon?.url()
    val isService: Boolean = definition.isService
    val groupName: String? = definition.groupName
    val providers: List<OfficialMrsProviderSpec> = definition.providers
    val detectionRules: List<String> = definition.detectionRules

    /**
     * Human label, same lambda rule as [OverridePresetRegion.label]. The routing entries are localized; a service item
     * keeps its brand title, which reads the same in every locale.
     */
    val label: () -> String = {
        when (this) {
            Proxy -> YumeTxt.MetaFeature.CustomRouting.Item.Proxy
            Ads -> YumeTxt.MetaFeature.CustomRouting.Item.Ads
            Cn -> YumeTxt.MetaFeature.CustomRouting.Item.China
            GeolocationNotCn -> YumeTxt.MetaFeature.CustomRouting.Item.Global
            Match -> YumeTxt.MetaFeature.CustomRouting.Item.Match
            else -> title
        }
    }
}

enum class OfficialMrsHealthCheckGroupType(
    val wireName: String,
    val groupName: String,
    private val iconName: String,
) {
    UrlTest("url-test", OfficialMrs.autoGroupName, "Auto"),
    Fallback("fallback", OfficialMrs.fallbackGroupName, "Available");

    val icon: String = ProxyGroupIconMatcher.commonUrl(iconName)

    /** Human label; see [OverridePresetRegion.label] for why this is a lambda. */
    val label: () -> String = {
        when (this) {
            UrlTest -> YumeTxt.MetaFeature.CustomRouting.GroupTypeUrlTest
            Fallback -> YumeTxt.MetaFeature.CustomRouting.GroupTypeFallback
        }
    }
}

enum class OfficialMrsRuleBehavior(val wireName: String) {
    Domain("domain"),
    IpCidr("ipcidr"),
}

data class OfficialMrsProviderSpec(
    val id: String,
    val remoteName: String,
    val behavior: OfficialMrsRuleBehavior,
)

internal val orderedRegions = OverridePresetRegion.entries.toList()
internal val orderedItems = OverridePresetItem.entries.toList()
internal val orderedServiceItems = orderedItems.filter(OverridePresetItem::isService)
internal val orderedBaseItems = orderedItems.filterNot(OverridePresetItem::isService)
internal val templateProviderIds =
    orderedItems.flatMap(OverridePresetItem::providers).map(OfficialMrsProviderSpec::id).toSet()
internal val serviceGroupNames = orderedServiceItems.mapNotNull(OverridePresetItem::groupName).toSet()
internal val regionGroupNames =
    orderedRegions.flatMap { region -> listOf(region.groupName, region.fallbackGroupName) }.toSet()

private val defaultEnabledItems =
    listOf(
        OverridePresetItem.Proxy,
        OverridePresetItem.Ads,
        OverridePresetItem.Google,
        OverridePresetItem.Telegram,
        OverridePresetItem.GitHub,
        OverridePresetItem.Microsoft,
        OverridePresetItem.Bing,
        OverridePresetItem.Apple,
        OverridePresetItem.YouTube,
        OverridePresetItem.Netflix,
        OverridePresetItem.Spotify,
        OverridePresetItem.OpenAI,
        OverridePresetItem.Anthropic,
        OverridePresetItem.Steam,
        OverridePresetItem.Cn,
        OverridePresetItem.GeolocationNotCn,
        OverridePresetItem.Match,
    )

private val deferredRuleItems =
    listOf(
        OverridePresetItem.Proxy,
        OverridePresetItem.GeolocationNotCn,
        OverridePresetItem.Match,
    )

internal val ruleOrder: List<OverridePresetItem> = (orderedItems - deferredRuleItems.toSet()) + deferredRuleItems

internal val templateRules = orderedItems.flatMap(OverridePresetItem::detectionRules).toSet()

fun defaultEnabledPresetItems(): Set<OverridePresetItem> = defaultEnabledItems.toCollection(linkedSetOf())

fun defaultOverridePresetTemplateSelection(): OverridePresetTemplateSelection =
    OverridePresetTemplateSelection(enabledItems = defaultEnabledPresetItems())

private class RegionDefinition(
    val groupName: String,
    val fallbackGroupName: String,
    val keywords: String?,
    val icon: PresetIcon,
)

private fun region(
    label: String,
    keywords: String? = null,
    icon: PresetIcon,
): RegionDefinition =
    RegionDefinition(
        groupName = "$label Auto",
        fallbackGroupName = "$label Fallback",
        keywords = keywords,
        icon = icon,
    )

private enum class PresetIconKind {
    Common,
    Flag,
}

private class PresetIcon(
    val name: String,
    val kind: PresetIconKind,
) {
    fun url(): String =
        when (kind) {
            PresetIconKind.Common -> ProxyGroupIconMatcher.commonUrl(name)
            PresetIconKind.Flag -> ProxyGroupIconMatcher.flagUrl(name)
        }
}

private fun commonIcon(name: String) = PresetIcon(name, PresetIconKind.Common)

private fun flagIcon(name: String) = PresetIcon(name, PresetIconKind.Flag)

private class RuleSource(
    val remoteName: String,
    val behavior: OfficialMrsRuleBehavior,
    val policy: String,
)

private fun source(
    policy: String,
    remoteName: String,
    behavior: OfficialMrsRuleBehavior = OfficialMrsRuleBehavior.Domain,
): RuleSource = RuleSource(remoteName = remoteName, behavior = behavior, policy = policy)

private class PresetItemDefinition(
    val id: String,
    val title: String,
    val summary: String,
    val icon: PresetIcon?,
    val isService: Boolean,
    val groupName: String?,
    sources: List<RuleSource>,
    fixedRule: String?,
) {
    val providers: List<OfficialMrsProviderSpec> = sources.map { source ->
        OfficialMrsProviderSpec(
            id = source.providerId(id),
            remoteName = source.remoteName,
            behavior = source.behavior,
        )
    }

    val detectionRules: List<String> = buildList {
        sources.forEach { source -> add(source.detectionRule(id)) }
        fixedRule?.let(::add)
    }
}

private fun RuleSource.providerId(itemId: String): String {
    val kind =
        when (behavior) {
            OfficialMrsRuleBehavior.Domain -> "domain"
            OfficialMrsRuleBehavior.IpCidr -> "ip"
        }
    return "${itemId}_$kind"
}

private fun RuleSource.detectionRule(itemId: String): String {
    val noResolve = if (behavior == OfficialMrsRuleBehavior.IpCidr) ",no-resolve" else ""
    return "RULE-SET,${providerId(itemId)},$policy$noResolve"
}

private fun service(
    id: String,
    title: String,
    icon: PresetIcon,
    groupName: String = title,
    remoteName: String = id,
    includeIp: Boolean = false,
): PresetItemDefinition {
    val sources = buildList {
        add(RuleSource(remoteName, OfficialMrsRuleBehavior.Domain, groupName))
        if (includeIp) {
            add(RuleSource(remoteName, OfficialMrsRuleBehavior.IpCidr, groupName))
        }
    }
    return PresetItemDefinition(
        id = id,
        title = title,
        summary = "启用 $title 分流和专属策略组.",
        icon = icon,
        isService = true,
        groupName = groupName,
        sources = sources,
        fixedRule = null,
    )
}

private fun route(
    id: String,
    title: String,
    summary: String,
    icon: PresetIcon,
    sources: List<RuleSource> = emptyList(),
    fixedRule: String? = null,
): PresetItemDefinition =
    PresetItemDefinition(
        id = id,
        title = title,
        summary = summary,
        icon = icon,
        isService = false,
        groupName = null,
        sources = sources,
        fixedRule = fixedRule,
    )
