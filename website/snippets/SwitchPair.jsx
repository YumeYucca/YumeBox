import { GuideSwitch } from "/snippets/GuideSwitch.jsx";

export const SwitchPair = ({ title, first, second, neither, firstOnly, secondOnly, both }) => {
  const [firstOn, setFirstOn] = useState(first.on);
  const [secondOn, setSecondOn] = useState(second.on);

  return (
    <div className="yb-demo not-prose" role="group" aria-label={title}>
      <div className="demo-title">{title}</div>
      <div className="demo-panel">
        <GuideSwitch label={first.label} checked={firstOn} onChange={setFirstOn} />
        <GuideSwitch label={second.label} checked={secondOn} onChange={setSecondOn} />
      </div>
      <div className="demo-result" role="status">
        {firstOn ? (secondOn ? both : firstOnly) : (secondOn ? secondOnly : neither)}
      </div>
    </div>
  );
};
