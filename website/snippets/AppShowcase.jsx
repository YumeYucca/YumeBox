/* Adapted from egoist/kero (MIT), Copyright (c) 2026 EGOIST. See website/LICENSE.kero. */
export const AppShowcase = ({ desktopAlt, mobileAlt }) => {
  const [density, setDensity] = useState(1);

  useEffect(() => {
    // Limit the window to its source pixels even at fractional display scaling.
    const sync = () => setDensity(Math.max(1, window.devicePixelRatio));
    sync();
    window.addEventListener("resize", sync);
    return () => window.removeEventListener("resize", sync);
  }, []);

  return (
    <section className="wrapper showcase" style={{ "--density": density }}>
      <div className="stage">
        <div className="glass">
          <div className="stage__frame">
            <img className="app-screen app-screen--desktop" src="/images/showcase/home-window.png"
              alt={desktopAlt} width="1040" height="650" loading="lazy" />
            <img className="app-screen" src="/images/showcase/android.jpg"
              alt={mobileAlt} width="863" height="1920" loading="lazy" />
          </div>
        </div>
      </div>
    </section>
  );
};
