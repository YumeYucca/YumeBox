/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
import { YumeSite } from "/snippets/YumeSite.jsx";
import { HomeIcon } from "/snippets/HomeIcon.jsx";
import { DownloadTables } from "/snippets/DownloadTables.jsx";
import { CodeSigningPolicyLink } from "/snippets/CodeSigningPolicyLink.jsx";

export const YumeDownload = ({ locale, copy, tables = false, children }) => {
  const [os, setOS] = useState("");
  const [arch, setArch] = useState("");
  const [linuxFormat, setLinuxFormat] = useState("AppImage");
  const [channel, setChannel] = useState("stable");
  const nightly = channel === "nightly";
  const other = nightly ? "stable" : "nightly";
  const query = "?channel=" + channel;
  const releases = "https://github.com/YumeYucca/YumeBox/releases";
  const basePath = locale === "zh-Hans" ? "" : "/" + locale;
  const allPackages = basePath + "/guide/download" + query;
  const installGuide = basePath + "/guide/install";
  const openwrtGuide = installGuide + "#openwrt";
  // Enable the other platforms here once their first stable packages are published.
  const stablePlatforms = ["android"];
  const desktopFiles = formats => ["amd64", "arm64"].flatMap(arch => formats.map(format => ({ arch, format })));
  const platforms = [
    { os: "android", name: "Android", icon: "phone", files: [{ arch: "arm64", format: "apk" }] },
    { os: "windows", name: "Windows", icon: "windows", files: desktopFiles(["exe", "zip"]) },
    { os: "macos", name: "macOS", icon: "apple", files: desktopFiles(["dmg", "pkg", "zip"]) },
    { os: "linux", name: "Linux", icon: "linux", files: desktopFiles(["AppImage", "deb", "rpm", "tar.gz"]) },
    { os: "web", name: "Web", icon: "web", href: "https://yumeyucca.github.io/YumeBox/webpage/", files: [{ format: "zip" }] },
    { os: "openwrt", name: "OpenWrt", icon: "openwrt" },
  ].map(platform => ({
    ...platform,
    channels: stablePlatforms.includes(platform.os) ? [channel, other] : ["nightly"],
  }));

  function downloadHref(name, platform, { arch, format, firmware }) {
    return "https://update.yumebox.yumeyuka.moe/api/downloads?channel=" + name + "&platform=" + platform
      + (arch ? "&arch=" + arch : "") + "&format=" + format
      + (firmware ? "&firmware=" + firmware : "") + "&output=redirect";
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

  if (tables) {
    return <>
      <p><a href={releases}>GitHub Releases</a> · <CodeSigningPolicyLink locale={locale} /></p>
      <DownloadTables copy={copy} platforms={platforms}
        downloadHref={downloadHref} openwrtGuide={openwrtGuide}>{children}</DownloadTables>
    </>;
  }

  function downloads({ os: platform, files, href, channels }) {
    const button = platform === os ? "button button--primary" : "button";
    if (href) return (
      <div className="platform__files">
        <a className={button} href={href} target="_blank" rel="noopener noreferrer">
          {copy.openWeb}<HomeIcon name="external" size={16} />
        </a>
      </div>
    );
    if (platform === "openwrt") return (
      <div className="platform__files">
        <a className={button} href={allPackages + "#openwrt"}>{copy.firmware}</a>
      </div>
    );
    const preferredArch = (platform === os && arch) || (platform === "macos" ? "arm64" : files[0].arch);
    const preferredFormat = platform === "linux" ? linuxFormat : files[0].format;
    const recommended = files.find(file => file.arch === preferredArch && file.format === preferredFormat);
    const archLabel = key => platform === "macos" ? (key === "arm64" ? copy.apple : "Intel")
      : key === "amd64" ? "x64" : "ARM64";
    return (
      <div className="platform__files">
        <a className={button} href={downloadHref(channels[0], platform, recommended)}>
          <HomeIcon name="download" size={16} />{copy[channels[0]]}
          <span className="platform__kind">{archLabel(recommended.arch)}{" "}
            {preferredFormat === "AppImage" ? preferredFormat : preferredFormat.toUpperCase()}</span>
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
                {p.os === os && <span className="platform__badge">{p.channels[0] === channel ? copy.recommended : copy.yours}</span>}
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
