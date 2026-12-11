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

package com.github.yumeyucca.yumebox.common.util

import java.net.URLEncoder
import java.nio.charset.StandardCharsets
import java.util.Locale

/**
 * Resolves proxy group icons using the full `appshubcc/Qure_Style_SVG` catalog (1,764 SVGs via jsDelivr), matching
 * service brands, regions, Chinese/English aliases, and catch-all group names when a profile does not specify an
 * explicit `icon` URL.
 */
object ProxyGroupIconMatcher {
    const val BASE_URL = "https://cdn.jsdelivr.net/gh/appshubcc/Qure_Style_SVG@main/icon/svg/"

    private const val COMMON_DIR = "common/"
    private const val FLAG_DIR = "flag/"

    private val SchemeUriRegex = Regex("^[a-zA-Z][a-zA-Z\\d+.-]*:.*$")
    private val BareHostUriRegex = Regex("^[^/\\s]+\\.[^/\\s]+(?:/.*)?$")
    private val InvisibleCharsRegex = Regex("[\\u200B\\u200E\\u200F\\uFEFF]")
    private val AsciiTokenRegex = Regex("[a-z0-9]+")
    private val NonAsciiAlnumRegex = Regex("[^a-z0-9]")
    private val TokenSplitRegex = Regex("[-_.\\s]+")
    private val TrailingDigitsRegex = Regex("\\d+$")
    private val HanRegex = Regex("\\p{IsHan}")

    private val AffixSuffixes =
        listOf(
            "-!cn",
            "-cn",
            "-ads-all",
            "-ads",
            "-all",
            "-global",
            "-intl",
            "-international",
            "-dev",
            "-app",
            "-apps",
            "-cdn",
            "-games",
            "-game",
            "-tv",
            "-music",
            "-video",
            "-cloud",
            "-api",
            "-shop",
            "-store",
        )

    fun commonUrl(name: String): String = iconUrl(ensureSvg(name))

    fun flagUrl(name: String): String = iconUrl("$FLAG_DIR${ensureSvg(name)}")

    fun iconUrl(relativePath: String): String {
        val trimmed = relativePath.trim().removePrefix("/")
        val fullPath =
            if (trimmed.startsWith(FLAG_DIR) || trimmed.startsWith(COMMON_DIR)) trimmed else "$COMMON_DIR$trimmed"
        val encodedPath = fullPath.split('/').joinToString("/") { segment -> encodePathSegment(segment) }
        return "$BASE_URL$encodedPath"
    }

    fun normalizeIconUri(raw: String): String {
        val normalized = raw.trim()
        if (normalized.startsWith("//")) return "https:$normalized"
        if (normalized.startsWith("www.", ignoreCase = true)) return "https://$normalized"
        if (normalized.matches(SchemeUriRegex)) return normalized
        if (normalized.matches(BareHostUriRegex)) return "https://$normalized"
        return normalized
    }

    /**
     * Returns the normalized [explicitIcon] if present, otherwise matches [groupName] against known aliases and the
     * full 1,764-icon Qure SVG catalog, falling back to an icon derived from [groupType].
     */
    fun resolveIconUrl(
        groupName: String,
        groupType: String? = null,
        explicitIcon: String? = null,
    ): String {
        explicitIcon?.trim()?.takeIf(String::isNotEmpty)?.let {
            return normalizeIconUri(it)
        }
        matchIconPath(groupName)?.let {
            return iconUrl(it)
        }
        return iconUrl(fallbackPathForType(groupType))
    }

