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
      setTarget(params.get("channel") === "nightly" ? "pre-release" : /^v\d+\.\d+\.\d+$/.test(tag) ? tag : "latest");
    }
    readChannel();
    window.addEventListener("popstate", readChannel);
    return () => window.removeEventListener("popstate", readChannel);
  }, []);

  function switchChannel(next) {
    window.history.pushState(null, "", "?channel=" + next + window.location.hash);
    setTarget(next === "nightly" ? "pre-release" : "latest");
  }

  useEffect(() => {
    if (!target) return;
    const controller = new AbortController();
    const options = { signal: controller.signal };
    async function getReleaseCatalog(key) {
      const endpoint = key === "latest" ? "latest" : "tags/" + key;
      const root = "https://api.github.com/repos/YumeYucca/YumeBox/releases/";
      const response = await fetch(root + endpoint, options);
      if (!response.ok) throw new Error(response.statusText);
      const release = await response.json();
      if (release.draft || release.prerelease !== (key === "pre-release")) throw new Error("Unexpected release");

      // Nightly keeps a previous APK and stages new assets before changing the
      // release body. Only offer the three groups committed in that body.
      let published;
      if (release.prerelease) {
        const marker = release.body.match(/<!-- yumebox-nightly (.+) -->\s*$/);
        if (!marker) throw new Error("Missing Nightly inventory");
        const builds = JSON.parse(marker[1]);
        published = { ...builds.android.files, ...builds.desktop.files, ...builds.pages.files };
      }
      const files = {};
      for (let page = 1; ; page++) {
        const assetsResponse = await fetch(`${root}${release.id}/assets?per_page=100&page=${page}`, options);
        if (!assetsResponse.ok) throw new Error(assetsResponse.statusText);
        const assets = await assetsResponse.json();
        for (const asset of assets) {
          if (!asset.name.startsWith("YumeBox-") || asset.state !== "uploaded") continue;
          if (published && asset.digest !== "sha256:" + published[asset.name]) continue;
          files[asset.name] = asset.size;
        }
        if (assets.length < 100) break;
      }
      return { tag: release.tag_name, files };
    }

    function readPackages(key, { tag, files: sizes }) {
      if (key === "latest" ? !/^v\d+\.\d+\.\d+$/.test(tag) : tag !== key) {
        throw new Error("Mismatched release channel");
      }
      const base = repo + "/releases/download/" + tag + "/";
      const files = {};
      for (const [name, size] of Object.entries(sizes)) {
        const match = name.match(/^YumeBox-(android|web|win|linux|macos|wrt)(?:-(.+))?-v\d+\.\d+\.\d+(?:-n\.[a-f0-9]{8})?\.(.+)$/);
        if (!match) continue;
        let [, platform, arch, format] = match;
        if (platform === "wrt") {
          if (!arch?.includes("-")) continue;
          platform = "openwrt";
          const split = arch.indexOf("-");
          format = arch.slice(0, split);
          arch = arch.slice(split + 1);
        } else if (platform === "win") platform = "windows";
        if (!files[platform]) files[platform] = [];
        files[platform].push({ arch, format, href: base + encodeURIComponent(name), size, name });
      }
      // Legacy stable releases still need one APK link when no unified APK exists.
      if (!files.android && tag !== "pre-release") {
        const version = tag.slice(1);
        for (const variant of ["builtin", "external"]) {
          const name = `YumeBox-${variant}-${version}.apk`;
          if (!sizes[name]) continue;
          files.android = [{ format: "apk", href: base + name, size: sizes[name], name }];
          break;
        }
      }
      if (!Object.keys(files).length) throw new Error("No packages");
      return files;
    }

    async function load(key) {
      try {
        let files;
        const published = "https://raw.githubusercontent.com/YumeYucca/YumeBox/refs/heads/release-index/";
        const local = location.protocol === "http:" && ["localhost", "127.0.0.1", "[::1]"].includes(location.hostname);
        const sources = local ? ["http://127.0.0.1:3148/", published] : [published];
        const refresh = key.startsWith("v") ? "" : "?minute=" + Math.floor(Date.now() / 60000);
        for (const source of sources) {
          try {
            const response = await fetch(source + key + ".json" + refresh, options);
            if (!response.ok) continue;
            files = readPackages(key, await response.json());
            break;
          } catch {
            if (controller.signal.aborted) return;
          }
        }
        if (controller.signal.aborted) return;
        files ??= readPackages(key, await getReleaseCatalog(key));
        if (!controller.signal.aborted) setCatalogs(prev => ({ ...prev, [key]: { files } }));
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
    return <DownloadTables copy={copy} platforms={platforms}
      stable={catalogs[pinned ? target : "latest"]} nightly={catalogs["pre-release"]}
      preferNightly={nightly} back={basePath + "/download" + query}
      installGuide={installGuide} openwrtGuide={openwrtGuide} />;
  }

  const labels = { dmg: "DMG", pkg: "PKG", zip: "ZIP", exe: "EXE", deb: "DEB", rpm: "RPM" };

  function downloads({ os: platform, name }) {
    if (!current?.files) return null;
    const button = platform === os ? "button button--primary" : "button";
    const files = current.files[platform];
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
                {p.os === os && <span className="platform__badge">{current?.files?.[p.os] ? copy.recommended : copy.yours}</span>}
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
