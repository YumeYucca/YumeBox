import { GuideChoice } from "/snippets/GuideChoice.jsx";

export const ProfileImport = ({ title, type, url, file, qr, name, keyLabel, optional, pickFile, album, scan }) => {
  const [source, setSource] = useState("url");
  const [showKey, setShowKey] = useState(false);

  return (
    <div className="yb-demo not-prose" role="group" aria-label={title}>
      <div className="demo-title">{title}</div>
      <div className="demo-panel">
        <GuideChoice label={type} options={{ url, file, qr }} value={source} onChange={setSource} />
      </div>
      {source === "qr" ? (
        <div className="demo-field">
          <div className="demo-panel demo-row">
            <svg aria-hidden="true" width="24" height="24" viewBox="0 0 24 24" fill="none"
              stroke="currentColor" strokeWidth="1.7" strokeLinecap="round">
              <path d="M3 8V5a2 2 0 0 1 2-2h3m8 0h3a2 2 0 0 1 2 2v3m0 8v3a2 2 0 0 1-2 2h-3m-8 0H5a2 2 0 0 1-2-2v-3M3 12h18" />
            </svg>
            {album}
          </div>
          <div className="demo-result" role="status">{scan}</div>
        </div>
      ) : (
        <>
          <div className="demo-field">
            <label>
              <span className="demo-label">{name}</span>
              <input disabled value="Yume" />
            </label>
            <button className="demo-key" type="button" aria-label={keyLabel} title={keyLabel}
              aria-expanded={showKey} onClick={() => setShowKey(!showKey)}>
              <svg aria-hidden="true" width="20" height="20" viewBox="0 0 24 24"
                stroke="currentColor" fill="none" strokeWidth="1.8" strokeLinejoin="round">
                <circle cx="16.5" cy="7.5" r="5.5" />
                <path d="m12.5 11.5-10 10H7v-3h3v-3h2l2.8-2.8" />
              </svg>
            </button>
          </div>
          <label className="demo-field">
            <span className="demo-label">{source === "url" ? url : file}</span>
            <input disabled value={source === "url" ? "https://example.org/sub.yaml" : pickFile} />
          </label>
          {showKey && (
            <label className="demo-field">
              <span className="demo-label">{keyLabel}</span>
              <input disabled placeholder={optional} autoComplete="off" />
            </label>
          )}
        </>
      )}
    </div>
  );
};