    fun matchIconPath(groupName: String): String? {
        val clean = groupName.replace(InvisibleCharsRegex, "").trim().lowercase(Locale.ROOT)
        if (clean.isEmpty()) return null

        // 1. Exact alias match (full name or compacted ASCII).
        exactAliases[clean]?.let {
            return it
        }
        val compacted = clean.replace(NonAsciiAlnumRegex, "")
        if (compacted.isNotEmpty()) {
            exactAliases[compacted]?.let {
                return it
            }
        }

        // 2. Direct full-catalog match (exact, affix-stripped, token-prefix, trailing-digit-stripped).
        matchCatalogIcon(clean)?.let {
            return it
        }

        val tokens = AsciiTokenRegex.findAll(clean).map { it.value }.toList()
        val tokenSet = tokens.toSet()

        // 3. Specific brand/service aliases (ASCII tokens first, then Han brand names).
        for (token in tokenSet) {
            brandAliases[token]?.let {
                return it
            }
        }
        for (key in brandHanKeys) {
            if (clean.contains(key)) return brandAliases[key]
        }

        // 4. Per-token match against the full 1,764-icon catalog (skip generic control/region tokens).
        for (token in tokens) {
            if (token.length < 2 || token in controlAliases || token in regionAliases) continue
            matchCatalogIcon(token)?.let {
                return it
            }
        }

        // 5. Generic category aliases (e.g. 游戏, 流媒体, 广告拦截, 漏网之鱼, 自建).
        matchTier(clean, tokenSet, categoryHanKeys, categoryAliases)?.let {
            return it
        }

        // 6. Region / country aliases & flags (香港/台湾 before 中国).
        matchTier(clean, tokenSet, regionHanKeys, regionAliases)?.let {
            return it
        }

        // 7. Generic control & catch-all group aliases (节点选择, 自动选择, 故障转移, 直连, etc.).
        matchTier(clean, tokenSet, controlHanKeys, controlAliases)?.let {
            return it
        }

        return null
    }

    private fun matchCatalogIcon(raw: String): String? {
        val index = QureIconCatalog.index
        fun find(value: String): String? {
            val key = value.lowercase(Locale.ROOT).replace(NonAsciiAlnumRegex, "")
            return if (key.isEmpty()) null else index[key]
        }

        find(raw)?.let {
            return it
        }

        var base = raw.substringBefore('@')
        find(base)?.let {
            return it
        }

        var changed = true
        while (changed) {
            changed = false
            if (base.startsWith("category-")) {
                base = base.removePrefix("category-")
                changed = true
            }
            for (suffix in AffixSuffixes) {
                if (base.length > suffix.length + 1 && base.endsWith(suffix)) {
                    base = base.dropLast(suffix.length)
                    changed = true
                }
            }
        }
        find(base)?.let {
            return it
        }

        // Handle compact CN/Intl suffixes such as "steamcn" or "applecn".
        val key = base.lowercase(Locale.ROOT).replace(NonAsciiAlnumRegex, "")
        for (compactSuffix in listOf("cn", "intl", "tv", "app")) {
            if (key.length >= compactSuffix.length + 4 && key.endsWith(compactSuffix)) {
                index[key.dropLast(compactSuffix.length)]?.let {
                    return it
                }
            }
        }

        val parts = base.split(TokenSplitRegex).filter(String::isNotEmpty)
        for (count in parts.size - 1 downTo 1) {
            val prefixKey = parts.take(count).joinToString("").lowercase(Locale.ROOT).replace(NonAsciiAlnumRegex, "")
            if (prefixKey.length < 3) continue
            index[prefixKey]?.let {
                return it
            }
        }

        val digits = TrailingDigitsRegex.find(key)
        if (digits != null && digits.range.first >= 3) {
            index[key.substring(0, digits.range.first)]?.let {
                return it
            }
        }

        return null
    }

    private fun matchTier(
        clean: String,
        tokens: Set<String>,
        hanKeys: List<String>,
        aliases: Map<String, String>,
    ): String? {
        for (key in hanKeys) {
            if (clean.contains(key)) return aliases[key]
        }
        for (token in tokens) {
            aliases[token]?.let {
                return it
            }
        }
        return null
    }

    private fun fallbackPathForType(groupType: String?): String =
        when (groupType?.trim()?.lowercase(Locale.ROOT)) {
            "url-test",
            "urltest" -> "Auto.svg"
            "fallback",
            "load-balance",
            "loadbalance" -> "Available.svg"
            "direct" -> "Direct.svg"
            "reject",
            "rejectdrop" -> "Reject.svg"
            else -> "Proxy.svg"
        }

    private fun ensureSvg(name: String): String = if (name.endsWith(".svg", ignoreCase = true)) name else "$name.svg"

    private fun encodePathSegment(value: String): String =
        URLEncoder.encode(value, StandardCharsets.UTF_8.toString()).replace("+", "%20")

