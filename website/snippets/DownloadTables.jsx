export const DownloadTables = ({ copy, repo, platforms, stable, nightly, stableUrl, nightlyUrl, preferNightly, back, installGuide, openwrtGuide }) => {
  const loading = !stable || !nightly;
  const failed = stable?.error && nightly?.error;
  const releases = preferNightly ? [nightly, stable] : [stable, nightly];

  useEffect(() => {
    if (loading || !window.location.hash) return;
    const heading = document.getElementById(window.location.hash.slice(1));
    if (heading?.closest(".yb-catalog")) heading.scrollIntoView();
  }, [loading]);

  function architecture(os, file) {
    if (os === "openwrt") return file.arch;
    if (os === "web") return "Web";
    if (os === "android") return "ARM64 · " + (file.format === "external" ? copy.external : copy.builtin);
    if (os === "macos") return file.arch === "arm64" ? copy.apple : "Intel";
    return file.arch === "amd64" ? "x64" : "ARM64";
  }

  function format(os, file) {
    if (os === "android") return "APK";
    if (os === "openwrt") return "tar.gz";
    return ["AppImage", "tar.gz"].includes(file.format) ? file.format : file.format.toUpperCase();
  }

  function packageTable(os, release, files, version) {
    const channel = release === nightly ? "nightly" : "stable";
    const id = os + "-" + channel + (version ? "-" + version : "");
    return (
      <div key={id}>
        <h3 id={id}>{copy[channel]}{version && " · " + version}</h3>
        <table aria-labelledby={id}>
          <thead><tr>
            <th scope="col">{os === "openwrt" ? "DISTRIB_ARCH" : copy.arch}</th>
            <th scope="col">{copy.size}</th>
            <th scope="col">{copy.download}</th>
          </tr></thead>
          <tbody>
            {files.map(file => (
              <tr key={file.name}>
                <th scope="row">{architecture(os, file)}</th>
                <td>{(file.size / 1048576).toFixed(1)} MiB</td>
                <td><a href={file.href} title={file.name} aria-label={file.name}>{format(os, file)}</a></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    );
  }

  function platformTables(os) {
    const tables = [];
    for (const release of releases) {
      const files = release?.files?.[os];
      if (!files) continue;
      if (os !== "openwrt") {
        tables.push(packageTable(os, release, files));
        continue;
      }
      const series = new Map();
      for (const file of files) {
        if (!series.has(file.format)) series.set(file.format, []);
        series.get(file.format).push(file);
      }
      for (const [version, packages] of series) {
        tables.push(packageTable(os, release, packages, version));
      }
    }
    if (tables.length) return tables;
    return stable?.files && nightly?.files ? <p>{copy.unavailable}</p> : null;
  }

  return (
    <div className="yb-catalog" aria-busy={loading}>
      <div className="yb-catalog-links">
        <a href={back}>{copy.auto}</a>
        <a href={installGuide}>{copy.guide}</a>
        {stable?.error && <a href={stableUrl}>{copy.stable} · GitHub Releases</a>}
        {nightly?.error && <a href={nightlyUrl}>{copy.nightly} · GitHub Releases</a>}
        {!stable?.error && !nightly?.error && <a href={repo + "/releases"}>GitHub Releases</a>}
      </div>
      {!failed && platforms.map(({ os, name }) => (
        <section key={os}>
          <h2 id={os}>{name}</h2>
          <p>{copy[os]} {os === "openwrt" && <a href={openwrtGuide}>{copy.guide}</a>}</p>
          {platformTables(os)}
        </section>
      ))}
    </div>
  );
};
