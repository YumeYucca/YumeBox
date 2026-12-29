export const DownloadTables = ({ copy, platforms, downloadHref, openwrtGuide, children }) => {
  const sections = Array.isArray(children) ? children : [children];

  useEffect(() => {
    if (!window.location.hash) return;
    const heading = document.getElementById(window.location.hash.slice(1));
    if (heading?.closest(".yb-catalog")) heading.scrollIntoView();
  }, []);

  function packageName(os, { arch, format }) {
    if (os === "openwrt") return arch;
    const formatName = ["AppImage", "tar.gz"].includes(format) ? format : format.toUpperCase();
    if (!arch) return formatName;
    const archName = os === "macos" ? (arch === "arm64" ? copy.apple : "Intel")
      : arch === "amd64" ? "x64" : arch === "arm64" ? "ARM64" : arch;
    return archName + " · " + formatName;
  }

  function packageTable({ os, name, channels }, files, firmware = "") {
    const label = firmware ? name + " " + firmware : name;
    return (
      <table aria-label={label}>
        <thead><tr>
          <th scope="col">{copy.packages}</th>
          <th scope="col">{copy.channel}</th>
          <th scope="col">{copy.download}</th>
        </tr></thead>
        <tbody>
          {channels.flatMap(channel => files.map(file => (
            <tr key={channel + "-" + file.arch + "-" + file.format}>
              <th scope="row">{packageName(os, file)}</th>
              <td>{copy[channel]}</td>
              <td>
                <a href={downloadHref(channel, os, file)} aria-label={copy.download + " · " + copy[channel] + " · " + label + " · " + packageName(os, file)}>{copy.download}</a>
              </td>
            </tr>
          )))}
        </tbody>
      </table>
    );
  }

  function openwrtTables(platform) {
    // Keep in sync with scripts/ci/openwrt_targets.py.
    const common = [
      "x86_64", "aarch64_generic", "aarch64_cortex-a53", "aarch64_cortex-a72", "aarch64_cortex-a76",
      "arm_cortex-a5_vfpv4", "arm_cortex-a7_neon-vfpv4", "arm_cortex-a8_vfpv3",
      "arm_cortex-a9", "arm_cortex-a9_neon", "arm_cortex-a9_vfpv3-d16", "arm_cortex-a15_neon-vfpv4",
      "i386_pentium4", "loongarch64_generic", "mips64_octeonplus", "mips_24kc", "mips_mips32",
      "mipsel_24kc", "mipsel_24kc_24kf", "mipsel_74kc", "mipsel_mips32",
    ];
    return ["24.10", "25.12", "SNAPSHOT"].map(firmware => {
      const arches = firmware === "24.10" ? [...common, "mips_4kec", "riscv64_riscv64"] : [...common, "riscv64_generic"];
      const files = arches.map(arch => ({ arch, firmware, format: "tar.gz" }));
      return (
        <div key={firmware}>
          <h3 id={"wrt-" + firmware}>{firmware}</h3>
          {packageTable(platform, files, firmware)}
        </div>
      );
    });
  }

  return (
    <div className="yb-catalog">
      {sections.map(section => {
        const os = section?.props?.["data-platform"];
        const platform = platforms.find(p => p.os === os);
        if (!platform) return null;
        return (
          <section key={os}>
            {section.props.children}
            <p>{copy[os]} {os === "openwrt" && <a href={openwrtGuide}>{copy.guide}</a>}</p>
            {platform.href && <a href={platform.href} target="_blank" rel="noopener noreferrer">{copy.openWeb}</a>}
            {os === "openwrt" ? openwrtTables(platform) : packageTable(platform, platform.files)}
          </section>
        );
      })}
    </div>
  );
};
