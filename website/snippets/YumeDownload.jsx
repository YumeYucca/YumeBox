/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
import { YumeSite } from "/snippets/YumeSite.jsx";
import { HomeIcon } from "/snippets/HomeIcon.jsx";
import { DownloadTables } from "/snippets/DownloadTables.jsx";

export const YumeDownload = ({ locale, copy, tables = false }) => {
  const repo = "https://github.com/YumeYucca/YumeBox";
  const [os, setOS] = useState("");
  const [arch, setArch] = useState("");
  const [linuxFormat, setLinuxFormat] = useState("AppImage");
  const [target, setTarget] = useState("");
  const [catalogs, setCatalogs] = useState({});
  const nightly = target === "pre-release";
  const pinned = target && !nightly && target !== "latest";
  const query = nightly ? "?channel=nightly" : "?channel=stable" + (pinned ? "&tag=" + target : "");
  const releaseUrl = repo + "/releases/" + (target && target !== "latest" ? "tag/" + target : "latest");
  const basePath = locale === "zh-Hans" ? "" : "/" + locale;
  const allPackages = basePath + "/guide/download" + query;
  const installGuide = basePath + "/guide/install";
  const openwrtGuide = installGuide + "#openwrt";
  const platforms = [
    { os: "android", name: "Android", icon: "phone" },
    { os: "windows", name: "Windows", icon: "windows" },
    { os: "macos", name: "macOS", icon: "apple" },
    { os: "linux", name: "Linux", icon: "linux" },
    { os: "web", name: "Web", icon: "web" },
    { os: "openwrt", name: "OpenWrt", icon: "openwrt" },
  ];

  useEffect(() => {
    if (tables) return;
    const agent = navigator.userAgent;
    const system = /Android/i.test(agent) ? "android"
      : /Windows/i.test(agent) ? "windows"
      : /Macintosh/i.test(agent) && navigator.maxTouchPoints < 2 ? "macos"
      : /Linux/i.test(agent) ? "linux" : "";
    setOS(system);
    if (system === "linux") {
      if (/Debian|Ubuntu|Linux Mint/i.test(agent)) setLinuxFormat("deb");
      else if (/Fedora|Red Hat|openSUSE/i.test(agent)) setLinuxFormat("rpm");
    }
    if (system && system !== "android") {
      // Reduced user agents can report Intel on Apple silicon or x64 on Windows ARM.
      const hint = agent + " " + navigator.platform;
      if (/aarch64|arm64/i.test(hint)) setArch("arm64");
      else if (/x86_64|amd64|x64|Win64|WOW64/i.test(hint)) setArch("amd64");
      navigator.userAgentData?.getHighEntropyValues?.(["architecture"]).then(({ architecture }) => {
        if (architecture === "arm") setArch("arm64");
        if (architecture === "x86") setArch("amd64");
      }, () => { /* The browser may decline client hints. Keep the platform default. */ });
    }
  }, [tables]);

  useEffect(() => {
    function readChannel() {
      const params = new URLSearchParams(window.location.search);
      const tag = params.get("tag");
      setTarget(params.get("channel") === "nightly" || (tables && window.location.hash === "#nightly")
        ? "pre-release" : /^v\d+\.\d+\.\d+$/.test(tag) ? tag : "latest");
    }
    readChannel();
    window.addEventListener("popstate", readChannel);
    return () => window.removeEventListener("popstate", readChannel);
  }, [tables]);

  function switchChannel(next) {
    window.history.pushState(null, "", "?channel=" + next + window.location.hash);
    setTarget(next === "nightly" ? "pre-release" : "latest");
  }

  useEffect(() => {
    if (!target) return;
    const controller = new AbortController();
    const options = { signal: controller.signal };
    async function load(key) {
      try {
        let catalog;
        const published = "https://raw.githubusercontent.com/YumeYucca/YumeBox/refs/heads/release-index/";
        const local = location.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(location.hostname);
        const sources = local ? ["http://127.0.0.1:3148/", published] : [published];
        const refresh = key.startsWith("v") ? "" : "?minute=" + Math.floor(Date.now() / 60000);
        for (const source of sources) {
          try {
            const response = await fetch(source + key + ".json" + refresh, options);
            if (!response.ok) continue;
            const data = await response.json();
            const matches = key === "latest" ? /^v\d+\.\d+\.\d+$/.test(data.tag) : data.tag === key;
            if (!matches || !data.packages || !Object.keys(data.packages).length) continue;
            catalog = data;
            break;
          } catch {
            if (controller.signal.aborted) return;
          }
        }
        if (controller.signal.aborted) return;
        if (!catalog) throw new Error("No published package catalog");
        setCatalogs(prev => ({ ...prev, [key]: catalog }));
      } catch {
        if (!controller.signal.aborted) setCatalogs(prev => ({ ...prev, [key]: { error: true } }));
      }
    }
    load(target);
    if (tables) load(nightly ? "latest" : "pre-release");
    return () => controller.abort();
  }, [target, tables]);

  const current = catalogs[target];
  const other = nightly ? "stable" : "nightly";
  if (tables) {
    if (!target) return null;
    return <DownloadTables copy={copy} platforms={platforms}
      stable={catalogs[pinned ? target : "latest"]} nightly={catalogs["pre-release"]} preferNightly={nightly}
      stableBack={basePath + "/download" + (pinned ? query : "?channel=stable")}
      nightlyBack={basePath + "/download?channel=nightly"}
      installGuide={installGuide} openwrtGuide={openwrtGuide} />;
  }

  const labels = { apk: "APK", dmg: "DMG", pkg: "PKG", zip: "ZIP", exe: "EXE", deb: "DEB", rpm: "RPM" };

  function downloads({ os: platform, name }) {
    if (!current?.packages) return null;
    const button = platform === os ? "button button--primary" : "button";
    const files = current.packages[platform];
    if (!files) return <div className="platform__files">{copy.unavailable}</div>;
    const kind = platform === "android" ? "APK" : name;
    if (platform === "openwrt") return (
      <div className="platform__files">
        <a className={button} href={allPackages + "#openwrt"}>{copy.firmware}</a>
      </div>
    );
    const preferredArch = (platform === os && arch) || (platform === "macos" ? "arm64" : "amd64");
    const preferredFormat = { android: "apk", windows: "exe", macos: "dmg", linux: linuxFormat }[platform];
    const recommended = files.find(file => file.arch === preferredArch && file.format === preferredFormat)
      || files.find(file => file.format === preferredFormat) || files[0];
    const archLabel = key => platform === "macos" ? (key === "arm64" ? copy.apple : "Intel")
      : key === "amd64" ? "x64" : key === "arm64" ? "ARM64" : key;
    const formatLabel = key => labels[key] || key;
    const channel = nightly ? copy.nightly : copy.stable;
    return (
      <div className="platform__files">
        <a className={button} href={recommended.href} title={recommended.name}>
          <HomeIcon name="download" size={16} />{channel}
          <span className="platform__kind">{recommended.arch
            ? archLabel(recommended.arch) + " " + formatLabel(recommended.format) : kind}</span>
        </a>
      </div>
    );
  }

  return (
    <YumeSite locale={locale} download={true} downloadQuery={query}>
      <main className="download">
        <section className="wrapper download-head">
          <h1 className="display">{copy.heading}</h1>
          <p className="lead lead--center">{nightly ? copy.nightlyLead : copy.lead}</p>
          <div className="download-head__version">
            <a href={releaseUrl}>{pinned ? target : copy.releases}</a>
            <a href={allPackages}>{copy.more}</a>
            <a href={installGuide}>{copy.guide}</a>
            <button className="channel-switch" onClick={() => switchChannel(other)}>{copy[other]}</button>
            {pinned && <button onClick={() => switchChannel("stable")}>{copy.latest}</button>}
          </div>
          {current?.error && <p role="alert">{copy.catalogError}</p>}
        </section>
        <section className="wrapper platforms" aria-busy={!current}>
          {platforms.map(p => (
            <article id={p.os} className={p.os === os ? "platform is-yours" : "platform"} key={p.os}>
              <div className="platform__head">
                <HomeIcon name={p.icon} size={26} />
                <h2>{p.name}</h2>
                {p.os === os && <span className="platform__badge">{current?.packages?.[p.os] ? copy.recommended : copy.yours}</span>}
              </div>
              <p>{copy[p.os]} {p.os === "openwrt" && <a href={openwrtGuide}>{copy.guide}</a>}</p>
              {downloads(p)}
            </article>
          ))}
        </section>
      </main>
    </YumeSite>
  );
};