    private val brandAliases: Map<String, String> =
        linkedMapOf(
            // AI
            "openai" to "ChatGPT.svg",
            "chatgpt" to "ChatGPT.svg",
            "gpt" to "ChatGPT.svg",
            "claude" to "Claude.svg",
            "anthropic" to "Anthropic.svg",
            "gemini" to "Gemini.svg",
            "双子座" to "Gemini.svg",
            "bard" to "Gemini.svg",
            "copilot" to "GitHubCopilot.svg",
            "deepseek" to "DeepSeek.svg",
            "grok" to "Grok.svg",
            "xai" to "Grok.svg",
            "perplexity" to "Perplexity.svg",
            "huggingface" to "HuggingFace.svg",
            "hf" to "HuggingFace.svg",
            "codeium" to "Windsurf.svg",
            "aigc" to "AI.svg",
            "ai" to "AI.svg",
            "人工智能" to "AI.svg",
            // Global tech & social
            "google" to "Google.svg",
            "谷歌" to "Google.svg",
            "谷歌商店" to "GooglePlay.svg",
            "play商店" to "GooglePlay.svg",
            "谷歌学术" to "GoogleScholar.svg",
            "fcm" to "FCM.svg",
            "googlefcm" to "FCM.svg",
            "youtube" to "YouTube.svg",
            "油管" to "YouTube.svg",
            "telegram" to "Telegram.svg",
            "电报" to "Telegram.svg",
            "tg" to "Telegram.svg",
            "whatsapp" to "WhatsApp.svg",
            "line" to "Line.svg",
            "twitter" to "Twitter.svg",
            "推特" to "Twitter.svg",
            "tiktok" to "TikTok.svg",
            "抖音国际" to "TikTok.svg",
            "speedtest" to "Speedtest.svg",
            "ookla" to "Speedtest.svg",
            "测速" to "Speedtest.svg",
            "github" to "GitHub.svg",
            "discord" to "Discord.svg",
            "reddit" to "Reddit.svg",
            "红迪" to "Reddit.svg",
            "facebook" to "Facebook.svg",
            "脸书" to "Facebook.svg",
            "meta" to "Meta.svg",
            "instagram" to "Instagram.svg",
            "照片墙" to "Instagram.svg",
            "ins" to "Instagram.svg",
            "threads" to "Threads.svg",
            "linkedin" to "Linkedin.svg",
            "领英" to "Linkedin.svg",
            "microsoft" to "Microsoft.svg",
            "微软" to "Microsoft.svg",
            "bing" to "Bing.svg",
            "必应" to "Bing.svg",
            "onedrive" to "OneDrive.svg",
            "apple" to "Apple.svg",
            "苹果" to "Apple.svg",
            "苹果云" to "iCloud.svg",
            "苹果音乐" to "AppleMusic.svg",
            "苹果播客" to "ApplePodcasts.svg",
            "播客" to "ApplePodcasts.svg",
            "三星" to "Samsung.svg",
            "英伟达" to "NVIDIA.svg",
            "火狐" to "Firefox.svg",
            "kakao" to "Kakao.svg",
            "kakaotalk" to "Kakao.svg",
            // Streaming & media
            "netflix" to "Netflix.svg",
            "奈飞" to "Netflix.svg",
            "网飞" to "Netflix.svg",
            "disney" to "Disney.svg",
            "disneyplus" to "Disney.svg",
            "迪士尼" to "Disney.svg",
            "hbo" to "HBO.svg",
            "primevideo" to "PrimeVideo.svg",
            "亚马逊视频" to "PrimeVideo.svg",
            "tvb" to "TVB.svg",
            "翡翠台" to "TVB.svg",
            "mytvsuper" to "MyTVSUPER.svg",
            "dazn" to "DAZN.svg",
            "spotify" to "Spotify.svg",
            "twitch" to "Twitch.svg",
            "emby" to "Emby.svg",
            "bilibili" to "Bilibili.svg",
            "biliintl" to "Bilibili.svg",
            "哔哩哔哩" to "Bilibili.svg",
            "b站" to "Bilibili.svg",
            "bahamut" to "Bahamut.svg",
            "巴哈姆特" to "Bahamut.svg",
            "动画疯" to "Bahamut.svg",
            "巴哈" to "Bahamut.svg",
            "dmm" to "DMM.svg",
            "abema" to "AbemaTV.svg",
            "abematv" to "AbemaTV.svg",
            "ehentai" to "EHentai.svg",
            "pixiv" to "Pixiv.svg",
            "p站" to "Pixiv.svg",
            "niconico" to "NicoNico.svg",
            "nicovideo" to "NicoNico.svg",
            "n站" to "NicoNico.svg",
            "viutv" to "Viu.svg",
            "英国广播公司" to "BBC.svg",
            "香港电台" to "RTHK.svg",
            "espn" to "ESPN+.svg",
            // Commerce, infra, crypto, tools
            "amazon" to "Amazon.svg",
            "亚马逊" to "Amazon.svg",
            "易贝" to "eBay.svg",
            "爱彼迎" to "Airbnb.svg",
            "paypal" to "PayPal.svg",
            "cloudflare" to "Cloudflare.svg",
            "cf" to "Cloudflare.svg",
            "zoom" to "Zoom.svg",
            "wikimedia" to "Wikipedia.svg",
            "wikipedia" to "Wikipedia.svg",
            "维基百科" to "Wikipedia.svg",
            "维基" to "Wikipedia.svg",
            "wiki" to "Wikipedia.svg",
            "pikpak" to "PikPak.svg",
            "proton" to "ProtonMail.svg",
            "protonvpn" to "ProtonMail.svg",
            "币安" to "Binance.svg",
            "欧易" to "OKX.svg",
            "火币" to "Huobi.svg",
            "htx" to "Huobi.svg",
            "crypto" to "Bitcoin.svg",
            "bitcoin" to "Bitcoin.svg",
            "加密货币" to "Bitcoin.svg",
            // Gaming
            "steam" to "Steam.svg",
            "steamcn" to "Steam.svg",
            "蒸汽平台" to "Steam.svg",
            "epicgames" to "EpicGames.svg",
            "epic" to "EpicGames.svg",
            "playstation" to "PlayStation.svg",
            "psn" to "PlayStation.svg",
            "nintendo" to "Nintendo.svg",
            "switch" to "Nintendo.svg",
            "任天堂" to "Nintendo.svg",
            "xbox" to "Xbox.svg",
            "battlenet" to "BattleNet.svg",
            "blizzard" to "BattleNet.svg",
            "暴雪" to "BattleNet.svg",
            "战网" to "BattleNet.svg",
            "riot" to "RiotGames.svg",
            "riotgames" to "RiotGames.svg",
            "lol" to "RiotGames.svg",
            "valorant" to "RiotGames.svg",
            "拳头" to "RiotGames.svg",
            "英雄联盟" to "RiotGames.svg",
            "rockstar" to "RockstarGames.svg",
            "gta" to "RockstarGames.svg",
            "r星" to "RockstarGames.svg",
            "育碧" to "Ubisoft.svg",
            "艺电" to "EA.svg",
            "米哈游" to "MiHoYo.svg",
            "原神" to "MiHoYo.svg",
            "崩坏" to "MiHoYo.svg",
            "hoyoverse" to "MiHoYo.svg",
            "罗布乐思" to "Roblox.svg",
            "quest" to "Oculus.svg",
            // Domestic services
            "网易云音乐" to "NeteaseMusic.svg",
            "网易云" to "NeteaseMusic.svg",
            "微信" to "WeChat.svg",
            "wechat" to "WeChat.svg",
            "qq" to "QQ.svg",
            "腾讯" to "Tencent.svg",
            "阿里巴巴" to "Alibaba.svg",
            "阿里" to "Alibaba.svg",
            "阿里云" to "Aliyun.svg",
            "百度" to "Baidu.svg",
            "知乎" to "Zhihu.svg",
            "淘宝" to "Taobao.svg",
            "京东" to "JD.svg",
            "小红书" to "Xiaohongshu.svg",
            "爱奇艺" to "iQIYI.svg",
            "微博" to "Weibo.svg",
            "飞书" to "Feishu.svg",
            "钉钉" to "DingTalk.svg",
            "115" to "Netdisk115.svg",
            "迅雷" to "Xunlei.svg",
            "虎牙" to "Huya.svg",
            "斗鱼" to "Douyu.svg",
            "喜马拉雅" to "Ximalaya.svg",
            "酷狗" to "Kugou.svg",
            "拼多多" to "Pinduoduo.svg",
            "美团" to "Meituan.svg",
            "饿了么" to "Eleme.svg",
        )

