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

import java.util.Locale

/**
 * Full icon manifest from `appshubcc/Qure_Style_SVG` (common + flag SVGs, 1,764 entries). Entries prefixed with `flag/`
 * live under `icon/svg/flag/`; all others live under `icon/svg/common/`.
 */
internal object QureIconCatalog {
    private val nonAlnum = Regex("[^a-z0-9]")

    val index: Map<String, String> by lazy {
        val map = HashMap<String, String>(2048)
        for (chunk in rawChunks) {
            for (stem in chunk.split('|')) {
                if (stem.isEmpty()) continue
                val base = stem.substringAfterLast('/')
                val key = base.lowercase(Locale.ROOT).replace(nonAlnum, "")
                if (key.isNotEmpty()) {
                    map.putIfAbsent(key, "$stem.svg")
                }
            }
        }
        map
    }

    private val rawChunks =
        listOf(
            "36Kr|5iTV|ABC|AbemaTV|AccuWeather|Acer|AcFun|Activision|Adafruit|AdBlock|AdblockPlus|AdblockSite",
            "AdGuard|Adidas|Adobe|Advertising|AdWhite|Adyen|AegisAuthenticator|Afdian|Affine|AfreecaTV|AfricaMap",
            "AGA|Agora|AI|Ai360|AIA|AiMass|Airbnb|Aircall|AirChina|Airport|Airtable|AITO|Akamai|Alibaba",
            "AliExpress|Alipay|AList|Aliyun|All4|AllTrails|AlmaLinux|AlpineLinux|Amap|Amazon|AMD|AmericaMap",
            "Anaconda|Android|AndroidAuto|AndroidStudio|Angular|AniList|Anime|AnimeDotJs|Anker|AnkerMake|Ansible",
            "Anta|AntDesign|AntGroup|Anthropic|AntV|Anycubic|Anyscale|Anytype|ApacheArrow|ApacheCassandra",
            "ApacheCloudStack|ApacheCouchDB|ApacheECharts|ApacheFlink|ApacheHBase|ApacheHTTP|ApacheJMeter",
            "ApacheKafka|ApacheMaven|ApacheOpenOffice|ApachePulsar|ApacheSpark|Aparat|Apeach|Apifox|APKPure",
            "ApolloGraphQL|AppGallery|AppImage|Appium|Apple|AppleArcade|AppleFitness+|AppleMusic|AppleNews",
            "ApplePay|ApplePodcasts|AppleTV|AppleUpdate|AppStore|AppVeyor|Arbitrum|Archive|ArchiveOfOurOwn",
            "ArchLinux|Ardour|Arduino|Area|ArgoCD|Arm|ArsTechnica|ArtifactHub|ArtStation|Asana|AsiaMap|Astro|Asus",
            "Atari|Atlassian|AtomGit|Audacity|Audible|Audiobookshelf|Audioboom|Audiomack|AudioTechnica|Auth0",
            "Authelia|Authentik|Authy|Auto|Autodesk|Autohome|Available(1)|Available|Avalanche|AvaloniaUI|Avatr",
            "AxisBank|Azure|BAAI|Babel|Back|Backblaze|Bahamut|Baichuan|Baidu|BaiduCloud|BaiduMap|Bailian|Bamboo",
            "BambuLab|Bandcamp|Bangumi|BankOfAmerica|Basecamp|BaseUI|BasicAttentionToken|BattleNet|BBC|BBCiPlayer",
            "Beats|BeekeeperStudio|BeijingSubway|BeReal|Bettbox(1)|Bettbox|BetterAuth|BGP|BigBlueButton|Bilibili",
            "Binance|Bing|Bitbucket|Bitcoin|BitcoinCash|BitcoinSV|Bitdefender|Bitly|Bitrise|Bitwarden|Blackhole",
            "BlackmagicDesign|Blender|Blinkload|BlockchainDotCom|Bloomberg|Blueprint|Bluesky|Bluesound|BMW",
            "BNBChain|BoardGameGeek|BOC|BoCom|BookBub|BookingDotCom|BookMyShow|Bookpedia|BookStack|Bootstrap|Bose",
            "BosLife|BossZhipin|Bot|Bower|Box|Braintree|Brave|Broadcom|Brown|Browser|Bruno|Buildkite|Bulma|Bun",
            "Bunq|BurpSuite|BuyMeACoffee|Bybit|BYD|Bypass|ByteDance|Caddy|Cainiao|CaixaBank|Calibre|Canonical",
            "CanvasLMS|Capacitor|Cardano|Carrd|CashApp|Cat|CathayPacific|CATL|Catnet|CC|CCB|CCC|CCTV|Cdnjs",
            "CDProjekt|CEB|Cellular|CentOS|Ceph|Chai|Chainguard|Chainlink|ChakraUI|Charles|ChartDotJs|ChatGLM",
            "ChatGPT|Chatwoot|CheckiO|Checkmarx|Checkmk|Chef|CherryStudio|Chery|ChinaEasternAirlines|ChinaMap",
            "ChinaMobile|ChinaPost|ChinaRailway|ChinaSouthernAirlines|ChinaTelecom|ChinaUnicom|Chocolatey|Chroma",
            "CIB|CircleCI|CircuitVerse|Cisco|CITIC|CiviCRM|Civitai|Clarivate|Clash|ClashVergeRev|Claude",
            "ClaudeCode|CleverCloud|ClickHouse|ClickUp|Cline|Clockify|Clojure|Cloudera|Cloudflare|CloudflareCN",
            "CloudflarePages|CloudflareRadar|CloudflareWorkers|CloudFoundry|Cloudinary|Clubhouse|CMB|CMBC|CNET",
            "CNN|CockroachDB|CocoaPods|Coda|Codeberg|CodeBlocks|Codecademy|Codecov|Codeforces|CodeGeeX",
            "CodeProject|CodinGame|Cohere|Coinbase|CoinMarketCap|CollaboraOnline|ComfyUI|ComicFury|Commerzbank",
            "Conan|Confluence|Consul|Contabo|ContactlessPayment|Containerd|Contentful|Coolapk|Coolify|Copilot",
            "CorelDRAW|Corsair|Coursera|Coveralls|Coze|CPlusPlus|Creality|CreamData|CreativeCommons",
            "CreativeTechnology|CrowdStrike|Crunchyroll|Crypto|CryptoCom|Cryptocurrency|Cryptomator|Crystal|CSDN",
            "Ctrip|Cucumber|CurseForge|Cursor|Cydia|Cypress|Daily|Dailymotion|DaisyUI|DarkReader|Dart|Dashlane",
            "Datadog|DazhongDianping|DAZN|DBeaver|Debian|Deepin|DeepL|DeepSeek|Deezer|Deliveroo|Dell|Deluge|Deno",
            "DenoDeploy|Dependabot|DependencyCheck|Depositphotos|DeutscheBank|DeviantArt|Dewu|DiDi|Dify|DigiKey",
            "DigitalOcean|DingTalk|Dinosaur|Direct|Directus|Discord|Discourse|Discovery+|Disney|Disqus|Django|DJI",
            "DMM|Docker|Docusaurus|Dogecoin|DOI|Domestic|DomesticMedia|Dongqiudi|DoorDash|Douban|DoubanRead",
            "Doubao|Douyin|Douyu|Download|Dragonfly|Dribbble|Drill|Drizzle|Drone|Dropbox|Drupal|DuckDB|DuckDuckGo",
            "Duolingo|Dynatrace|EA|EasyEDA|eBay|EclipseMosquitto|Ecosia|Ecovacs|Edx|Egghead|EHentai|Elasticsearch",
            "Electron|ElectronBuilder|ElectronFiddle|Elegoo|Eleme|Element|ElementaryOS|ElevenLabs|Eleventy|Elgato",
            "Elixir|Elsevier|Emby|encoreTVB|Enpass|EnvoyProxy|EpicGames|Erlang|Esbuild|ESLint|ESPHome|ESPN+|ESPN",
            "Espressif|ESRI|Ethereum|Ethers|EuropeMap|Evernote|Excalidraw|Expedia|Expensify|Expo|Express",
            "ExpressVPN|Facebook|FacebookGaming|FacebookLive|Faceit|FamPay|Fandango|Fandom|Farfetch|FastAPI",
            "FastGPT|Fastify|Fastlane|Fastly|FCM|FDroid|Fedora|Feedly|Feishu|FFmpeg|Figma|Filen|FilesApp",
            "FileZilla|Filter|Final|FindMy|Firebase|Firefox|Firewalla|FireworksAI|FishAudio|Fitbit|Flamingo|Flask",
            "Flatpak|FlClash|Flickr|Fliggy|Flightaware|Flowise|Fluentd|Flutter|Flux|FluxCD|FlyDotIo|FMOD",
            "FontAwesome|FontBase|FontForge|Foobar2000|ForeignMedia|Forgejo|Fortinet|FourChan|Foursquare|Fox",
            "Foxconn|Framer|Framework|FreeBSD|FreeCodeCamp|friDay|Fries|Frog|fuboTV|FusionAuth|Gambling|Game",
            "Game4399|GameBanana|GameDeveloper|GameJolt|Gameloft|Gamemaker|Gamersky|GameScience|Gamesplanet|Gandi",
            "Garmin|Gatling|Gatsby|Geely|Gemini|Gentoo|Ghost|Ghostery|Ghostty|GIA|Gigabyte|GIMP|Git|GitBook|Gitea",
            "Gitee|GiteeAI|GitHub|GitHubActions|GitHubCopilot|GitKraken|Gitlab|Gleam|GLM|Global|Gmail|GNUBash",
            "GNUemacs|GnuPG|Go|GoDaddy|GodotEngine|GoFundMe|GOG|Goodreads|Google|GoogleAuthenticator|GoogleChat",
            "GoogleCloudStorage|GoogleDrive|GoogleHome|GoogleMaps|GoogleMeet|GoogleMessages|GoogleOpinionRewards",
            "GooglePay|GooglePlay|GoogleScholar|GoToMeeting|Government|Grab|Gradle|GradlePlayPublisher|Grafana",
            "GrapheneOS|GraphQL|Grav|Gravatar|Graylog|Grok(1)|Grok|Groq|GroupMe|GStreamer|GuangzhouMetro|Guilded",
            "Guokr|GWM|Habr|Hackaday|HackClub|HackerNoon|HackerOne|HackerRank|Hackster|HackTheBox|Haier|Hailuo",
            "HAProxy|Harbor|HarmonyOS|HashiCorp|Haskell|Hasura|HaveIBeenPwned|HBO(1)|HBO|HC|HDFCBank|HeadlessUI",
            "HeadphoneZone|Health|Heart|Helix|Helm|HERE|HeroicGames|Hetzner|Hexo|Higress|Hijacking|Hisense",
            "HiveBlockchain|HKMTMedia|Home(1)|Home|HomeAssistant|Homebrew|Homebridge|Honor|HOYTV|HP|HSBC|HTC",
            "Huawei|HuggingFace|Hugo|Hulu|HumbleBundle|Huobi|Huya|HXB|HyperX|ICBC|ICICIBank|Icinga|iCloud|Iconify",
            "Ideogram|IEEE|IEPL|ifanr|IFlyTekCloud|iHeartRadio|IKEA|IMDb|Imgur|IndieHackers|Infinigence|InfluxDB",
            "Infuse|Ingress|Inkscape|Inoreader|Insomnia|Insta360|Instacart|Instagram|Intel|IntelliJIDEA|Intercom",
            "InternLM|Intuit|InvoiceNinja|Ionic|IOTA|IPFS|IPLC|iQIYI|ItchIo|ITV|Jaeger|Jasmine|JBL|JD|JDLogistics",
            "Jekyll|Jellyfin|Jenkins|Jest|JetBrains|JFrog|Jianying|Jitsi|Job51|JOOX|Joplin|JQuery|Jsdelivr|Juejin",
            "Julia|JuniperNetworks|Jupyter|K3s|K6|Kaggle|Kakao|KaliLinux|KasaSmart|Kaspersky|KeePassXC|Keras",
            "Keybase|KeyCDN|Keycloak|Keystone|KhanAcademy|Kibana|Kick|KiloCode|Kimi|KingstonTechnology|KinoPoisk",
            "KKBOX|KKTV|Klarna|Kling|Knex|Koa|Kodi|Kolors|Komoot|Konami|Kotlin|Kraken|Krita|Kuaishou|Kubernetes",
            "KuCoin|Kugou|Lab|LAMap|Lambda|LangChain|Langfuse|LangGraph|LangSmith|LastDotFm|LastPass|Launchpad",
            "LeagueOfLegends|Ledger|LeetCode|LegacyGames|Lemmy|Lenovo|LetsEncrypt|Letterboxd|LG|LiAuto|Liberapay",
            "LibreWolf|Line|Linear|LineTV|LiNing|LinkCube|Linkedin|Linux|LinuxMint|Litecoin|LiTV|LiveChat",
            "LiveJournal|LlamaIndex|LMStudio|Lock|Locust|Logseq|Logstash|Loop|Lua|Lucide|LucidMotors|Luffy|Luogu",
            "Lyft|M5Stack|Magic|Mail|MajorLeagueHacking|Malwarebytes|MangaCollec|MangaUpdates|Manjaro|Mantine",
            "Manus|Mapbox|MapLibre|MapTiler|MariaDB|Mastercard|Mastodon|MaterialDesign|Matrix|Mattermost",
            "McDonalds|MDBook|Media|MediaTek|Medium|Meetup|MEGA|Meitu|Meituan|Meizu|Memos|Messenger|Meta|Metabase",
            "Metacritic|Metasploit|MGTV|Mickey|Microsoft|Midjourney|MiguVideo|MiHoYo|MikroTik|Milvus|Miniflux",
            "MiniMax|MinIO|MissAV|Misskey|Mistral|MLflow|Mocha|MockServiceWorker|ModelScope|Modrinth|Mojo|Monero",
            "MoneyGram|MongoDB|Mongoose|MonoGame|Monzo|MoonshotAI|Motorola|Mozilla|MPV|MSI|Mubi|MUI|Mullvad",
            "Mumble|MusicEnhance|My5|MyAnimeList|MySQL|MyTVSUPER|N26|n8n|Naiko|Namecheap|NativeScript|Naver|NBA",
            "NBC|Nebula|Neo4j|Neon|Neovim|NestJS|NetBSD|Netcup|Netdata|Netdisk115|NeteaseMusic|Netflix|Netgear",
            "Netlify|Newegg|Newgrounds|NewRelic|Nexon|Nextcloud|NextDNS|NextDotJs|NextUI|Nfcloud|Nginx|Ngrok",
            "NicoNico|Nike|Nim|NinetyNineDesigns|Ninja|Nintendo|NIO|NixOS|NocoBase|NodeJs|NodeRED|Nomad",
            "NongfuSpring|NordicSemiconductor|NordVPN|NotepadPlusPlus|Notion|Now|NowE|NPM|NTP|Nubank|NuGet",
            "NullNation|NumPy|Nuxt|NVIDIA|NXP|Obsidian|OBSStudio|OCaml|OceanBase|OceaniaMap|OctoPrint",
            "OctopusDeploy|Oculus|OKX|Ollama|OneDrive|OnePanel|OnePassword|OnePlus|OneTrust|ONNX|Open3D",
            "OpenAccess|OpenAIGym|OpenAPI|OpenBSD|OpenCode|OpenCollective|OpenCV|OpenHAB|OpenJSFoundation",
            "OpenMediaVault|OpenRouter|OpenShift|OpenSourceHardware|OpenSSL|OpenStack|OpenStreetMap|OpenSUSE",
            "OpenTelemetry|OpenVPN|OpenWebUI|OpenWrt|Opera|OPNsense|OPPO|Optimism|OReilly|OrganicMaps|Origin|Osu",
            "OVHcloud|OWASP|OwnCloud|Ox|PAB|Packagist|Packer|PaddlePaddle|PagerDuty|PaloAltoNetworks|Panasonic",
            "Panda|Pandas|Pandora|Paramount|Passbolt|Pastebin|Patreon|Paychex|Payhip|PayloadCMS|Payoneer|PayPal",
            "PBS|Peacock|Pearson|PeerTube|Penpot|Perl|Perplexity|Pexels|PFSense|Phantom|PhilipsHue|PhoneRepair",
            "Photopea|PHP|PIA|PicartoTV|Pig|PiHole|Pika|PikPak|Pinduoduo|Pinecone|Pingdom|Pinterest|Pixelfed",
            "Pixiv|PixVerse|PlanetScale|PlatformIO|PlayCanvas|PlayerFM|PlayStation|PlayStation2|PlayStation3|Plex",
            "PNPM|PocketBase|PocketCasts|Podman|Poe|Poetry|Polars|Polestar|Polkadot|Polygon|PopOS|Porkbun|Pornhub",
            "Portainer|PostBox|PostCSS|PostgreSQL|Postman|Prettier|PrimeReact|PrimeVideo|PrimeVue|Prisma",
            "ProcessOn|Progress|Prometheus|Proton|ProtonMail|Proxmox|Proxy|PSBC|PUBG|Pulumi|Puppet|Puppeteer",
            "Puzzle|PyCharm|PyCQA|Pydantic|PydanticAI|PyPI|Pytest|Python|PyTorch|QBittorrent|QCC|Qdrant|QEMU",
            "Qiniu|QNAP|QQ|Qt|Quad9|Qualcomm|QuantumultX|Quic|Qunar|Quora|Qure|Qwant|Qwen|R|RabbitMQ|RadixUI",
            "Railway|Rainbow|Rakuten|RaspberryPi|Ray|Razer|Rclone|React|ReadTheDocs|Recraft|Reddit|RedHat|Redis",
            "Reject|Render|Renren|Renzhe|Replicate|RetroArch|Reuters|Revolt|Revolut|Ring|RiotGames|Ripple|RISCV",
            "Rivian|RoamResearch|Roblox|Roborock|Rocket|RocketChat|RockstarGames|RockyLinux|Roku|Rollup|RooCode",
            "RoundRobin|RTHK|Ruby|RubyGems|RubyOnRails|Ruff|Rumble|Runway|Rust|Ryan|Samsung|Sanity|Sass|Scala",
            "Scaleway|Scholar|ScikitLearn|SciPy|ScyllaDB|Seafile|Sega|Selenium|SemanticUI|Sennheiser|SenseNova",
            "Sentry|Sequelize|Server|Session|Setapp|Settings|SFExpress|ShadcnUI|ShanghaiMetro|Shazam|Shelly",
            "ShenzhenMetro|Shopee|Shopify|Shopline|Signal|SiliconFlow|SiYuan|Sketch|Skillshare|Sky|Skywork|Slack",
            "Slideshare|SlingTV|SmartThings|SMZDM|Snapchat|Snapcraft|Snort|Snyk|SocketDotIo|Sogou|Solana|SolidJS",
            "Sonatype|Sony|SoundCloud|SourceForge|SourceTree|Spaceship|SpaceX|Spark|SPDB|Speedtest|Sphinx",
            "Spinnaker|Splunk|Spotify|Spring|SQLite|SquareEnix|SquarePay|Squarespace|SSID|SSL|SSLinks|StabilityAI",
            "StableDiffusion|Stack|StackExchange|StackOverflow|Star|Starbucks|Startpage|StateCloud|Static(1)",
            "Static|Statuspage|Steam|SteamDeck|SteelSeries|Steemit|Stellar|Stepfun|STMicroelectronics|STO",
            "Storybook|Strapi|Strava|Streaming!CN|Streaming|StreamingCN|StreamingSE|Streamlit|Stremio|Stripe",
            "StrongSwan|StyledComponents|SublimeText|Substack|Sui|Suno|Supabase|Supercell|Surfshark|Surge",
            "SurrealDB|Svelte|Swagger|Swift|Symantec|Syncthing|Synology|TAG|Tails|Tailscale|TailwindCSS|Taobao",
            "Tapas|Target|Tasmota|TeamCity|TeamSpeak|TeamViewer|TechCrunch|Tecno|TED|Telegram|TelegramX|Tencent",
            "TencentCloud|TencentMap|TensorFlow|Terraform|Tesla|TestFlight|TestingLibrary|Tether|TheBoringCompany",
            "TheGuardian|TheSoundsResource|ThinkPad|ThirtySecondsOfCode|Threads|Threema|Tianyancha|Tidal|Tieba",
            "TikTok|TimescaleDB|Tmall|Todoist|TogetherAI|TomTom|TON|Tongcheng58|Tor|TPLink|Tracking|Trae",
            "TraefikMesh|TraefikProxy|Trakt|Transmission|TravisCI|Trello|Tresorit|Trezor|TripAdvisor|Tron|TRPC",
            "TrueNAS|TryHackMe|Tubi|Tumblr|Turborepo|Turso|TuxedoComputers|TVB|Twitch|Twitter|TwoKGames|TypeORM",
            "TypeScript|TYPO3|Uber|UberEats|Ubiquiti|Ubisoft|UblockOrigin|Ubuntu|Udacity|Udemy|Udio|ULB|UnionPay",
            "Unisoc|UnitedStatesMap|Unity|Unlock|UnoCSS|Unpkg|Unraid|UnrealEngine|Unsplash|Upstash|UptimeKuma|UV",
            "V|V0|V2EX|V8|Vagrant|Vault|Vercel|Verizon|Viber|Vim|Vimeo|VIP|VirusTotal|Visa|Vite|VitePress|Vitest",
            "Viu|ViuTV|Vivaldi|Vivo|VK|VLC|VMware|Vodafone|VoidLinux|Volcengine|Volvo|Voyah|VRChat|VueDotJs",
            "Vuetify|Vultr|W3Schools|Wacom|Wanfang|WantWant|Wasabi|Waze|Weaviate|WebAssembly|Webex|Webflow",
            "Webpack|WebRTC|WebStorm|Webtoon|WeChat|WeCom|WeGame|Weibo|WeightsAndBiases|Wenxin|WesternDigital",
            "WeTV|WhatsApp|WiFi|Wikipedia|Windows|Windsurf|Wire|WireGuard|Wireshark|Wise|Wish|Wistia|Wix",
            "WordPress|WorldMap|WPS|WSJ|WWE|X|Xbox|Xcode|Xiaoheihe|Xiaohongshu|Xiaomi|XiaomiMiMo|Xiaoyuzhou",
            "XiguaVideo|Ximalaya|Xuanyuan|Xueqiu|Xunlei|Yaak|Yahoo|YandexCloud|Yarn|YCombinator|Youku|YouTube",
            "YouTubeMusic|YTO|Yubico|YugabyteDB|Yunda|Yuque|Zaobao|ZCOOL|ZebraTechnologies|Zed|Zeekr|Zendesk",
            "ZeroOneAI|ZeroTier|Zhihu|Zhilian|Zig|Zigbee2MQTT|ZLibrary|Zoho|Zoom|Zotero|ZTE|ZTO|Zulip|Zuoyebang",
            "flag/Afghanistan|flag/Aland_Islands|flag/Albania|flag/Algeria|flag/American_Samoa|flag/Andorra",
            "flag/Angola|flag/Anguilla|flag/Antarctica|flag/Antigua_and_Barbuda|flag/Argentina|flag/Armenia",
            "flag/Aruba|flag/Ascension_Island|flag/Association_of_Southeast_Asian_Nations|flag/Australia",
            "flag/Austria|flag/Azerbaijan|flag/Bahamas|flag/Bahrain|flag/Bangladesh|flag/Barbados",
            "flag/Basque_Country|flag/Belarus|flag/Belgium|flag/Belize|flag/Benin|flag/Bermuda|flag/Bhutan",
            "flag/Bolivia|flag/Bonaire_Sint_Eustatius_and_Saba|flag/Bosnia_and_Herzegovina|flag/Botswana",
            "flag/Bouvet_Island|flag/Brazil|flag/British_Indian_Ocean_Territory|flag/Brunei_Darussalam",
            "flag/Bulgaria|flag/Burkina_Faso|flag/Burundi|flag/C_te_d_Ivoire|flag/Cabo_Verde|flag/Cambodia",
            "flag/Cameroon|flag/Canada|flag/Canary_Islands|flag/Catalonia|flag/Cayman_Islands",
            "flag/Central_African_Republic|flag/Central_European_Free_Trade_Agreement|flag/Chad|flag/Chile",
            "flag/China|flag/China_Taiwan|flag/Christmas_Island|flag/Clipperton_Island|flag/Cocos_Keeling_Islands",
            "flag/Colombia|flag/Comoros|flag/Cook_Islands|flag/Costa_Rica|flag/Croatia|flag/Cuba|flag/Cura_ao",
            "flag/Cyprus|flag/Czechia|flag/Democratic_Republic_of_the_Congo|flag/Denmark|flag/Diego_Garcia",
            "flag/Djibouti|flag/Dominica|flag/Dominican_Republic|flag/East_African_Community|flag/Ecuador",
            "flag/Egypt|flag/El_Salvador|flag/England|flag/Equatorial_Guinea|flag/Eritrea|flag/Estonia",
            "flag/Eswatini|flag/Ethiopia|flag/European_Union|flag/Falkland_Islands|flag/Faroe_Islands",
            "flag/Federated_States_of_Micronesia|flag/Fiji|flag/Finland|flag/France|flag/French_Guiana",
            "flag/French_Polynesia|flag/French_Southern_Territories|flag/Gabon|flag/Galicia|flag/Gambia",
            "flag/Georgia|flag/Germany|flag/Ghana|flag/Gibraltar|flag/Greece|flag/Greenland|flag/Grenada",
            "flag/Guadeloupe|flag/Guam|flag/Guatemala|flag/Guernsey|flag/Guinea|flag/Guinea_Bissau|flag/Guyana",
            "flag/Haiti|flag/Heard_Island_and_McDonald_Islands|flag/Holy_See|flag/Honduras|flag/Hong_Kong",
            "flag/Hungary|flag/Iceland|flag/India|flag/Indonesia|flag/Iran|flag/Iraq|flag/Ireland",
            "flag/Isle_of_Man|flag/Israel|flag/Italy|flag/Jamaica|flag/Japan|flag/Jersey|flag/Jordan",
            "flag/Kazakhstan|flag/Kenya|flag/Kiribati|flag/Kosovo|flag/Kuwait|flag/Kyrgyzstan|flag/Laos",
            "flag/Latvia|flag/League_of_Arab_States|flag/Lebanon|flag/Lesotho|flag/Liberia|flag/Libya",
            "flag/Liechtenstein|flag/Lithuania|flag/Luxembourg|flag/Macau|flag/Madagascar|flag/Malawi",
            "flag/Malaysia|flag/Maldives|flag/Mali|flag/Malta|flag/Marshall_Islands|flag/Martinique",
            "flag/Mauritania|flag/Mauritius|flag/Mayotte|flag/Mexico|flag/Moldova|flag/Monaco|flag/Mongolia",
            "flag/Montenegro|flag/Montserrat|flag/Morocco|flag/Mozambique|flag/Myanmar|flag/Namibia|flag/Nauru",
            "flag/Nepal|flag/Netherlands|flag/New_Caledonia|flag/New_Zealand|flag/Nicaragua|flag/Niger",
            "flag/Nigeria|flag/Niue|flag/Norfolk_Island|flag/North_Korea|flag/North_Macedonia",
            "flag/Northern_Ireland|flag/Northern_Mariana_Islands|flag/Norway|flag/Oman|flag/Pacific_Community",
            "flag/Pakistan|flag/Palau|flag/Panama|flag/Papua_New_Guinea|flag/Paraguay|flag/Peru|flag/Philippines",
            "flag/Pitcairn|flag/Poland|flag/Portugal|flag/Puerto_Rico|flag/Qatar|flag/R_union",
            "flag/Republic_of_the_Congo|flag/Romania|flag/Russia|flag/Rwanda|flag/Saint_Barth_lemy",
            "flag/Saint_Helena|flag/Saint_Helena_Ascension_and_Tristan_da_Cunha|flag/Saint_Kitts_and_Nevis",
            "flag/Saint_Lucia|flag/Saint_Martin|flag/Saint_Pierre_and_Miquelon",
            "flag/Saint_Vincent_and_the_Grenadines|flag/Samoa|flag/San_Marino|flag/Sao_Tome_and_Principe",
            "flag/Saudi_Arabia|flag/Scotland|flag/Senegal|flag/Serbia|flag/Seychelles|flag/Sierra_Leone",
            "flag/Singapore|flag/Sint_Maarten|flag/Slovakia|flag/Slovenia|flag/Solomon_Islands|flag/Somalia",
            "flag/South_Africa|flag/South_Georgia_and_the_South_Sandwich_Islands|flag/South_Korea",
            "flag/South_Sudan|flag/Spain|flag/Sri_Lanka|flag/State_of_Palestine|flag/Sudan|flag/Suriname",
            "flag/Svalbard_and_Jan_Mayen|flag/Sweden|flag/Switzerland|flag/Syria|flag/Tajikistan|flag/Tanzania",
            "flag/Thailand|flag/Timor_Leste|flag/Togo|flag/Tokelau|flag/Tonga|flag/Trinidad_and_Tobago",
            "flag/Tristan_da_Cunha|flag/Tunisia|flag/Turkey|flag/Turkmenistan|flag/Turks_and_Caicos_Islands",
            "flag/Tuvalu|flag/Uganda|flag/Ukraine|flag/United_Arab_Emirates|flag/United_Kingdom",
            "flag/United_Nations|flag/United_States|flag/United_States_Minor_Outlying_Islands|flag/Uruguay",
            "flag/Uzbekistan|flag/Vanuatu|flag/Venezuela|flag/Vietnam|flag/Virgin_Islands_British",
            "flag/Virgin_Islands_U_S|flag/Wales|flag/Wallis_and_Futuna|flag/Western_Sahara|flag/Yemen|flag/Zambia",
            "flag/Zimbabwe",
        )
}
