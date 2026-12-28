/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
import { HomeIcon } from "/snippets/HomeIcon.jsx";
import { HomeSearch } from "/snippets/HomeSearch.jsx";
import { CodeSigningPolicyLink } from "/snippets/CodeSigningPolicyLink.jsx";

export const YumeSite = ({ locale, download = false, downloadQuery = "", footerBanner, children }) => {
  const base = locale === "zh-Hans" ? "" : "/" + locale;
  const repo = "https://github.com/YumeYucca/YumeBox";
  const languages = { "zh-Hans": "中文", en: "English", ja: "日本語", ru: "Русский" };
  const labels = {
    "zh-Hans": {
      home: "首页", docs: "文档", overrides: "覆写", download: "下载", menu: "菜单",
      search: "搜索文档…", empty: "没有匹配的文档", language: "切换语言", examples: "示例", fields: "字段", lists: "列表",
      changelog: "更新日志", privacy: "隐私政策", issues: "反馈问题",
      introduction: "介绍", resources: "项目资源", social: "社区", footer: "页脚导航",
      contribute: "贡献指南",
      web: "Web 面板",
    },
    en: {
      home: "Home", docs: "Docs", overrides: "Overrides", download: "Download", menu: "Menu",
      search: "Search docs…", empty: "No matching pages", language: "Language", examples: "Examples", fields: "Fields", lists: "Lists",
      changelog: "Changelog", privacy: "Privacy", issues: "Report an issue",
      introduction: "Introduction", resources: "Resources", social: "Community", footer: "Footer navigation",
      contribute: "Contributing",
      web: "Web dashboard",
    },
    ja: {
      home: "ホーム", docs: "ドキュメント", overrides: "上書き", download: "ダウンロード", menu: "メニュー",
      search: "ドキュメントを検索…", empty: "一致するページがありません", language: "言語", examples: "使用例", fields: "フィールド", lists: "リスト",
      changelog: "更新履歴", privacy: "プライバシー", issues: "問題を報告",
      introduction: "紹介", resources: "プロジェクト", social: "コミュニティ", footer: "フッターナビゲーション",
      contribute: "貢献ガイド",
      web: "Web ダッシュボード",
    },
    ru: {
      home: "Главная", docs: "Документация", overrides: "Переопределения", download: "Скачать", menu: "Меню",
      search: "Поиск по сайту…", empty: "Ничего не найдено", language: "Язык", examples: "Примеры", fields: "Поля", lists: "Списки",
      changelog: "История версий", privacy: "Конфиденциальность", issues: "Сообщить об ошибке",
      introduction: "Введение", resources: "Ресурсы", social: "Сообщество", footer: "Навигация внизу страницы",
      contribute: "Как помочь",
      web: "Веб-панель",
    },
  }[locale];
  const header = useRef(null);
  const toggle = useRef(null);
  const [mobile, setMobile] = useState(false);
  const [language, setLanguage] = useState("");
  const [search, setSearch] = useState(false);
  const [mac, setMac] = useState(false);

  function closeMenus() {
    setMobile(false);
    setLanguage("");
  }

  function openSearch() {
    closeMenus();
    setSearch(true);
  }

  useEffect(() => {
    setMac(/Mac|iPhone|iPad/.test(navigator.platform));
    function shortcut(e) {
      const typing = e.target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(e.target.tagName);
      if ((e.key === "k" && (e.metaKey || e.ctrlKey)) || (e.key === "/" && !typing)) {
        // Keep Mintlify's global shortcut from opening a second dialog.
        e.preventDefault();
        e.stopPropagation();
        const dialog = document.querySelector(".yb-site .search-dialog[open]");
        if (dialog) dialog.close();
        else openSearch();
      }
    }
    window.addEventListener("keydown", shortcut, true);
    return () => window.removeEventListener("keydown", shortcut, true);
  }, []);

  useEffect(() => {
    if (!mobile && !language) return;
    function outside(e) {
      if (!header.current.contains(e.target)) closeMenus();
      else if (!e.target.closest(".lang-menu")) setLanguage("");
    }
    function escape(e) {
      if (e.key !== "Escape") return;
      if (language) {
        header.current.querySelector('[aria-controls="' + language + '"]').focus();
        setLanguage("");
      } else {
        toggle.current.focus();
        setMobile(false);
      }
    }
    document.addEventListener("pointerdown", outside);
    document.addEventListener("keydown", escape);
    return () => {
      document.removeEventListener("pointerdown", outside);
      document.removeEventListener("keydown", escape);
    };
  }, [mobile, language]);

  const nav = (
    <>
      <a href={base + "/introduction"}>{labels.docs}</a>
      <a href={base + "/override/overview"}>{labels.overrides}</a>
      <a href={base + "/download"} className={download ? "is-active" : ""}>{labels.download}</a>
    </>
  );

  function languagesMenu(inline) {
    const id = inline ? "lang-menu-inline" : "lang-menu";
    const suffix = download && language === id ? downloadQuery + window.location.hash : "";
    return (
      <div className={"lang-menu " + (inline ? "lang-menu--inline" : "hide-sm")}>
        <button className="lang-menu__button" aria-label={labels.language}
          aria-expanded={language === id} aria-controls={id}
          onClick={() => setLanguage(language === id ? "" : id)}>
          <HomeIcon name="language" size={16} />
          <span>{languages[locale]}</span>
          <HomeIcon name="down" size={14} className="lang-menu__chevron" />
        </button>
        {language === id && (
          <ul className="lang-menu__list" id={id}>
            {Object.entries(languages).map(([code, name]) => (
              <li key={code}>
                <a href={download ? (code === "zh-Hans" ? "" : "/" + code) + "/download" + suffix : "/" + code + "/index"}
                  hrefLang={code} lang={code} aria-current={code === locale ? "page" : undefined} onClick={closeMenus}>
                  <span>{name}</span>
                  {code === locale && <HomeIcon name="check" size={14} />}
                </a>
              </li>
            ))}
          </ul>
        )}
      </div>
    );
  }

  const footer = (
    <footer className="site-footer">
      <nav className="wrapper footer-links" aria-label={labels.footer}>
        <div>
          <h2>YumeBox</h2>
          <a href={base + "/download"}>{labels.download}</a>
          <a href="https://yumeyucca.github.io/YumeBox/webpage/" target="_blank" rel="noopener noreferrer">{labels.web}</a>
          <a href={download ? "#openwrt" : base + "/download#openwrt"}>OpenWrt / LuCI</a>
          <a href={base + "/update/history"}>{labels.changelog}</a>
        </div>
        <div>
          <h2>{labels.docs}</h2>
          <a href={base + "/introduction"}>{labels.introduction}</a>
          <a href={base + "/override/overview"}>{labels.overrides}</a>
        </div>
        <div>
          <h2>{labels.resources}</h2>
          <a href={repo + "/blob/Moe/CONTRIBUTING.md"}>{labels.contribute}</a>
          <CodeSigningPolicyLink locale={locale} />
          <a href={repo + "/issues"}>{labels.issues}</a>
        </div>
        <div>
          <h2>{labels.social}</h2>
          <a href={repo}><HomeIcon name="github" size={17} /> GitHub</a>
          <a href="https://t.me/Eden_Moe"><HomeIcon name="telegram" size={17} /> Telegram</a>
        </div>
      </nav>
      <div className="wrapper footer-meta">
        <span>© YumeBox contributors</span>
        <a href={repo + "/blob/Moe/LICENSE"}>AGPL-3.0</a>
        <a href={repo + "/blob/Moe/PRIVACY_POLICY.md"}>{labels.privacy}</a>
      </div>
    </footer>
  );

  return (
    <div className="yb-site not-prose" lang={locale}>
      <header className="site-header" ref={header}>
        <div className="wrapper site-header__inner">
          <a className="logo" href={"/" + locale + "/index"} aria-label={labels.home}>
            <img src="/images/brand/yumebox.png" alt="" width={28} height={28} />
            <span>YumeBox</span>
          </a>
          <nav className="site-nav">{nav}</nav>
          <div className="site-header__end">
            <button className="search-button" onClick={openSearch}>
              <HomeIcon name="search" size={15} />
              {labels.search}
              <kbd>{mac ? "⌘K" : "Ctrl K"}</kbd>
            </button>
            <button className="icon-link search-icon-button" aria-label={labels.search} onClick={openSearch}>
              <HomeIcon name="search" size={18} />
            </button>
            {languagesMenu(false)}
            <a className="icon-link hide-sm" href={repo} aria-label="GitHub"><HomeIcon name="github" size={18} /></a>
            <button ref={toggle} className="icon-link nav-toggle" aria-label={labels.menu}
              aria-expanded={mobile} aria-controls="mobile-nav" onClick={() => setMobile(!mobile)}>
              <HomeIcon name={mobile ? "close" : "menu"} />
            </button>
          </div>
        </div>
        {mobile && (
          <nav className="mobile-nav" id="mobile-nav" onClick={e => { if (e.target.closest("a")) closeMenus(); }}>
            <div className="mobile-nav__links">{nav}</div>
            <div className="mobile-nav__end">
              {languagesMenu(true)}
              <a href={repo}><HomeIcon name="github" size={16} /> GitHub</a>
            </div>
          </nav>
        )}
      </header>
      {search && <HomeSearch base={base} labels={labels} onClose={() => setSearch(false)} />}
      {children}
      {footerBanner ? (
        <div className="last-screen">
          {footerBanner}
          {footer}
        </div>
      ) : footer}
    </div>
  );
};
