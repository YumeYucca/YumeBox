export const DownloadTables = ({ copy, repo, stable, nightly, reload, back }) => {
  const loading = !stable || !nightly;
  const channels = [stable, nightly];
  const series = [...new Set(channels.flatMap(release =>
    (release?.files?.openwrt || []).map(file => file.format)))].sort();

  function packageTable(os, active) {
    const rows = new Map();
    channels.forEach((release, i) => {
      for (const file of release?.files?.[os] || []) {
        if (os === "openwrt" && file.format !== active) continue;
        // The unified Android APK, like the legacy builtin APK, includes Geo data.
        const format = file.format === "apk" ? "builtin" : file.format;
        const key = (file.arch || "") + ":" + format;
        if (!rows.has(key)) rows.set(key, { key, arch: file.arch, format, files: [null, null] });
        rows.get(key).files[i] = file;
      }
    });
    if (!rows.size) return null;
    return (
      <table aria-label={active || os}>
        <thead><tr>
          <th scope="col">{os === "openwrt" ? "DISTRIB_ARCH" : copy.packages}</th>
          <th scope="col">{copy.stable}</th><th scope="col">{copy.nightly}</th>
        </tr></thead>
        <tbody>
          {[...rows.values()].map(row => (
            <tr key={row.key}>
              <th scope="row">{packageName(os, row)}</th>
              {row.files.map((file, i) => (
                <td key={i}>{file ? <a href={file.href} title={file.name} aria-label={file.name}>
                  {(file.size / 1048576).toFixed(1)} MiB
                </a> : "—"}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    );
  }

  function packageName(os, row) {
    if (os === "openwrt") return row.arch;
    if (os === "android") return "ARM64 APK · " + copy[row.format];
    if (os === "web") return "ZIP";
    const arch = os === "macos" ? (row.arch === "arm64" ? copy.apple : "Intel") : row.arch === "amd64" ? "x64" : "ARM64";
    const format = ["AppImage", "tar.gz"].includes(row.format) ? row.format : row.format.toUpperCase();
    return arch + " · " + format;
  }

  return (
    <div className="yb-catalog">
      <p><a href={back}>{copy.auto}</a> · <a href={repo + "/releases"}>GitHub Releases</a></p>
      {loading && <p role="status">{copy.loading}</p>}
      {(stable?.error || nightly?.error) && (
        <p role="alert">{copy.error} <button onClick={reload}>{copy.retry}</button></p>
      )}
      {!loading && !(stable.error && nightly.error) && (
        <>
          <Tabs sync={false}>
            <Tab title="Android" id="android"><p>{copy.android}</p>{packageTable("android")}</Tab>
            <Tab title="Windows" id="windows"><p>{copy.windows}</p>{packageTable("windows")}</Tab>
            <Tab title="macOS" id="macos"><p>{copy.macos}</p>{packageTable("macos")}</Tab>
            <Tab title="Linux" id="linux"><p>{copy.linux}</p>{packageTable("linux")}</Tab>
            <Tab title="Web" id="web"><p>{copy.web}</p>{packageTable("web")}</Tab>
            <Tab title="OpenWrt" id="openwrt">
              <p>{copy.openwrt} <a href={repo + "/blob/Moe/openwrt/README.md#离线安装"}>{copy.guide}</a></p>
              {series.length > 0 && (
                <Tabs sync={false} defaultTabIndex={Math.max(0, series.findLastIndex(value => value !== "SNAPSHOT"))}>
                  {series.map(value => (
                    <Tab key={value} title={value} id={"wrt-" + value}>{packageTable("openwrt", value)}</Tab>
                  ))}
                </Tabs>
              )}
            </Tab>
          </Tabs>
          <p>{channels.map(release => release.checksums && (
            <a key={release.tag} href={release.checksums}>{release.tag} · SHA256SUMS</a>
          ))}</p>
        </>
      )}
    </div>
  );
};
