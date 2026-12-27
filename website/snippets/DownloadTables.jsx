export const DownloadTables = ({ stable, nightly, preferNightly, copy, platforms, back, installGuide, openwrtGuide, children }) => {
  const loading = !stable || !nightly;
  const channels = preferNightly ? ["nightly", "stable"] : ["stable", "nightly"];
  const catalogs = { stable, nightly };
  const sections = Array.isArray(children) ? children : [children];

  useEffect(() => {
    if (loading || !window.location.hash) return;
    const heading = document.getElementById(window.location.hash.slice(1));
    if (heading?.closest(".yb-catalog")) heading.scrollIntoView();
  }, [loading]);

  function packageName(os, { arch, format }) {
    if (os === "openwrt") return arch;
    const formatName = ["AppImage", "tar.gz"].includes(format) ? format : format.toUpperCase();
    if (os === "web") return formatName;
    const archName = os === "macos" ? (arch === "arm64" ? copy.apple : "Intel")
      : arch === "amd64" ? "x64" : arch === "arm64" ? "ARM64" : arch;
    return archName + " · " + formatName;
  }

  function packageTable(os, label, rows) {
    return (
      <table aria-label={label}>
        <thead><tr>
          <th scope="col">{copy.packages}</th>
          <th scope="col">{copy.channel}</th>
          <th scope="col">{copy.download}</th>
        </tr></thead>
        <tbody>
          {rows.map(({ channel, file }) => (
            <tr key={channel + "-" + file.name}>
              <th scope="row">{packageName(os, file)}</th>
              <td>{copy[channel]}</td>
              <td>
                <a href={file.href} title={file.name} aria-label={copy.download + " · " + copy[channel] + " · " + file.name}>{copy.download}</a>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    );
  }

  function platformTables(os, name) {
    const groups = new Map();
    for (const channel of channels) {
      for (const file of catalogs[channel]?.packages?.[os] ?? []) {
        const firmware = os === "openwrt" ? file.firmware : "";
        if (!groups.has(firmware)) groups.set(firmware, []);
        groups.get(firmware).push({ channel, file });
      }
    }
    if (!groups.size) return stable?.packages && nightly?.packages ? <p>{copy.unavailable}</p> : null;
    if (os !== "openwrt") return packageTable(os, name, groups.get(""));

    const series = [...groups.keys()].sort((a, b) => a.localeCompare(b, undefined, { numeric: true }));
    return series.map(firmware => (
      <div key={firmware}>
        <h3 id={"wrt-" + firmware}>{firmware}</h3>
        {packageTable(os, name + " " + firmware, groups.get(firmware))}
      </div>
    ));
  }

  return (
    <div className="yb-catalog" aria-busy={loading}>
      <div className="yb-catalog-links">
        <a href={back}>{copy.auto}</a>
        <a href={installGuide}>{copy.guide}</a>
      </div>
      {channels.map(channel => catalogs[channel]?.error && (
        <p key={channel} role="alert">{copy[channel]} · {copy.catalogError}</p>
      ))}
      {sections.map(section => {
        const os = section?.props?.["data-platform"];
        const platform = platforms.find(p => p.os === os);
        if (!platform) return null;
        return (
          <section key={os}>
            {section.props.children}
            <p>{copy[os]} {os === "openwrt" && <a href={openwrtGuide}>{copy.guide}</a>}</p>
            {platformTables(os, platform.name)}
          </section>
        );
      })}
    </div>
  );
};
