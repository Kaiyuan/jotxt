import { createApp } from "vue";
import App from "./App.js";
import { t } from "./lib/i18n.js";

const bootLabel = document.querySelector("#app .boot span");
if (bootLabel) bootLabel.textContent = t("brand.tagline");

createApp(App).mount("#app");
