import { GuideChoice } from "/snippets/GuideChoice.jsx";

export const WifiExample = ({ title, name, connected, disconnected, start, stop, keep, mobile, on, off }) => {
  const [home, setHome] = useState("stop");
  const [away, setAway] = useState("keep");
  const after = away === "keep" ? home : away;

  return (
    <div className="yb-demo not-prose" role="group" aria-label={title}>
      <div className="demo-title">{title}</div>
      <div className="demo-panel">
        <label className="demo-row">{name}<input disabled value="Home" /></label>
        <GuideChoice label={connected} options={{ start, stop }} value={home} onChange={setHome} />
      </div>
      <div className="demo-panel demo-field">
        <GuideChoice label={disconnected} options={{ keep, start, stop }} value={away} onChange={setAway} />
      </div>
      <div className="demo-result" role="status" aria-atomic="true">
        <div className="demo-route">
          <span>Home</span>
          <span aria-hidden="true">→</span>
          <span>{home === "start" ? on : off}</span>
        </div>
        <div className="demo-route">
          <span>{mobile}</span>
          <span aria-hidden="true">→</span>
          <span>{after === "start" ? on : off}</span>
        </div>
      </div>
    </div>
  );
};
