// The panel's theme before the first paint, so a dark theme never flashes light. A plain
// file, not inline: the panel's CSP allows scripts from itself only. The lists are the
// ones in src/components/theme.tsx, which takes over once the app runs.
(function () {
  var dark = ["hikari-night", "amoled", "midnight", "graphite", "abyss", "ember", "plum", "moss", "terminal", "nord", "mocha", "tokyo", "dracula", "aurora", "cosmos"];
  var all = ["hikari", "matcha", "mikan", "ocean", "sakura", "forest", "latte", "snow", "dawn", "dune"].concat(dark);
  var theme = "hikari";
  var root = document.documentElement;
  try {
    var saved = localStorage.getItem("mikan-theme");
    var hue = localStorage.getItem("hikari.hue");
    if (hue && /^\d{1,3}$/.test(hue) && Number(hue) <= 359) root.style.setProperty("--hikari-hue", hue);
    if (saved === "dynamic" || saved === "dynamic-dark") {
      root.dataset.palette = "dynamic";
      theme = saved === "dynamic" ? "hikari" : "hikari-night";
    } else if (saved === "system") {
      theme = window.matchMedia && matchMedia("(prefers-color-scheme: dark)").matches ? "hikari-night" : "hikari";
    } else if (all.indexOf(saved) >= 0) {
      theme = saved;
    }
  } catch (e) {
    // Storage blocked: the default theme.
  }
  root.setAttribute("data-theme", theme);
  root.setAttribute("data-tone", dark.indexOf(theme) >= 0 ? "dark" : "light");
})();
