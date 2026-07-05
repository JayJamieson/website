(() => {
  "use strict";

  /* ---- theme toggle ---------------------------------------------------- *
   * The no-flash <head> script has already set data-theme before paint.
   * Here we only reflect it in the button and persist explicit choices. */
  const root = document.documentElement;
  const btn = document.getElementById("themeBtn");
  const icon = document.getElementById("themeIcon");
  const txt = document.getElementById("themeTxt");

  function paint(t) {
    if (icon) icon.textContent = t === "dark" ? "◐" : "◑";
    if (txt) txt.textContent = t;
  }
  function setTheme(t, persist) {
    root.setAttribute("data-theme", t);
    paint(t);
    if (persist) { try { localStorage.setItem("theme", t); } catch (e) { /* private mode */ } }
  }
  paint(root.getAttribute("data-theme") || "dark");
  if (btn) {
    btn.addEventListener("click", () => {
      setTheme(root.getAttribute("data-theme") === "dark" ? "light" : "dark", true);
    });
  }

  /* ---- ruler scroll-spy ------------------------------------------------ *
   * Anchor links do the scrolling (native, + scroll-behavior:smooth).
   * We only own the active state: highlight the ruler entry whose target
   * section is currently in the reading band. */
  const links = Array.from(document.querySelectorAll(".ruler a.rl"));
  if (links.length && "IntersectionObserver" in window) {
    const map = links
      .map((a) => {
        const id = decodeURIComponent((a.getAttribute("href") || "").slice(1));
        return { a, sec: id ? document.getElementById(id) : null };
      })
      .filter((x) => x.sec);

    if (map.length) {
      const io = new IntersectionObserver(
        (entries) => {
          entries.forEach((en) => {
            if (en.isIntersecting) {
              const hit = map.find((x) => x.sec === en.target);
              if (hit) map.forEach((x) => x.a.classList.toggle("on", x === hit));
            }
          });
        },
        { rootMargin: "-20% 0px -70% 0px" }
      );
      map.forEach((x) => io.observe(x.sec));
    }
  }
})();
