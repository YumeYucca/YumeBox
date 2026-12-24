export const GuideChoice = ({ label, options, value, onChange }) => (
  <label className="demo-row demo-choice">
    <span>{label}</span>
    <span className="demo-value" aria-hidden="true">
      {options[value]}
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none"
        stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="m7 9 5-5 5 5m-10 6 5 5 5-5" />
      </svg>
    </span>
    <select value={value} onChange={(event) => onChange(event.target.value)}>
      {Object.entries(options).map(([id, text]) => (
        <option key={id} value={id} disabled={id === ""}>{text}</option>
      ))}
    </select>
  </label>
);
