export const ProfileCard = ({ title, enable, disable, current, inactive, hint, done }) => {
  const [active, setActive] = useState(false);
  const [open, setOpen] = useState(false);
  const card = useRef(null);

  return (
    <div className="yb-demo not-prose" role="group" aria-label={title}
      onKeyDown={(event) => {
        if (event.key === "Escape" && open) {
          setOpen(false);
          card.current.focus();
        }
      }}>
      <div className="demo-title">{title}</div>
      <div className="demo-panel">
        <button type="button" className="demo-row" ref={card} aria-expanded={open}
          aria-label={active ? "Yume · " + current : "Yume · " + inactive}
          onClick={() => setOpen(!open)}>
          <strong>Yume</strong>
          <svg width="23" height="23" viewBox="0 0 24 24" strokeWidth="2" fill="none"
            stroke={active ? "var(--accent)" : "var(--muted)"} aria-hidden="true">
            <circle cx="12" cy="12" r="9.5" strokeDasharray={active ? undefined : "3 3"} />
            {active && <path d="m8 12 3 3 5-6" strokeLinecap="round" strokeLinejoin="round" />}
          </svg>
        </button>
        {open && (
          <button type="button" className="demo-row demo-action" onClick={() => {
            setActive(!active);
            setOpen(false);
            card.current.focus();
          }}>
            {active ? disable : enable}
          </button>
        )}
      </div>
      <div className="demo-result" role="status">{active ? done : hint}</div>
    </div>
  );
};
