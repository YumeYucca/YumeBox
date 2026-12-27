export const DownloadTables = ({ catalog, copy, platforms, back, installGuide, openwrtGuide }) => {
  const loading = catalog === undefined;
  const failed = catalog?.error;
  const [initialHash, setInitialHash] = useState(null);

  // Read the fragment before mounting Tabs; catalog updates should not reset the active platform.
  useEffect(() => {
    setInitialHash(window.location.hash.slice(1));
  }, []);

  const linkedPlatform = initialHash?.startsWith("wrt-") ? "openwrt" : initialHash;
  const platformIndex = Math.max(0, platforms.findIndex(({ os }) => os === linkedPlatform));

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
          <th scope="col">{copy.size}</th>
          <th scope="col">{copy.download}</th>
        </tr></thead>
        <tbody>
          {rows.map(file => (
            <tr key={file.name}>
              <th scope="row">{packageName(os, file)}</th>
              <td>{(file.size / 1048576).toFixed(1)} MiB</td>
              <td>
                <a href={file.href} title={file.name} aria-label={copy.download + " · " + file.name}>{copy.download}</a>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    );
  }

  function platformTables(os, name) {
    if (loading) return null;
    const rows = catalog.packages[os];
    if (!rows?.length) return <p>{copy.unavailable}</p>;
    if (os !== "openwrt") return packageTable(os, name, rows);

    const groups = new Map();
    for (const file of rows) {
      if (!groups.has(file.firmware)) groups.set(file.firmware, []);
      groups.get(file.firmware).push(file);
    }

    const series = [...groups.keys()].sort((a, b) => a.localeCompare(b, undefined, { numeric: true }));
    const linkedIndex = series.findIndex(firmware => "wrt-" + firmware === initialHash);
    const defaultIndex = Math.max(0, series.findLastIndex(firmware => firmware !== "SNAPSHOT"));
    return (
      <Tabs className="yb-catalog-tabs" sync={false} defaultTabIndex={linkedIndex === -1 ? defaultIndex : linkedIndex}>
        {series.map(firmware => (
          <Tab key={firmware} title={firmware} id={"wrt-" + firmware}>
            {packageTable(os, name + " " + firmware, groups.get(firmware))}
          </Tab>
        ))}
      </Tabs>
    );
  }

  return (
    <div className="yb-catalog" aria-busy={loading}>
      <div className="yb-catalog-links">
        <a href={back}>{copy.auto}</a>
        <a href={installGuide}>{copy.guide}</a>
      </div>
      {failed && <p role="alert">{copy.catalogError}</p>}
      {!failed && initialHash !== null && (
        <Tabs className="yb-catalog-tabs" sync={false} defaultTabIndex={platformIndex}>
          {platforms.map(({ os, name }) => (
            <Tab key={os} title={name} id={os}>
              <p>{copy[os]} {os === "openwrt" && <a href={openwrtGuide}>{copy.guide}</a>}</p>
              {platformTables(os, name)}
            </Tab>
          ))}
        </Tabs>
      )}
    </div>
  );
};
