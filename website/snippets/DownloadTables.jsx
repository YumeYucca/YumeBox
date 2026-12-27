export const DownloadTables = ({ platforms, copy, repo, stable, nightly, reload, back }) => {
  const [firmware, setFirmware] = useState("");
  const loading = !stable || !nightly;
  const channels = [stable, nightly];
  const series = [...new Set(channels.flatMap(release =>
    (release?.files?.openwrt || []).map(file => file.format)))].sort();
  const active = firmware || series.filter(value => value !== "SNAPSHOT").at(-1) || series[0];

  useEffect(() => {
    if (loading || !window.location.hash) return;
    const anchor = document.getElementById(window.location.hash.slice(1));
    if (anchor?.closest(".yb-catalog")) anchor.scrollIntoView();
  }, [loading]);

  function rowsFor(os) {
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
    return [...rows.values()];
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
          <nav aria-label={copy.packages}>
            {platforms.map(p => <a key={p.os} href={"#" + p.os}>{p.name}</a>)}
          </nav>
          {platforms.map(({ os, name }) => {
            const rows = rowsFor(os);
            if (!rows.length) return null;
            return (
              <section key={os} id={os}>
                <h2>{name}</h2>
                <p>{copy[os]} {os === "openwrt" && <a href={repo + "/blob/Moe/openwrt/README.md#离线安装"}>{copy.guide}</a>}</p>
                {os === "openwrt" && (
                  <div className="yb-firmware" role="group" aria-label={copy.firmware}>
                    {series.map(value => <button key={value} aria-pressed={value === active}
                      onClick={() => setFirmware(value)}>{value}</button>)}
                  </div>
                )}
                <table aria-label={name}>
                  <thead><tr>
                    <th scope="col">{os === "openwrt" ? "DISTRIB_ARCH" : copy.packages}</th>
                    <th scope="col">{copy.stable}</th><th scope="col">{copy.nightly}</th>
                  </tr></thead>
                  <tbody>
                    {rows.map(row => (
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
              </section>
            );
          })}
          <p>{channels.map(release => release.checksums && (
            <a key={release.tag} href={release.checksums}>{release.tag} · SHA256SUMS</a>
          ))}</p>
        </>
      )}
    </div>
  );
};
