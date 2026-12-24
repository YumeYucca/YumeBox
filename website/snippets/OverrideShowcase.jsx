/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
export const OverrideShowcase = ({ title, notes }) => {
  const [index, setIndex] = useState(0);
  const tabs = [
    {
      name: "rules", file: "direct.yaml",
      lines: ["rules-start:", "  - DOMAIN-SUFFIX,baidu.com,DIRECT", "  - DOMAIN-SUFFIX,tencent.com,DIRECT"],
    },
    {
      name: "dns", file: "dns.yaml",
      lines: ["dns:", "  enable: true", "  enhanced-mode: fake-ip"],
    },
    {
      name: "mode", file: "mode.yaml",
      lines: ["mixed-port: 7890", "mode: rule"],
    },
    {
      name: "groups", file: "groups.yaml",
      lines: ["proxy-groups-end:", "  - name: Local", "    type: select", "    proxies:", "      - DIRECT"],
    },
    {
      name: "js", file: "log.js",
      lines: ["function main(profile) {", '  if (profile.mode === "rule") {', '    profile["log-level"] = "info";', "  }", "  return profile;", "}"],
    },
  ];
  const tab = tabs[index];
  const lines = [(tab.name === "js" ? "// " : "# ") + notes[index], ...tab.lines];

  function changeTab(e) {
    const keys = {
      ArrowLeft: (index + tabs.length - 1) % tabs.length,
      ArrowRight: (index + 1) % tabs.length,
      Home: 0,
      End: tabs.length - 1,
    };
    if (!Object.hasOwn(keys, e.key)) return;
    e.preventDefault();
    setIndex(keys[e.key]);
    e.currentTarget.children[keys[e.key]].focus();
  }

  return (
    <div className="cli-stage">
      <img className="section-bg" src="/images/vite/terminal-background.jpg" alt="" loading="lazy" />
      <div className="cli-window">
        <pre className="cli-window__body" key={tab.name} role="tabpanel" id="example-code" aria-labelledby={"tab-" + tab.name}>
          <span className="cli-line"><span className="t-accent">$</span> cat {tab.file}{"\n"}</span>
          {lines.map((line, i) => (
            <span className="cli-line" key={i} style={{ animationDelay: (i + 1) * 90 + "ms" }}>
              <span className={i === 0 ? "t-dim" : "t-out"}>{line}</span>{"\n"}
            </span>
          ))}
          <span className="cli-line" style={{ animationDelay: (lines.length + 1) * 90 + "ms" }}>
            <span className="t-accent">$</span> <span className="cursor" />
          </span>
        </pre>
        <div className="cli-tabs" role="tablist" aria-label={title} onKeyDown={changeTab}>
          {tabs.map((item, i) => (
            <button key={item.name} role="tab" id={"tab-" + item.name} aria-selected={i === index}
              aria-controls="example-code" tabIndex={i === index ? 0 : -1}
              className={i === index ? "is-active" : ""} onClick={() => setIndex(i)}>
              {item.name}
            </button>
          ))}
        </div>
      </div>
    </div>
  );
};
