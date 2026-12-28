/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
import { YumeSite } from "/snippets/YumeSite.jsx";
import { HomeIcon } from "/snippets/HomeIcon.jsx";
import { DownloadTables } from "/snippets/DownloadTables.jsx";
import { CodeSigningPolicyLink } from "/snippets/CodeSigningPolicyLink.jsx";

export const YumeDownload = ({ locale, copy, tables = false, children }) => {
  const [os, setOS] = useState("");
  const [arch, setArch] = useState("");
  const [linuxFormat, setLinuxFormat] = useState("AppImage");
  const [channel, setChannel] = useState("");
  const nightly = channel === "nightly";
  const other = nightly ? "stable" : "nightly";
  const query = "?channel=" + (channel || "stable");
  const releases = "https://github.com/YumeYucca/YumeBox/releases";
  const basePath = locale === "zh-Hans" ? "" : "/" + locale;
  const allPackages = basePath + "/guide/download" + query;
  const installGuide = basePath + "/guide/install";
  const openwrtGuide = installGuide + "#openwrt";
  const platforms = [
    { os: "android", name: "Android", icon: "phone", primary: "apk" },
    { os: "windows", name: "Windows", icon: "windows", primary: "exe" },
    { os: "macos", name: "macOS", icon: "apple", primary: "dmg" },
    { os: "linux", name: "Linux", icon: "linux" },
    { os: "web", name: "Web", icon: "web", href: "https://yumeyucca.github.io/YumeBox/webpage/" },
    { os: "openwrt", name: "OpenWrt", icon: "openwrt" },
  ];
  const api = "https://update.yumebox.yumeyuka.moe/api/downloads";
  const [catalogs, setCatalogs] = useState({});
  const channels = tables ? [channel, other] : [channel];

  useEffect(() => {
    if (!channel) return;
    const controller = new AbortController();
    for (const name of channels) {
      fetch(api + "?channel=" + name, { signal: controller.signal })
        .then(response => response.ok ? response.json() : null)
        .then(data => {
          const matches = name === "stable" ? /^v\d+\.\d+\.\d+$/.test(data?.tag) : data?.tag === "pre-release";
          if (!controller.signal.aborted) setCatalogs(old => ({ ...old, [name]: matches ? data : null }));
        })
        .catch(() => {
          if (!controller.signal.aborted) setCatalogs(old => ({ ...old, [name]: null }));
        });
    }
    return () => controller.abort();
  }, [channel, tables]);

  function releaseLink(name) {
    const path = name === "stable" ? "/latest" : "/tag/pre-release";
    return <a key={name} href={releases + path}>GitHub · {copy[name]}</a>;
  }

  function downloadHref(channel, platform, { arch, format, firmware }) {
    const params = new URLSearchParams({ channel, platform, format, output: "redirect" });
    if (arch) params.set("arch", arch);
    if (firmware) params.set("firmware", firmware);
    return api + "?" + params;
  }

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
      // Older release notes linked to the website with a specific version.
      if (/^v\d+\.\d+\.\d+$/.test(tag)) {
        window.location.replace(releases + "/tag/" + tag);
        return;
      }
      setChannel(params.get("channel") === "nightly" ? "nightly" : "stable");
    }
    readChannel();
    window.addEventListener("popstate", readChannel);
    return () => window.removeEventListener("popstate", readChannel);
  }, []);

  function switchChannel(next) {
    window.history.pushState(null, "", "?channel=" + next + window.location.hash);
    setChannel(next);
  }

  const catalog = catalogs[channel];
  if (tables) {
    return <>
      <p><a href={releases}>GitHub Releases</a> · <CodeSigningPolicyLink locale={locale} /></p>
      {channels.filter(name => catalogs[name] === null).map(releaseLink)}
      <DownloadTables copy={copy} platforms={platforms} channels={channels} catalogs={catalogs}
        downloadHref={downloadHref} openwrtGuide={openwrtGuide}>{children}</DownloadTables>
    </>;
  }

  const labels = { apk: "APK", dmg: "DMG", pkg: "PKG", zip: "ZIP", exe: "EXE", deb: "DEB", rpm: "RPM" };

  function downloads({ os: platform, primary, href }) {
    const button = platform === os ? "button button--primary" : "button";
    if (href) return (
      <div className="platform__files">
        <a className={button} href={href} target="_blank" rel="noopener noreferrer">
          {copy.openWeb}<HomeIcon name="external" size={16} />
        </a>
      </div>
    );
    if (!catalog) return <div className="platform__files">{catalog === null ? releaseLink(channel) : "…"}</div>;
    const files = catalog.packages?.[platform];
    if (!files?.length) return <div className="platform__files">{copy.unavailable}</div>;
    if (platform === "openwrt") return (
      <div className="platform__files">
        <a className={button} href={allPackages + "#openwrt"}>{copy.firmware}</a>
      </div>
    );
    const preferredArch = (platform === os && arch) || (platform === "macos" ? "arm64" : "amd64");
    const preferredFormat = platform === "linux" ? linuxFormat : primary;
    const recommended = files.find(file => file.arch === preferredArch && file.format === preferredFormat)
      || files.find(file => file.format === preferredFormat);
    const archLabel = key => platform === "macos" ? (key === "arm64" ? copy.apple : "Intel")
      : key === "amd64" ? "x64" : "ARM64";
    if (!recommended) return <div className="platform__files"><a href={allPackages + "#" + platform}>{copy.more}</a></div>;
    return (
      <div className="platform__files">
        <a className={button} title={recommended.name} href={downloadHref(channel, platform, recommended)}>
          <HomeIcon name="download" size={16} />{nightly ? copy.nightly : catalog.tag}
          <span className="platform__kind">{recommended.arch ? archLabel(recommended.arch) + " " : ""}
            {labels[recommended.format] || recommended.format}</span>
        </a>
      </div>
    );
  }

  return (
    <YumeSite locale={locale} download={true} downloadQuery={query}>
      <main className="wrapper download">
        <section className="download-head">
          <h1 className="display">{copy.heading}</h1>
          <p className="lead">
            {nightly ? copy.nightlyLead : copy.lead}
            <a href={allPackages}>{copy.more}</a>
            {copy.actionJoin}
            <button type="button" onClick={() => switchChannel(other)}>{copy[other]}</button>
            {copy.actionEnd}
          </p>
        </section>
        <section className="platforms">
          {platforms.map(p => (
            <article id={p.os} className={p.os === os ? "platform is-yours" : "platform"} key={p.os}>
              <div className="platform__head">
                <HomeIcon name={p.icon} size={26} />
                <h2>{p.name}</h2>
                {p.os === os && <span className="platform__badge">{catalog?.packages?.[p.os]?.length ? copy.recommended : copy.yours}</span>}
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
