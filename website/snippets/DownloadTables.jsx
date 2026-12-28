export const DownloadTables = ({ channels, catalogs, copy, platforms, downloadHref, openwrtGuide, children }) => {
  const sections = Array.isArray(children) ? children : [children];

  useEffect(() => {
    if (!window.location.hash) return;
    const heading = document.getElementById(window.location.hash.slice(1));
    if (heading?.closest(".yb-catalog")) heading.scrollIntoView();
  }, [catalogs.stable, catalogs.nightly]);

  function packageName(os, { arch, format }) {
    if (os === "openwrt") return arch;
    const formatName = ["AppImage", "tar.gz"].includes(format) ? format : format.toUpperCase();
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
            <tr key={channel + "-" + file.arch + "-" + file.format}>
              <th scope="row">{packageName(os, file)}</th>
              <td>{copy[channel]}</td>
              <td>
                <a title={file.name} href={downloadHref(channel, os, file)} aria-label={copy.download + " · " + copy[channel] + " · " + label + " · " + packageName(os, file)}>{copy.download}</a>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    );
  }

  function platformTables({ os, name }) {
    const groups = new Map();
    for (const channel of channels) {
      for (const file of catalogs[channel]?.packages?.[os] ?? []) {
        const firmware = os === "openwrt" ? file.firmware : "";
        if (!groups.has(firmware)) groups.set(firmware, []);
        groups.get(firmware).push({ channel, file });
      }
    }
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
    <div className="yb-catalog">
      {sections.map(section => {
        const os = section?.props?.["data-platform"];
        const platform = platforms.find(p => p.os === os);
        if (!platform || (!platform.href && !channels.some(channel => catalogs[channel]?.packages?.[os]?.length))) return null;
        return (
          <section key={os}>
            {section.props.children}
            <p>{copy[os]} {os === "openwrt" && <a href={openwrtGuide}>{copy.guide}</a>}</p>
            {platform.href
              ? <a href={platform.href} target="_blank" rel="noopener noreferrer">{copy.openWeb}</a>
              : platformTables(platform)}
          </section>
        );
      })}
    </div>
  );
};
