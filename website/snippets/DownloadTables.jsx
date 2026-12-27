export const DownloadTables = ({ stable, nightly, preferNightly, copy, platforms, stableBack, nightlyBack, installGuide, openwrtGuide }) => {
  const [fragment, setFragment] = useState("");
  const initialChannel = preferNightly ? "nightly" : "stable";
  const initialCatalog = preferNightly ? nightly : stable;

  useEffect(() => {
    setFragment(window.location.hash.slice(1));
  }, []);

  useEffect(() => {
    if (initialCatalog?.packages && fragment) {
      document.getElementById(initialChannel + "-" + fragment)?.scrollIntoView();
    }
  }, [initialCatalog, initialChannel, fragment]);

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

  function platformTables(channel, catalog, os, name) {
    const rows = catalog.packages[os];
    if (!rows?.length) return <p>{copy.unavailable}</p>;
    if (os !== "openwrt") return packageTable(os, name, rows);

    const groups = new Map();
    for (const file of rows) {
      if (!groups.has(file.firmware)) groups.set(file.firmware, []);
      groups.get(file.firmware).push(file);
    }

    const series = [...groups.keys()].sort((a, b) => a.localeCompare(b, undefined, { numeric: true }));
    return series.map(firmware => (
      <div key={firmware}>
        <h3 id={channel + "-wrt-" + firmware}>{firmware}</h3>
        {packageTable(os, name + " " + firmware, groups.get(firmware))}
      </div>
    ));
  }

  function channelContent(channel, catalog, back) {
    return (
      <div aria-busy={catalog === undefined}>
        <div className="yb-catalog-links">
          <a href={back}>{copy.auto}</a>
          <a href={installGuide}>{copy.guide}</a>
        </div>
        {catalog?.error && <p role="alert">{copy.catalogError}</p>}
        {catalog?.packages && platforms.map(({ os, name }) => (
          <section key={os}>
            <h2 id={channel + "-" + os}>{name}</h2>
            <p>{copy[os]} {os === "openwrt" && <a href={openwrtGuide}>{copy.guide}</a>}</p>
            {platformTables(channel, catalog, os, name)}
          </section>
        ))}
      </div>
    );
  }

  return (
    <div className="yb-catalog">
      <Tabs className="yb-catalog-tabs" sync={false} defaultTabIndex={preferNightly ? 1 : 0}>
        <Tab title={copy.stable} id="stable">{channelContent("stable", stable, stableBack)}</Tab>
        <Tab title={copy.nightly} id="nightly">{channelContent("nightly", nightly, nightlyBack)}</Tab>
      </Tabs>
    </div>
  );
};
