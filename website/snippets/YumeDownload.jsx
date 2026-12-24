/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
import { YumeSite } from "/snippets/YumeSite.jsx";
import { HomeIcon } from "/snippets/HomeIcon.jsx";

export const YumeDownload = ({ locale, copy }) => {
  const repo = "https://github.com/YumeYucca/YumeBox";
  const releases = repo + "/releases";
  const nightly = repo + "/actions/workflows/ci-channel.yml";
  const [os, setOS] = useState("");

  useEffect(() => {
    const agent = navigator.userAgent;
    if (/Android/i.test(agent)) setOS("android");
    else if (/Windows/i.test(agent)) setOS("windows");
    else if (/Macintosh/i.test(agent) && navigator.maxTouchPoints < 2) setOS("macos");
    else if (/Linux/i.test(agent)) setOS("linux");
  }, []);

  const platforms = [
    { os: "android", name: "Android", icon: "phone" },
    { os: "windows", name: "Windows", icon: "windows" },
    { os: "macos", name: "macOS", icon: "apple" },
    { os: "linux", name: "Linux", icon: "linux" },
  ];

  return (
    <YumeSite locale={locale} download={true}>
      <main className="download">
        <section className="wrapper download-head">
          <h1 className="display">{copy.heading}</h1>
          <p className="lead lead--center">{copy.lead}</p>
          <p className="download-head__version">
            <a href={releases}>{copy.releases} <HomeIcon name="external" size={13} /></a>
            <a href="https://download.yumebox.yumeyuka.moe/">{copy.mirror} <HomeIcon name="external" size={13} /></a>
          </p>
        </section>

        <section className="wrapper platforms">
          {platforms.map(p => (
            <article id={p.os} className={p.os === os ? "platform is-yours" : "platform"} key={p.os}>
              <div className="platform__head">
                <HomeIcon name={p.icon} size={26} className="platform__icon" />
                <h2>{p.name}</h2>
                {p.os === os && <span className="platform__badge">{copy.yours}</span>}
              </div>
              <p>{copy[p.os]}</p>
              <div className="platform__files">
                <a className={p.os === os ? "button button--primary" : "button"}
                  href={p.os === "android" ? releases + "/latest" : nightly}>
                  <HomeIcon name="download" size={16} />
                  {p.os === "android" ? copy.stable : "Nightly"}
                  <span className="platform__kind">{p.os === "android" ? "APK" : p.name}</span>
                </a>
              </div>
            </article>
          ))}
        </section>
      </main>
    </YumeSite>
  );
};
