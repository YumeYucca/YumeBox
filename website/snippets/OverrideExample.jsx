import { GuideChoice } from "/snippets/GuideChoice.jsx";

export const OverrideExample = ({ title, add, choose, rule, empty, pending, applied }) => {
  const [state, setState] = useState("empty");
  const enabled = state === "applied";

  return (
    <div className="yb-demo not-prose" role="group" aria-label={title}>
      <div className="demo-title">{title}</div>
      <div className="demo-panel">
        <GuideChoice label={add} options={{ "": choose, direct: rule }} value=""
          onChange={() => setState(state === "empty" ? "pending" : "empty")} />
        {state !== "empty" && (
          <button type="button" className="demo-row" role="checkbox" aria-checked={enabled}
            onClick={() => setState(enabled ? "pending" : "applied")}>
            {rule}
            <span className="demo-check" aria-hidden="true">{enabled && "✓"}</span>
          </button>
        )}
      </div>
      <div className="demo-result" role="status">
        {state === "empty" ? empty : enabled ? applied : pending}
      </div>
      <pre className="demo-yaml"><code>{"rules:\n"}{enabled && (
        <span>{"  - DOMAIN-SUFFIX,baidu.com,DIRECT\n  - DOMAIN-SUFFIX,tencent.com,DIRECT\n"}</span>
      )}{"  - MATCH,PROXY"}</code></pre>
    </div>
  );
};
