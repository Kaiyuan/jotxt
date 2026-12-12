(function () {
  "use strict";

  // Public pages use their own preference first, then the signed-in app's theme
  // when the visitor is also the owner, then the operating system preference.
  var STORAGE_KEY = "jotxt.public.theme";
  var root = document.documentElement;
  var media = window.matchMedia ? window.matchMedia("(prefers-color-scheme: dark)") : null;

  function read(key) {
    try {
      return localStorage.getItem(key);
    } catch (error) {
      return null;
    }
  }

  function storedTheme() {
    var value = read(STORAGE_KEY);
    return value === "dark" || value === "light" ? value : "";
  }

  function appTheme() {
    try {
      var prefs = JSON.parse(localStorage.getItem("jotxt.preferences") || "{}");
      return prefs.theme === "dark" || prefs.theme === "light" ? prefs.theme : "";
    } catch (error) {
      return "";
    }
  }

  function apply(theme) {
    root.dataset.theme = theme;
    root.style.colorScheme = theme;
    var button = document.querySelector("[data-theme-toggle]");
    if (!button) return;
    // The label describes the next action, not the current theme.
    var label = theme === "dark" ? button.dataset.labelLight : button.dataset.labelDark;
    if (label) {
      button.setAttribute("aria-label", label);
      button.setAttribute("title", label);
    }
  }

  apply(storedTheme() || appTheme() || (media && media.matches ? "dark" : "light"));

  if (media && media.addEventListener) {
    media.addEventListener("change", function (event) {
      if (!storedTheme() && !appTheme()) apply(event.matches ? "dark" : "light");
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    apply(root.dataset.theme === "dark" ? "dark" : "light");

    var button = document.querySelector("[data-theme-toggle]");
    if (button) {
      button.addEventListener("click", function () {
        var next = root.dataset.theme === "dark" ? "light" : "dark";
        try {
          localStorage.setItem(STORAGE_KEY, next);
        } catch (error) {
          /* storage can be unavailable in private modes */
        }
        apply(next);
      });
    }

    var select = document.getElementById("publicLang");
    if (select) {
      select.addEventListener("change", function () {
        var url = new URL(window.location.href);
        url.searchParams.set("lang", select.value);
        window.location.assign(url.toString());
      });
    }
  });
})();
