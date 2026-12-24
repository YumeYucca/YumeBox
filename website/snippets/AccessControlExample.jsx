import { GuideSwitch } from "/snippets/GuideSwitch.jsx";
import { GuideChoice } from "/snippets/GuideChoice.jsx";

export const AccessControlExample = ({ title, toggle, modeLabel, modes, list, apps, via, bypass }) => {
  const [mode, setMode] = useState("all");
  const [selected, setSelected] = useState([true, false]);

  return (
    <div className="yb-demo not-prose" role="group" aria-label={title}>
      <div className="demo-title">{title}</div>
      <div className="demo-panel">
        <GuideSwitch label={toggle} checked={mode !== "all"}
          onChange={(on) => setMode(on ? "allow" : "all")} />
        <GuideChoice label={modeLabel} options={modes} value={mode} onChange={setMode} />
      </div>
      <div className="demo-title demo-field">{list}</div>
      <div className="demo-panel">
        {apps.map((name, index) => (
          <button key={name} type="button" role="checkbox" className="demo-row" aria-checked={selected[index]}
            onClick={() => setSelected(selected.map((checked, i) => i === index ? !checked : checked))}>
            {name}
            <span className="demo-check" aria-hidden="true">{selected[index] && "✓"}</span>
          </button>
        ))}
      </div>
      <div className="demo-result" role="status" aria-atomic="true">
        {apps.map((name, i) => {
          const usesVpn = mode === "all" || (mode === "allow" ? selected[i] : !selected[i]);
          return (
            <div key={name} className="demo-route">
              <span>{name}</span>
              <span aria-hidden="true">→</span>
              <span>{usesVpn ? via : bypass}</span>
            </div>
          );
        })}
      </div>
    </div>
  );
};
