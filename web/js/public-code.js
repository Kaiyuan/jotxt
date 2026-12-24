import { highlightCode } from "./lib/highlight.js";
import { copyText } from "./lib/clipboard.js";

const COPY_RESET_MS = 1600;

function setupCopyButton(code) {
  const block = code.closest(".pub-code-block");
  const button = block && block.querySelector("[data-copy-code]");
  if (!button || button.dataset.copyReady === "1") return;
  button.dataset.copyReady = "1";
  button.hidden = false;

  const label = button.querySelector("[data-copy-label]");
  const idleLabel = label ? label.textContent : "";
  const copiedLabel = button.dataset.copiedLabel || idleLabel;
  const failedLabel = button.dataset.copyFailedLabel || idleLabel;
  let resetTimer = 0;

  button.addEventListener("click", async () => {
    const ok = await copyText(code.textContent || "");
    const nextLabel = ok ? copiedLabel : failedLabel;
    button.classList.toggle("is-copied", ok);
    button.classList.toggle("is-failed", !ok);
    button.setAttribute("aria-label", nextLabel);
    if (label) label.textContent = nextLabel;
    if (resetTimer) window.clearTimeout(resetTimer);
    resetTimer = window.setTimeout(() => {
      resetTimer = 0;
      button.classList.remove("is-copied", "is-failed");
      button.setAttribute("aria-label", idleLabel);
      if (label) label.textContent = idleLabel;
    }, COPY_RESET_MS);
  });
}

function highlightPublicCode() {
  document.querySelectorAll("pre.pub-code > code[data-lang]").forEach((code) => {
    if (code.dataset.highlighted !== "1") {
      code.innerHTML = highlightCode(code.textContent || "", code.dataset.lang);
      code.dataset.highlighted = "1";
    }
    setupCopyButton(code);
  });
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", highlightPublicCode);
} else {
  highlightPublicCode();
}
