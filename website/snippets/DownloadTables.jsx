export const DownloadTables = ({ copy, repo, stable, nightly, reload, back }) => {
  const loading = !stable || !nightly;
  const series = [...new Set([stable, nightly].flatMap(release =>
    (release?.files?.openwrt || []).map(file => file.format)))].sort();

  function packageTable(os, firmware) {
    const channels = [stable, nightly].map((release, index) => {
      const files = release.files?.[os];
      return {
        label: index === 0 ? copy.stable : copy.nightly,
        files: firmware ? files?.filter(file => file.format === firmware) : files,
      };
    }).filter(channel => channel.files?.length);
    if (!channels.length) return <p>{copy.unavailable}</p>;

    const rows = new Map();
    channels.forEach(({ files }, i) => {
      for (const file of files) {
        // The unified Android APK, like the legacy builtin APK, includes Geo data.
        const format = file.format === "apk" ? "builtin" : file.format;
        const key = (file.arch || "") + ":" + format;
        if (!rows.has(key)) rows.set(key, { key, arch: file.arch, format, files: [] });
        rows.get(key).files[i] = file;
      }
    });
    return (
      <table aria-label={firmware || os}>
        <thead><tr>
          <th scope="col">{os === "openwrt" ? "DISTRIB_ARCH" : copy.packages}</th>
          {channels.map(({ label }) => <th scope="col" key={label}>{label}</th>)}
        </tr></thead>
        <tbody>
          {[...rows.values()].map(row => (
            <tr key={row.key}>
              <th scope="row">{packageName(os, row)}</th>
              {channels.map(({ label }, i) => {
                const file = row.files[i];
                return (
                  <td key={label}>
                    {file ? (
                      <a href={file.href} title={file.name} aria-label={label + " · " + file.name}>
                        {copy.download}<span>{(file.size / 1048576).toFixed(1)} MiB</span>
                      </a>
                    ) : "—"}
                  </td>
                );
              })}
            </tr>
          ))}
        </tbody>
      </table>
    );
  }

  function packageName(os, row) {
    if (os === "openwrt") return row.arch;
    if (os === "android") return <>ARM64 · {copy[row.format]} <span>APK</span></>;
    if (os === "web") return <>Web <span>ZIP</span></>;
    const arch = os === "macos" ? (row.arch === "arm64" ? copy.apple : "Intel") : row.arch === "amd64" ? "x64" : "ARM64";
    const format = ["AppImage", "tar.gz"].includes(row.format) ? row.format : row.format.toUpperCase();
    return <>{arch} <span>{format}</span></>;
  }

  return (
    <div className="yb-catalog">
      {loading && <p role="status">{copy.loading}</p>}
      {(stable?.error || nightly?.error) && (
        <p role="alert">{copy.error} <button onClick={reload}>{copy.retry}</button></p>
      )}
      {!loading && !(stable.error && nightly.error) && (
          <Tabs sync={false}>
            <Tab title="Android" id="android"><p>{copy.android}</p>{packageTable("android")}</Tab>
            <Tab title="Windows" id="windows"><p>{copy.windows}</p>{packageTable("windows")}</Tab>
            <Tab title="macOS" id="macos"><p>{copy.macos}</p>{packageTable("macos")}</Tab>
            <Tab title="Linux" id="linux"><p>{copy.linux}</p>{packageTable("linux")}</Tab>
            <Tab title="Web" id="web"><p>{copy.web}</p>{packageTable("web")}</Tab>
            <Tab title="OpenWrt" id="openwrt">
              <p>{copy.openwrt} <a href={repo + "/blob/Moe/openwrt/README.md#离线安装"}>{copy.guide}</a></p>
              {series.length ? (
                <Tabs sync={false} defaultTabIndex={Math.max(0, series.findLastIndex(value => value !== "SNAPSHOT"))}>
                  {series.map(value => (
                    <Tab key={value} title={value} id={"wrt-" + value}>{packageTable("openwrt", value)}</Tab>
                  ))}
                </Tabs>
              ) : <p>{copy.unavailable}</p>}
            </Tab>
          </Tabs>
      )}
      <div className="yb-catalog-links">
        <a href={back}>{copy.auto}</a>
        <a href={repo + "/releases"}>GitHub Releases</a>
      </div>
    </div>
  );
};
