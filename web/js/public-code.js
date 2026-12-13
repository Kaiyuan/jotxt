import { highlightCode } from "./lib/highlight.js";

function highlightPublicCode() {
  document.querySelectorAll("pre.pub-code > code[data-lang]").forEach((code) => {
    if (code.dataset.highlighted === "1") return;
    code.innerHTML = highlightCode(code.textContent || "", code.dataset.lang);
    code.dataset.highlighted = "1";
  });
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", highlightPublicCode);
} else {
  highlightPublicCode();
}
