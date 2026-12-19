import { safeLink } from "./markdown.js";
import { selectionInside } from "./caret.js";

const TAGS = {
  bold: "strong",
  italic: "em",
  strike: "del",
  code: "code",
};

const MARKERS = {
  bold: "**",
  italic: "*",
  strike: "~~",
};

function codeMarker(text) {
  let fence = "`";
  while (String(text || "").includes(fence)) fence += "`";
  return fence;
}

function markerFor(format, text) {
  if (format === "code") return codeMarker(text);
  return MARKERS[format] || "";
}

function selectTextNode(node, start, end) {
  const sel = window.getSelection();
  if (!sel || !node) return;
  const range = document.createRange();
  range.setStart(node, start);
  range.setEnd(node, end);
  sel.removeAllRanges();
  sel.addRange(range);
}

function caretAfter(node) {
  const sel = window.getSelection();
  if (!sel) return;
  const range = document.createRange();
  range.setStartAfter(node);
  range.collapse(true);
  sel.removeAllRanges();
  sel.addRange(range);
}

/**
 * Add inline formatting around the current selection inside a block input.
 * Rich mode wraps the selection in real DOM elements. Plain-text mode inserts
 * Markdown markers and selects the inner text so typing replaces it cleanly.
 * Collapsed selections insert a localized placeholder and select it.
 */
export function applyInlineFormat(el, format, { plain = false, href = "", label = "" } = {}) {
  if (!el) return false;
  if (!TAGS[format] && format !== "link") return false;
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0 || !selectionInside(el)) return false;
  const range = sel.getRangeAt(0);
  const selected = range.toString();
  const fallback = String(label || format || "text");

  if (format === "link") {
    const safe = safeLink(href);
    if (!safe) return false;
    if (plain) {
      const text = selected || fallback;
      const source = `[${text}](${String(safe).replace(/\)/g, "%29")})`;
      range.deleteContents();
      const node = document.createTextNode(source);
      range.insertNode(node);
      selectTextNode(node, 1, 1 + text.length);
      return true;
    }
    if (range.collapsed) {
      const anchor = document.createElement("a");
      anchor.setAttribute("href", safe);
      anchor.setAttribute("target", "_blank");
      anchor.setAttribute("rel", "noopener noreferrer nofollow");
      anchor.textContent = fallback;
      range.insertNode(anchor);
      selectTextNode(anchor.firstChild, 0, fallback.length);
      return true;
    }
    const anchor = document.createElement("a");
    anchor.setAttribute("href", safe);
    anchor.setAttribute("target", "_blank");
    anchor.setAttribute("rel", "noopener noreferrer nofollow");
    anchor.appendChild(range.extractContents());
    range.insertNode(anchor);
    caretAfter(anchor);
    return true;
  }

  if (plain) {
    const text = selected || fallback;
    const marker = markerFor(format, text);
    range.deleteContents();
    const node = document.createTextNode(`${marker}${text}${marker}`);
    range.insertNode(node);
    selectTextNode(node, marker.length, marker.length + text.length);
    return true;
  }

  if (range.collapsed) {
    const wrapper = document.createElement(TAGS[format]);
    wrapper.textContent = fallback;
    range.insertNode(wrapper);
    selectTextNode(wrapper.firstChild, 0, fallback.length);
    return true;
  }

  const wrapper = document.createElement(TAGS[format]);
  wrapper.appendChild(range.extractContents());
  range.insertNode(wrapper);
  caretAfter(wrapper);
  return true;
}