    private val categoryAliases: Map<String, String> =
        linkedMapOf(
            "国外媒体" to "ForeignMedia.svg",
            "国际媒体" to "ForeignMedia.svg",
            "海外媒体" to "ForeignMedia.svg",
            "国内媒体" to "DomesticMedia.svg",
            "流媒体" to "Streaming.svg",
            "streaming" to "Streaming.svg",
            "游戏平台" to "Game.svg",
            "游戏下载" to "Game.svg",
            "游戏" to "Game.svg",
            "game" to "Game.svg",
            "games" to "Game.svg",
            "广告拦截" to "AdBlock.svg",
            "应用净化" to "AdBlock.svg",
            "全球拦截" to "AdBlock.svg",
            "去广告" to "AdBlock.svg",
            "广告" to "AdBlock.svg",
            "adblock" to "AdBlock.svg",
            "ads" to "AdBlock.svg",
            "漏网之鱼" to "Final.svg",
            "兜底" to "Final.svg",
            "低倍率" to "Available.svg",
            "高倍率" to "Airport.svg",
            "自建节点" to "Server.svg",
            "自建" to "Server.svg",
        )

    private val regionAliases: Map<String, String> =
        linkedMapOf(
            "中国香港" to "flag/Hong_Kong.svg",
            "香港" to "flag/Hong_Kong.svg",
            "hk" to "flag/Hong_Kong.svg",
            "hkg" to "flag/Hong_Kong.svg",
            "hongkong" to "flag/Hong_Kong.svg",
            "中国台湾" to "flag/China_Taiwan.svg",
            "台湾" to "flag/China_Taiwan.svg",
            "tw" to "flag/China_Taiwan.svg",
            "twn" to "flag/China_Taiwan.svg",
            "taiwan" to "flag/China_Taiwan.svg",
            "中国澳门" to "flag/Macau.svg",
            "澳门" to "flag/Macau.svg",
            "日本" to "flag/Japan.svg",
            "jp" to "flag/Japan.svg",
            "jpn" to "flag/Japan.svg",
            "japan" to "flag/Japan.svg",
            "新加坡" to "flag/Singapore.svg",
            "狮城" to "flag/Singapore.svg",
            "sg" to "flag/Singapore.svg",
            "sgp" to "flag/Singapore.svg",
            "singapore" to "flag/Singapore.svg",
            "美国" to "flag/United_States.svg",
            "us" to "flag/United_States.svg",
            "usa" to "flag/United_States.svg",
            "america" to "flag/United_States.svg",
            "unitedstates" to "flag/United_States.svg",
            "韩国" to "flag/South_Korea.svg",
            "kr" to "flag/South_Korea.svg",
            "kor" to "flag/South_Korea.svg",
            "korea" to "flag/South_Korea.svg",
            "英国" to "flag/United_Kingdom.svg",
            "uk" to "flag/United_Kingdom.svg",
            "gb" to "flag/United_Kingdom.svg",
            "gbr" to "flag/United_Kingdom.svg",
            "unitedkingdom" to "flag/United_Kingdom.svg",
            "德国" to "flag/Germany.svg",
            "de" to "flag/Germany.svg",
            "deu" to "flag/Germany.svg",
            "germany" to "flag/Germany.svg",
            "法国" to "flag/France.svg",
            "fr" to "flag/France.svg",
            "fra" to "flag/France.svg",
            "france" to "flag/France.svg",
            "加拿大" to "flag/Canada.svg",
            "ca" to "flag/Canada.svg",
            "can" to "flag/Canada.svg",
            "canada" to "flag/Canada.svg",
            "澳大利亚" to "flag/Australia.svg",
            "澳洲" to "flag/Australia.svg",
            "au" to "flag/Australia.svg",
            "aus" to "flag/Australia.svg",
            "australia" to "flag/Australia.svg",
            "俄罗斯" to "flag/Russia.svg",
            "ru" to "flag/Russia.svg",
            "rus" to "flag/Russia.svg",
            "russia" to "flag/Russia.svg",
            "印度" to "flag/India.svg",
            "ind" to "flag/India.svg",
            "india" to "flag/India.svg",
            "荷兰" to "flag/Netherlands.svg",
            "nl" to "flag/Netherlands.svg",
            "nld" to "flag/Netherlands.svg",
            "netherlands" to "flag/Netherlands.svg",
            "土耳其" to "flag/Turkey.svg",
            "tr" to "flag/Turkey.svg",
            "tur" to "flag/Turkey.svg",
            "turkey" to "flag/Turkey.svg",
            "马来西亚" to "flag/Malaysia.svg",
            "my" to "flag/Malaysia.svg",
            "mys" to "flag/Malaysia.svg",
            "malaysia" to "flag/Malaysia.svg",
            "泰国" to "flag/Thailand.svg",
            "th" to "flag/Thailand.svg",
            "tha" to "flag/Thailand.svg",
            "thailand" to "flag/Thailand.svg",
            "菲律宾" to "flag/Philippines.svg",
            "ph" to "flag/Philippines.svg",
            "phl" to "flag/Philippines.svg",
            "philippines" to "flag/Philippines.svg",
            "越南" to "flag/Vietnam.svg",
            "vn" to "flag/Vietnam.svg",
            "vnm" to "flag/Vietnam.svg",
            "vietnam" to "flag/Vietnam.svg",
            "阿根廷" to "flag/Argentina.svg",
            "ar" to "flag/Argentina.svg",
            "arg" to "flag/Argentina.svg",
            "argentina" to "flag/Argentina.svg",
            "巴西" to "flag/Brazil.svg",
            "br" to "flag/Brazil.svg",
            "bra" to "flag/Brazil.svg",
            "brazil" to "flag/Brazil.svg",
            "瑞士" to "flag/Switzerland.svg",
            "ch" to "flag/Switzerland.svg",
            "switzerland" to "flag/Switzerland.svg",
            "意大利" to "flag/Italy.svg",
            "it" to "flag/Italy.svg",
            "italy" to "flag/Italy.svg",
            "西班牙" to "flag/Spain.svg",
            "es" to "flag/Spain.svg",
            "spain" to "flag/Spain.svg",
            "印尼" to "flag/Indonesia.svg",
            "印度尼西亚" to "flag/Indonesia.svg",
            "indonesia" to "flag/Indonesia.svg",
            "阿联酋" to "flag/United_Arab_Emirates.svg",
            "迪拜" to "flag/United_Arab_Emirates.svg",
            "uae" to "flag/United_Arab_Emirates.svg",
            "中国" to "flag/China.svg",
            "国内" to "flag/China.svg",
            "cn" to "flag/China.svg",
            "chn" to "flag/China.svg",
            "china" to "flag/China.svg",
            "其他节点" to "WorldMap.svg",
            "其它节点" to "WorldMap.svg",
            "其他地区" to "WorldMap.svg",
            "其它地区" to "WorldMap.svg",
            "其他" to "WorldMap.svg",
            "其它" to "WorldMap.svg",
            "other" to "WorldMap.svg",
            "others" to "WorldMap.svg",
        )

