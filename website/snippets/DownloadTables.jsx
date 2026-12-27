export const DownloadTables = ({ copy, repo, platforms, stable, nightly, preferNightly, reload, back }) => {
  const loading = !stable || !nightly;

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

  function channelTabs(os) {
    const groups = [];
    for (const release of [stable, nightly]) {
      const files = release.files?.[os];
      if (!files) continue;
      const channel = release === nightly ? "nightly" : "stable";
      const title = copy[channel];
      if (os !== "openwrt") {
        groups.push({ channel, title, files, release });
        continue;
      }
      // Keep firmware and channel on one tab bar instead of nesting a third level.
      const series = new Map();
      for (const file of files) {
        if (!series.has(file.format)) series.set(file.format, []);
        series.get(file.format).push(file);
      }
      for (const [version, packages] of series) {
        groups.push({ channel, title: title + " · " + version, version, files: packages, release });
      }
    }
    if (!groups.length) return <p>{copy.unavailable}</p>;
    const preferred = preferNightly ? "nightly" : "stable";
    const channel = groups.some(group => group.channel === preferred) ? preferred : groups[0].channel;
    const initial = groups.findLastIndex(group => group.channel === channel && group.version !== "SNAPSHOT");
    return (
      <Tabs sync={false} defaultTabIndex={Math.max(0, initial)}>
        {groups.map(({ channel, title, version, files, release }) => {
          const id = os + "-" + channel + (version ? "-" + version : "");
          const query = channel === "nightly" ? "?channel=nightly" : "?channel=stable&tag=" + release.tag;
          return (
            <Tab title={title} id={id} key={id}>
              <table aria-label={title}>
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
              <div className="yb-catalog-links">
                <a href={back + query}>{copy.auto}</a>
                <a href={repo + "/releases/tag/" + release.tag}>GitHub Releases</a>
              </div>
            </Tab>
          );
        })}
      </Tabs>
    );
  }

  return (
    <div className="yb-catalog">
      {loading && <p role="status">{copy.loading}</p>}
      {(stable?.error || nightly?.error) && (
        <p role="alert">{copy.error} <button onClick={reload}>{copy.retry}</button> · <a href={repo + "/releases"}>GitHub Releases</a></p>
      )}
      {!loading && !(stable.error && nightly.error) && (
        <Tabs sync={false}>
          {platforms.map(({ os, name }) => (
            <Tab title={name} id={os} key={os}>
              <p>{copy[os]} {os === "openwrt" && <a href={repo + "/blob/Moe/openwrt/README.md#离线安装"}>{copy.guide}</a>}</p>
              {channelTabs(os)}
            </Tab>
          ))}
        </Tabs>
      )}
    </div>
  );
};
