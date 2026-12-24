export const GuideSwitch = ({ label, checked, onChange }) => (
  <button type="button" className="demo-row" role="switch"
    aria-checked={checked} onClick={() => onChange(!checked)}>
    {label}
    <span className="demo-track" aria-hidden="true" />
  </button>
);
