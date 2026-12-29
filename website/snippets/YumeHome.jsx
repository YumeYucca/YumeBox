/* Layout adapted from vitejs/vite and egoist/kero. See website/LICENSE.vite and website/LICENSE.kero. */
import { YumeSite } from "/snippets/YumeSite.jsx";
import { HomeIcon } from "/snippets/HomeIcon.jsx";
import { ParticleMorph } from "/snippets/ParticleMorph.jsx";
import { AppShowcase } from "/snippets/AppShowcase.jsx";

export const YumeHome = ({ locale, copy, features, children }) => {
  const base = locale === "zh-Hans" ? "" : "/" + locale;
  const packages = base + "/guide/download";
  const snippets = Array.isArray(children) ? children : [children];
  const systems = [
    { id: "windows", name: "Windows", icon: "windows" },
    { id: "macos", name: "macOS", icon: "apple" },
    { id: "linux", name: "Linux", icon: "linux" },
    { id: "android", name: "Android", icon: "phone" },
    { id: "web", name: "Web", icon: "web" },
    { id: "openwrt", name: "OpenWrt", icon: "openwrt" },
  ];

  const footerBanner = (
    <section className="wrapper download-banner">
      <img className="section-bg" src="/images/vite/footer-background.jpg" alt="" loading="lazy" />
      <h2 className="title">{copy.bannerTitle}</h2>
      <p className="lead lead--center">{copy.bannerLead}</p>
      <a className="button" href={base + "/download"}>{copy.bannerAction}</a>
    </section>
  );

  return (
    <YumeSite locale={locale} footerBanner={footerBanner}>
      <main className="home">
        <div className="first-screen">
          <section className="wrapper hero">
            <div className="hero__copy">
              <h1 className="display">
                <span>{copy.hero[0]}</span>{" "}<br />
                <span>{copy.hero[1]}</span>
              </h1>
              <p className="lead">{copy.heroLead}</p>
              <div className="actions">
                <a href={base + "/introduction"} className="button button--primary">{copy.docs}</a>
                <a href={base + "/download"} className="button">{copy.download}</a>
              </div>
            </div>
            <div className="hero__art">
              <div className="hero__glow" aria-hidden="true" />
              <ParticleMorph />
            </div>
          </section>

          <nav className="wrapper system-strip" aria-label={copy.download}>
            {systems.map(system => (
              <a key={system.id} href={base + "/download#" + system.id}>
                <HomeIcon name={system.icon} size={24} />{system.name}
              </a>
            ))}
          </nav>
        </div>

        <section className="wrapper quick-install" id="install" aria-labelledby="install-title">
          <div className="install-heading">
            <h2 id="install-title">{copy.install}</h2>
            <a href={base + "/guide/install"}>{copy.installGuide} <HomeIcon name="external" size={16} /></a>
          </div>
          <p className="install-note">{copy.stableNote}<a href={packages + "?channel=nightly"}>{copy.nightly}</a>{copy.noteEnd}</p>
          <article>
            <h3><HomeIcon name="phone" />Android</h3>
            <div>
              <a href="https://update.yumebox.yumeyuka.moe/api/downloads?channel=stable&amp;platform=android&amp;arch=arm64&amp;format=apk&amp;output=redirect">
                <HomeIcon name="download" size={16} />{copy.apk}
              </a>
              <p>{copy.android}</p>
            </div>
          </article>
          {snippets.map(section => {
            const os = section?.props?.["data-platform"];
            if (os !== "windows" && os !== "linux") return null;
            return (
              <article key={os}>
                <h3><HomeIcon name={os} />{os === "windows" ? "Windows" : "Linux"}</h3>
                <div>
                  {os === "windows" && (
                    <a href={packages + "#windows"}><HomeIcon name="download" size={16} />{copy.manual}</a>
                  )}
                  <p>{copy[os]}</p>
                  {section.props.children}
                </div>
              </article>
            );
          })}
        </section>

        {/* The app */}
        <section className="wrapper section-head">
          <h2 className="title">{copy.appTitle}</h2>
          <p className="lead lead--center">{copy.appLead}</p>
        </section>
        <AppShowcase desktopAlt={copy.desktopAlt} mobileAlt={copy.mobileAlt} />

        <section className="wrapper ticks" aria-hidden="true" />

        {/* Features, on light */}
        <div className="light">
          <section className="wrapper section-head">
            <h2 className="title">{copy.featuresTitle}</h2>
            <p className="lead lead--center">{copy.featuresLead}</p>
          </section>
          <section className="wrapper features">
            {features.map((feature, i) => (
              <article className={i === 4 ? "feature feature--wide" : "feature"} key={feature.title}>
                <h3>{feature.title}</h3>
                <p>{feature.body}</p>
                <ul className="checklist">
                  {feature.points.map(point => (
                    <li key={point}><span className="checklist__mark" aria-hidden="true">[✓]</span>{point}</li>
                  ))}
                </ul>
              </article>
            ))}
          </section>
        </div>
      </main>
    </YumeSite>
  );
};
