/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
import { HomeIcon } from "/snippets/HomeIcon.jsx";

export const HomeSearch = ({ base, labels, onClose }) => {
  const dialog = useRef(null);
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState(0);
  const [entries, setEntries] = useState([]);

  useEffect(() => {
    // Reuse the current locale's titles, including links added to the guides later.
    const links = new Map();
    for (const link of document.querySelectorAll("#sidebar-content a[href]")) {
      const href = link.getAttribute("href");
      if (href.startsWith(base + "/") && href !== base + "/") {
        links.set(href, link.textContent.trim());
      }
    }
    // Mintlify doesn't render the children of the collapsed syntax group.
    for (const [slug, title] of [["yaml", "YAML"], ["js-override", "JavaScript"]]) {
      const root = base + "/override/" + slug;
      links.set(root, title);
      links.set(root + "/examples", title + " · " + labels.examples);
    }
    links.set(base + "/override/yaml/fields", "YAML · " + labels.fields);
    links.set(base + "/override/yaml/lists", "YAML · " + labels.lists);
    links.set(base + "/override/js-override/api", "JavaScript API");
    setEntries(Array.from(links, ([href, title]) => ({ href, title })));
    dialog.current.showModal();
  }, [base]);

  const terms = query.toLowerCase().trim().split(/\s+/);
  const results = entries.filter(({ href, title }) =>
    terms.every(term => (title + " " + href).toLowerCase().includes(term))
  );

  function navigate(event) {
    if (event.nativeEvent.isComposing) return;
    if (event.key === "Escape") {
      event.preventDefault();
      dialog.current.close();
      return;
    }
    if (!results.length) return;
    if (event.key === "Enter") {
      event.preventDefault();
      document.getElementById("result-" + selected).click();
    } else if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      const delta = event.key === "ArrowDown" ? 1 : -1;
      const next = (selected + delta + results.length) % results.length;
      setSelected(next);
      document.getElementById("result-" + next).scrollIntoView({ block: "nearest" });
    }
  }

  return (
    <dialog className="search-dialog" ref={dialog} onClose={onClose} aria-label={labels.search}
      onClick={e => { if (e.target === e.currentTarget) dialog.current.close(); }}>
      <div className="search-dialog__panel">
        <div className="search-dialog__field">
          <HomeIcon name="search" size={16} />
          <input type="search" role="combobox" aria-controls="search-results" aria-expanded="true"
            aria-activedescendant={results.length ? "result-" + selected : undefined}
            autoComplete="off" placeholder={labels.search} aria-label={labels.search} value={query}
            onChange={e => { setQuery(e.target.value); setSelected(0); }} onKeyDown={navigate} />
        </div>
        <div className="search-dialog__results" id="search-results" role="listbox">
          {results.length === 0 && <p className="search-dialog__empty">{labels.empty}</p>}
          {results.map(({ href, title }, i) => (
            <a href={href} key={href} id={"result-" + i} role="option" tabIndex={-1}
              aria-selected={selected === i} className="search-dialog__item"
              onPointerMove={() => setSelected(i)} onClick={() => dialog.current.close()}>
              <HomeIcon name="file" size={16} />
              <span className="search-dialog__item-title">{title}</span>
            </a>
          ))}
        </div>
      </div>
    </dialog>
  );
};
