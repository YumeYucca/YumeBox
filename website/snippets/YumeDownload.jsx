/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
import { YumeSite } from "/snippets/YumeSite.jsx";
import { HomeIcon } from "/snippets/HomeIcon.jsx";

export const YumeDownload = ({ locale, copy }) => {
  const repo = "https://github.com/YumeYucca/YumeBox";
  const [os, setOS] = useState("");
  const [target, setTarget] = useState("");
  const [release, setRelease] = useState(null);
  const [selection, setSelection] = useState({});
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
    if (/Android/i.test(agent)) setOS("android");
    else if (/Windows/i.test(agent)) setOS("windows");
    else if (/Macintosh/i.test(agent) && navigator.maxTouchPoints < 2) setOS("macos");
    else if (/Linux/i.test(agent)) setOS("linux");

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
          const match = name.match(/^YumeBox-(android|web|win|linux|macos|wrt)(?:-(.+))?-v(\d+\.\d+\.\d+(?:-n\.[a-f0-9]{8})?)\.(.+)$/);
          if (!match && !legacy) continue;
          let [, platform, arch, version, format] = match || [null, "android", "", legacy[2], legacy[1]];
          if (platform === "wrt") {
            platform = "openwrt";
            const split = arch.indexOf("-");
            format = arch.slice(0, split);
            arch = arch.slice(split + 1);
          } else if (platform === "win") platform = "windows";
          if (!files[platform]) files[platform] = [];
          files[platform].push({ arch, format, version, href: base + encodeURIComponent(name), size, name });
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
    const options = selection[platform] || {};
    const primary = router ? "format" : "arch";
    const secondary = router ? "arch" : "format";
    const first = [...new Set(files.map(file => file[primary]))];
    const preferred = platform === "macos" ? "arm64" : router ? "25.12" : "amd64";
    const selected = first.includes(options[primary]) ? options[primary] : first.includes(preferred) ? preferred : first[0];
    const variants = files.filter(file => file[primary] === selected);
    const second = variants.map(file => file[secondary]);
    const defaultFormat = { android: "builtin", windows: "exe", macos: "dmg", linux: "AppImage" }[platform];
    const chosen = variants.find(file => file[secondary] === options[secondary]) ||
      (router ? null : variants.find(file => file.format === defaultFormat) || variants[0]);
    function picker(field, values, value) {
      if (values.length < 2 && value) return null;
      if (!values[0]) return null;
      const label = field === "arch" ? copy.arch : router ? copy.firmware : copy.format;
      return (
        <select aria-label={label} value={value} onChange={event => setSelection({ ...selection,
          [platform]: { ...options, [field]: event.target.value } })}>
          {!value && <option value="" disabled>{label}</option>}
          {values.map(key => (
            <option key={key} value={key}>{platform === "macos" && field === "arch"
              ? (key === "arm64" ? copy.apple : "Intel") : key === "amd64" ? "x64" : key === "arm64" ? "ARM64" : labels[key] || key}</option>
          ))}
        </select>
      );
    }
    const dialogId = "packages-" + platform;
    const open = () => document.getElementById(dialogId).showModal();
    const caption = <>{nightly ? copy.nightly : copy.stable} <span className="platform__kind">{kind}</span></>;
    return (
      <div className="platform__files">
        {router ? (
          <button className={button} onClick={open} aria-haspopup="dialog">
            {caption} <HomeIcon name="down" size={16} />
          </button>
        ) : (
          <a className={button} href={chosen.href} title={chosen.name}>
            <HomeIcon name="download" size={16} />{caption}
          </a>
        )}
        {!router && files.length > 1 && (
          <button className="platform__more" onClick={open} aria-haspopup="dialog"
            aria-label={kind + " · " + copy.format} title={copy.format}>
            <HomeIcon name="down" size={16} />
          </button>
        )}
        {(router || files.length > 1) && (
          <dialog id={dialogId} className="package-dialog" aria-label={name}
            onClick={event => { if (event.target === event.currentTarget) event.currentTarget.close(); }}>
            <div className="package-dialog__body">
              <div className="platform__head">
                <h2>{name}</h2>
                <button className="icon-link" aria-label={copy.close}
                  onClick={event => event.currentTarget.closest("dialog").close()}>
                  <HomeIcon name="close" />
                </button>
              </div>
              <p>{copy[platform]}</p>
              {picker(primary, first, selected)}
              {picker(secondary, second, chosen?.[secondary] || "")}
              {chosen && (
                <>
                  <span className="platform__kind">{chosen.name} · {(chosen.size / 1048576).toFixed(1)} MiB</span>
                  <a className="button" href={chosen.href}>
                    <HomeIcon name="download" size={16} />{copy.download}
                  </a>
                </>
              )}
              {current.checksums && <a className="platform__kind" href={current.checksums}>SHA256SUMS</a>}
            </div>
          </dialog>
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
                {p.os === os && <span className="platform__badge">{copy.yours}</span>}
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
