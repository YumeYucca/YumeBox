/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
import { YumeSite } from "/snippets/YumeSite.jsx";
import { HomeIcon } from "/snippets/HomeIcon.jsx";

export const YumeDownload = ({ locale, copy }) => {
  const repo = "https://github.com/YumeYucca/YumeBox";
  const [os, setOS] = useState("");
  const [arch, setArch] = useState("");
  const [linuxFormat, setLinuxFormat] = useState("AppImage");
  const [target, setTarget] = useState("");
  const [release, setRelease] = useState(null);
  const [expanded, setExpanded] = useState("");
  const [firmware, setFirmware] = useState("");
  const [retry, setRetry] = useState(0);
  const nightly = target === "pre-release";
  const pinned = target && !nightly && target !== "latest";
  const query = nightly ? "?channel=nightly" : "?channel=stable" + (pinned ? "&tag=" + target : "");
  const releaseUrl = repo + "/releases/" + (target && target !== "latest" ? "tag/" + target : "latest");
  const platforms = [
    { os: "android", name: "Android", icon: "phone" },
    { os: "windows", name: "Windows", icon: "windows" },
    { os: "macos", name: "macOS", icon: "apple" },
    { os: "linux", name: "Linux", icon: "linux" },
    { os: "web", name: "Web", icon: "web" },
    { os: "openwrt", name: "OpenWrt", icon: "openwrt" },
  ];

  useEffect(() => {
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

    function readChannel() {
      const params = new URLSearchParams(window.location.search);
      const tag = params.get("tag");
      setTarget(params.get("channel") === "nightly" ? "pre-release" : /^v\d+\.\d+\.\d+$/.test(tag) ? tag : "latest");
    }
    readChannel();
    window.addEventListener("popstate", readChannel);
    return () => window.removeEventListener("popstate", readChannel);
  }, []);

  function switchChannel(next, platform) {
    const hash = platform ? "#" + platform : window.location.hash;
    window.history.pushState(null, "", "?channel=" + next + hash);
    setTarget(next === "nightly" ? "pre-release" : "latest");
  }

  useEffect(() => {
    if (!target) return;
    setExpanded("");
    const controller = new AbortController();
    // The public GitHub API is rate-limited by IP. CI publishes a small, public
    // catalog for each channel and keeps stable catalogs at their original tags.
    const index = "https://raw.githubusercontent.com/YumeYucca/YumeBox/refs/heads/release-index/";
    const refresh = pinned ? "" : "?minute=" + Math.floor(Date.now() / 60000);
    fetch(index + target + ".json" + refresh, { signal: controller.signal })
      .then(response => {
        if (!response.ok) throw new Error(response.statusText);
        return response.json();
      })
      .then(({ tag, files: sizes, checksums }) => {
        if (target === "latest" ? !/^v\d+\.\d+\.\d+$/.test(tag) : tag !== target) {
          throw new Error("Mismatched release channel");
        }
        const base = repo + "/releases/download/" + tag + "/";
        const files = {};
        for (const [name, size] of Object.entries(sizes)) {
          // v1.0.0 predates the unified Android APK.
          const legacy = name.match(/^YumeBox-(builtin|external)-(\d+\.\d+\.\d+)\.apk$/);
          const match = name.match(/^YumeBox-(android|web|win|linux|macos|wrt)(?:-(.+))?-v\d+\.\d+\.\d+(?:-n\.[a-f0-9]{8})?\.(.+)$/);
          if (!match && !legacy) continue;
          let [, platform, arch, format] = match || [null, "android", "", legacy[1]];
          if (platform === "wrt") {
            platform = "openwrt";
            const split = arch.indexOf("-");
            format = arch.slice(0, split);
            arch = arch.slice(split + 1);
          } else if (platform === "win") platform = "windows";
          if (!files[platform]) files[platform] = [];
          files[platform].push({ arch, format, href: base + encodeURIComponent(name), size, name });
        }
        if (!Object.keys(files).length) throw new Error("No packages");
        if (!controller.signal.aborted) setRelease({ target, files, tag, checksums: checksums && base + "SHA256SUMS" });
      })
      .catch(() => {
        if (!controller.signal.aborted) setRelease({ target, error: true });
      });
    return () => controller.abort();
  }, [target, retry]);

  const current = release?.target === target ? release : null;
  const other = nightly ? "stable" : "nightly";
  const labels = { dmg: "DMG", pkg: "PKG", zip: "ZIP", exe: "EXE", deb: "DEB", rpm: "RPM", apk: "APK",
    builtin: copy.builtin, external: copy.external };

  function downloads({ os: platform, name }) {
    if (!current || current.error) return null;
    const files = current.files[platform];
    const button = platform === os ? "button button--primary" : "button";
    const kind = platform === "android" ? "APK" : name;
    if (!files) return (
      <div className="platform__files">
        <button className={button} onClick={() => switchChannel(other, platform)} title={copy.unavailable}>
          {copy[other]} <span className="platform__kind">{kind}</span> <HomeIcon name="external" size={15} />
        </button>
      </div>
    );
    const router = platform === "openwrt";
    const preferredArch = (platform === os && arch) || (platform === "macos" ? "arm64" : "amd64");
    const preferredFormat = { android: "builtin", windows: "exe", macos: "dmg", linux: linuxFormat }[platform];
    const recommended = !router && (files.find(file => file.arch === preferredArch && file.format === preferredFormat)
      || files.find(file => file.format === preferredFormat) || files[0]);
    const archLabel = key => platform === "macos" ? (key === "arm64" ? copy.apple : "Intel")
      : key === "amd64" ? "x64" : key === "arm64" ? "ARM64" : key;
    const formatLabel = key => labels[key] || key;
    const channel = nightly ? copy.nightly : copy.stable;
    const open = expanded === platform;
    const toggle = () => setExpanded(open ? "" : platform);
    const id = "packages-" + platform;
    const series = router && open ? [...new Set(files.map(file => file.format))] : [];
    const active = series.includes(firmware) ? firmware : series.filter(value => value !== "SNAPSHOT").at(-1) || series[0];
    return (
      <div className="platform__files">
        {router ? (
          <button className={button} onClick={toggle} aria-expanded={open} aria-controls={id}>
            {channel} <span className="platform__kind">{kind}</span> <HomeIcon name="down" size={16} />
          </button>
        ) : (
          <a className={button} href={recommended.href} title={recommended.name}>
            <HomeIcon name="download" size={16} />{channel}
            <span className="platform__kind">{recommended.arch
              ? archLabel(recommended.arch) + " " + formatLabel(recommended.format) : kind}</span>
          </a>
        )}
        {!router && files.length > 1 && (
          <button className="platform__more" onClick={toggle} aria-expanded={open} aria-controls={id}
            aria-label={kind + " · " + copy.more} title={copy.more}>
            <HomeIcon name="down" size={16} />
          </button>
        )}
        {open && (
          <div className="platform__options" id={id}>
            {router && (
              <div className="platform__series" role="group" aria-label={copy.firmware}>
                {series.map(value => (
                  <button key={value} aria-pressed={value === active} onClick={() => setFirmware(value)}>{value}</button>
                ))}
              </div>
            )}
            {files.map(file => {
              if (router && file.format !== active) return null;
              return (
                <a key={file.name} href={file.href} title={file.name}>
                  <span>{archLabel(file.arch)} {!router && formatLabel(file.format)}
                    {file === recommended && <HomeIcon name="check" size={14} />}
                  </span>
                  <span className="platform__kind">{(file.size / 1048576).toFixed(1)} MiB</span>
                </a>
              );
            })}
            {current.checksums && <a href={current.checksums}>SHA256SUMS</a>}
          </div>
        )}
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
            <a href={releaseUrl}>{pinned ? target : copy.releases} <HomeIcon name="external" size={13} /></a>
            <button className="channel-switch" onClick={() => switchChannel(other)}>
              {copy[other]} <HomeIcon name="external" size={13} />
            </button>
            {pinned && <button onClick={() => switchChannel("stable")}>{copy.latest}</button>}
          </div>
          <div role="status">
            {!current && copy.loading}
            {current?.error && <>{copy.error} <button onClick={() => { setRelease(null); setRetry(retry + 1); }}>{copy.retry}</button></>}
          </div>
        </section>
        <section className="wrapper platforms" aria-busy={!current}>
          {platforms.map(p => (
            <article id={p.os} className={p.os === os ? "platform is-yours" : "platform"} key={p.os}>
              <div className="platform__head">
                <HomeIcon name={p.icon} size={26} />
                <h2>{p.name}</h2>
                {p.os === os && <span className="platform__badge">{current?.files?.[p.os] ? copy.recommended : copy.yours}</span>}
              </div>
              <p>{copy[p.os]} {p.os === "openwrt" && current?.files?.openwrt &&
                <a href={repo + "/blob/" + current.tag + "/openwrt/README.md#离线安装"}>{copy.guide}</a>}</p>
              {downloads(p)}
            </article>
          ))}
        </section>
      </main>
    </YumeSite>
  );
};
