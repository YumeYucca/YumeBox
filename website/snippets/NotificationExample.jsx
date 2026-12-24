import { GuideSwitch } from "/snippets/GuideSwitch.jsx";
import { GuideChoice } from "/snippets/GuideChoice.jsx";

export const NotificationExample = ({ title, toggle, first, second, options, hidden, status, speed, session, text }) => {
  const [show, setShow] = useState(true);
  const [top, setTop] = useState("profile");
  const [bottom, setBottom] = useState("speed");
  const values = {
    profile: "Yume",
    status,
    node: "HK-01",
    speed,
    used: "12.40 GB",
    session,
    total: "180.00 GB",
    remaining: "167.60 GB",
    usage: "12.40 GB / 180.00 GB | 2027-06-30",
    expiry: "2027-06-30",
    custom: text,
    hidden: "",
  };
  const detail = show ? values[bottom] : status;

  return (
    <div className="yb-demo not-prose" role="group" aria-label={title}>
      <div className="demo-title">{title}</div>
      <div className="demo-panel demo-notice" role="status" aria-atomic="true">
        <img alt="" src="/images/brand/yumebox.png" width="32" height="32" />
        <div>
          <strong>{show ? values[top] : values.profile}</strong>
          {detail && <div>{detail}</div>}
        </div>
      </div>
      <div className="demo-panel">
        <GuideSwitch label={toggle} checked={show} onChange={setShow} />
        <GuideChoice label={first} options={options} value={top} onChange={setTop} />
        {top === "custom" && (
          <label className="demo-row">
            {options.custom}
            <input disabled value={text} />
          </label>
        )}
        <GuideChoice label={second} options={{ ...options, hidden }} value={bottom} onChange={setBottom} />
        {bottom === "custom" && (
          <label className="demo-row">
            {options.custom}
            <input disabled value={text} />
          </label>
        )}
      </div>
    </div>
  );
};
