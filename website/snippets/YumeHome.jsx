/* Layout adapted from vitejs/vite and egoist/kero. See website/LICENSE.vite and website/LICENSE.kero. */
import { YumeSite } from "/snippets/YumeSite.jsx";
import { HomeIcon } from "/snippets/HomeIcon.jsx";
import { ParticleMorph } from "/snippets/ParticleMorph.jsx";
import { AppShowcase } from "/snippets/AppShowcase.jsx";
import { OverrideShowcase } from "/snippets/OverrideShowcase.jsx";

export const YumeHome = ({ locale, copy, features }) => {
  const base = locale === "zh-Hans" ? "" : "/" + locale;
  const [quickstart, setQuickstart] = useState("/guide/desktop");
  const systems = [
    { name: "Windows", icon: "windows" },
    { name: "macOS", icon: "apple" },
    { name: "Linux", icon: "linux" },
    { name: "Android", icon: "phone" },
  ];

  useEffect(() => {
    if (/Android/i.test(navigator.userAgent)) setQuickstart("/guide/quickstart");
  }, []);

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
                <span>{copy.hero[0]}</span><br />
                <span>{copy.hero[1]}</span>
              </h1>
              <p className="lead">{copy.heroLead}</p>
              <div className="actions">
                <a href={base + quickstart} className="button button--primary">{copy.getStarted}</a>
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
              <a key={system.name} href={base + "/download#" + system.name.toLowerCase()}>
                <HomeIcon name={system.icon} size={24} />{system.name}
              </a>
            ))}
          </nav>
        </div>

        {/* The app */}
        <section className="wrapper section-head">
          <h2 className="title">{copy.appTitle}</h2>
          <p className="lead lead--center">{copy.appLead}</p>
        </section>
        <AppShowcase desktopAlt={copy.desktopAlt} mobileAlt={copy.mobileAlt} />

        <section className="wrapper ticks" aria-hidden="true" />

        {/* Override examples */}
        <section className="wrapper section-head">
          <h2 className="title">{copy.cliTitle}</h2>
          <p className="lead lead--center">{copy.cliLead}</p>
        </section>
        <section className="wrapper wrapper--flush">
          <OverrideShowcase title={copy.cliTitle} notes={copy.notes} />
        </section>

        <section className="wrapper ticks" aria-hidden="true" />

        {/* Features, on light */}
        <div className="light">
          <section className="wrapper section-head">
            <h2 className="title">{copy.featuresTitle}</h2>
            <p className="lead lead--center">{copy.featuresLead}</p>
          </section>
          <section className="wrapper features">
            {features.map((feature, i) => (
              <article className={i === 4 ? "feature feature--wide" : "feature"} key={feature.href}>
                <h3>{feature.title}</h3>
                <p>{feature.body}</p>
                <ul className="checklist">
                  {feature.points.map(point => (
                    <li key={point}><span className="checklist__mark" aria-hidden="true">[✓]</span>{point}</li>
                  ))}
                </ul>
                <a href={base + feature.href} className="pill-link">
                  {feature.label}
                </a>
              </article>
            ))}
          </section>
        </div>
      </main>
    </YumeSite>
  );
};
