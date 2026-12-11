import { createApp } from "vue";
import App from "./App.js";
import { t } from "./lib/i18n.js";

const bootLabel = document.querySelector("#app .boot span");
if (bootLabel) bootLabel.textContent = t("brand.tagline");

if ("serviceWorker" in navigator) {
  window.addEventListener("load", () => {
    navigator.serviceWorker.register("/sw.js").catch(() => {
      /* PWA support is optional; the app remains fully usable without it */
    });
  });
}

createApp(App).mount("#app");
