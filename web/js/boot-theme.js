(function () {
  try {
    var prefs = JSON.parse(localStorage.getItem("jotxt.preferences") || "{}");
    var theme = prefs.theme || "system";
    var resolved = theme === "system"
      ? (window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light")
      : theme;
    var root = document.documentElement;
    root.dataset.theme = resolved;
    root.dataset.tone = prefs.tone === "cool" || prefs.tone === "gray" ? prefs.tone : "warm";
    root.dataset.density = prefs.density || "comfortable";
    root.dataset.text = prefs.text || "default";
    root.dataset.motion = prefs.reduceMotion ? "reduced" : "full";

    var locale = prefs.locale;
    if (!locale) {
      var nav = String((navigator.languages && navigator.languages[0]) || navigator.language || "en").toLowerCase();
      locale = nav.indexOf("zh") === 0
        ? (/hant|tw|hk|mo/.test(nav) ? "zh-TW" : "zh-CN")
        : (nav.indexOf("ja") === 0 ? "ja" : nav.indexOf("ko") === 0 ? "ko" : "en");
    }
    var langs = { en: "en", "zh-CN": "zh-Hans", "zh-TW": "zh-Hant", ja: "ja", ko: "ko" };
    root.lang = langs[locale] || "en";
  } catch (err) {}
})();