    private val controlAliases: Map<String, String> =
        linkedMapOf(
            "节点选择" to "Proxy.svg",
            "默认代理" to "Proxy.svg",
            "代理" to "Proxy.svg",
            "proxy" to "Proxy.svg",
            "proxys" to "Proxy.svg",
            "手动切换" to "Static.svg",
            "手动选择" to "Static.svg",
            "手动" to "Static.svg",
            "manual" to "Static.svg",
            "static" to "Static.svg",
            "自动选择" to "Auto.svg",
            "延迟最低" to "Auto.svg",
            "自动" to "Auto.svg",
            "auto" to "Auto.svg",
            "urltest" to "Auto.svg",
            "故障转移" to "Available.svg",
            "负载均衡" to "Available.svg",
            "可用性" to "Available.svg",
            "fallback" to "Available.svg",
            "loadbalance" to "Available.svg",
            "available" to "Available.svg",
            "全球直连" to "flag/China.svg",
            "国内直连" to "flag/China.svg",
            "直连" to "flag/China.svg",
            "direct" to "Direct.svg",
            "拦截" to "Reject.svg",
            "拒绝" to "Reject.svg",
            "reject" to "Reject.svg",
            "全球" to "Global.svg",
            "境外" to "Global.svg",
            "global" to "Global.svg",
            "最终" to "Final.svg",
            "final" to "Final.svg",
            "match" to "Final.svg",
            "机场" to "Airport.svg",
            "airport" to "Airport.svg",
            "server" to "Server.svg",
        )

    private val exactAliases: Map<String, String> =
        linkedMapOf<String, String>().apply {
            putAll(controlAliases)
            putAll(regionAliases)
            putAll(categoryAliases)
            putAll(brandAliases)
        }

    private val brandHanKeys: List<String> = sortedHanKeys(brandAliases)
    private val categoryHanKeys: List<String> = sortedHanKeys(categoryAliases)
    private val regionHanKeys: List<String> = sortedHanKeys(regionAliases)
    private val controlHanKeys: List<String> = sortedHanKeys(controlAliases)

    private fun sortedHanKeys(map: Map<String, String>): List<String> =
        map.keys.filter { HanRegex.containsMatchIn(it) }.sortedByDescending { it.length }
}
