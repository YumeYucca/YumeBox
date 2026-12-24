import { GuideChoice } from "/snippets/GuideChoice.jsx";
import { GuideSwitch } from "/snippets/GuideSwitch.jsx";

export const ControllerExample = ({ title, host, port, secret, protocol, toggle, local, remote }) => {
  const [scheme, setScheme] = useState("http");
  const [enabled, setEnabled] = useState(false);

  return (
    <div className="yb-demo not-prose" role="group" aria-label={title}>
      <div className="demo-title">{title}</div>
      <div className="demo-panel">
        <label className="demo-row">{host}<input disabled value="192.168.1.1" /></label>
        <label className="demo-row">{port}<input disabled value="9090" /></label>
        <label className="demo-row">{secret}<input disabled value="••••••••" autoComplete="off" /></label>
      </div>
      <div className="demo-panel demo-field">
        <GuideChoice label={protocol} options={{ http: "HTTP", https: "HTTPS" }}
          value={scheme} onChange={setScheme} />
        <GuideSwitch label={toggle} checked={enabled} onChange={setEnabled} />
      </div>
      <div className="demo-result" role="status">
        <code>{scheme}://192.168.1.1:9090</code>
        <div>{enabled ? remote : local}</div>
      </div>
    </div>
  );
};
