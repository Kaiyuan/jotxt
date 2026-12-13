/*
 * Clipboard import helpers for the editor.
 *
 * Copying an article usually puts both text/html and text/plain on the
 * clipboard. The HTML side carries headings, paragraphs, lists, tables and
 * media, so it produces a far better block structure than a single text block.
 * Plain text falls back to a paragraph detector that understands sentence ends
 * and common bullet characters.
 */

import { htmlToMarkdown, parseMarkdownBlocks } from "./markdown.js";

const MAX_BLOCKS = 500;
const MAX_TEXT = 8000;
const MAX_HTML = 2_000_000;
const MAX_TABLE_ROWS = 100;
const MAX_CELL_TEXT = 500;

const DROP_TAGS = new Set([
  "script", "style", "noscript", "template", "svg", "canvas", "iframe",
  "object", "embed", "form", "button", "input", "select", "textarea",
  "link", "meta", "title", "head",
]);

const BLOCK_TAGS = new Set([
  "address", "article", "aside", "blockquote", "body", "center", "dd",
  "details", "dialog", "div", "dl", "dt", "fieldset", "figcaption",
  "figure", "footer", "h1", "h2", "h3", "h4", "h5", "h6", "header",
  "hgroup", "hr", "li", "main", "nav", "ol", "p", "pre", "section",
  "summary", "table", "tbody", "td", "tfoot", "th", "thead", "tr", "ul",
  "video", "img",
]);

const BLOCK_SELECTOR = Array.from(BLOCK_TAGS).filter((tag) => tag !== "body").join(",");

const SENTENCE_END = /[.!?\u3002\uff01\uff1f\u2026](?:["'\u201d\u2019)\]]+)?$/;
const TITLE_END = /[.!?\u3002\uff01\uff1f\u2026:;\uff1a\uff1b,\uff0c]$/;
const BULLET_PREFIX = /^[\u2022\u00b7\u25aa\u25e6\u2023\u25cf\u25cb\u25c6\u25c7\u2013\u2014]\s+/;
const TABLE_SEPARATOR = /^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?\s*$/;

function cleanText(value) {
  return String(value == null ? "" : value)
    .replace(/\u00a0/g, " ")
    .replace(/[\u200b\ufeff]/g, "")
    .replace(/[ \t]+\n/g, "\n")
    .replace(/\n{3,}/g, "\n\n")
    .replace(/[ \t]{2,}/g, " ")
    .trim();
}

function cleanLine(value) {
  return String(value == null ? "" : value)
    .replace(/\u00a0/g, " ")
    .replace(/[\u200b\ufeff]/g, "")
    .replace(BULLET_PREFIX, "- ")
    .replace(/[ \t]+$/, "");
}

function makePush(blocks) {
  return function push(block) {
    if (!block || blocks.length >= MAX_BLOCKS) return;
    const type = block.type || "text";
    const item = {
      type,
      text: "",
      checked: Boolean(block.checked),
      props: block.props && typeof block.props === "object" ? block.props : {},
    };
    if (type === "code") {
      item.text = String(block.text || "")
        .replace(/\r\n?/g, "\n")
        .replace(/\n{3,}/g, "\n\n")
        .replace(/^\n+|\n+$/g, "")
        .slice(0, MAX_TEXT);
    } else if (type !== "divider") {
      item.text = cleanText(block.text).slice(0, MAX_TEXT);
    }
    if (type !== "divider" && type !== "image" && type !== "video" && !item.text) return;
    blocks.push(item);
  };
}

function isHidden(el) {
  if (!el || el.nodeType !== 1) return false;
  if (el.hasAttribute("hidden")) return true;
  if ((el.getAttribute("aria-hidden") || "").toLowerCase() === "true") return true;
  const style = el.getAttribute("style") || "";
  if (/display\s*:\s*none|visibility\s*:\s*hidden/i.test(style)) return true;
  const className = typeof el.className === "string" ? el.className : "";
  return /(^|\s)(sr-only|visually-hidden|screen-reader-text)(\s|$)/i.test(className);
}

function isDropped(el) {
  if (!el || el.nodeType !== 1) return true;
  if (DROP_TAGS.has(el.tagName.toLowerCase())) return true;
  return isHidden(el);
}

function isBlockTag(tag) {
  return BLOCK_TAGS.has(tag);
}

function hasBlockDescendant(el) {
  try {
    return Boolean(el.querySelector(BLOCK_SELECTOR));
  } catch (error) {
    return false;
  }
}

function absoluteMedia(value) {
  const raw = String(value || "").trim();
  if (!raw) return "";
  if (/^data:/i.test(raw) || /^blob:/i.test(raw) || /^javascript:/i.test(raw)) return "";
  if (raw.startsWith("/media/") || raw.startsWith("/assets/")) return raw;
  if (raw.startsWith("//")) return "https:" + raw;
  if (/^https?:\/\//i.test(raw)) return raw;
  return "";
}

function mediaBlock(node) {
  const tag = node.tagName.toLowerCase();
  if (tag === "img") {
    const srcset = node.getAttribute("srcset") || node.getAttribute("data-srcset") || "";
    const fromSet = srcset.split(",")[0]?.trim().split(/\s+/)[0] || "";
    const candidates = [
      node.getAttribute("src"),
      node.getAttribute("data-src"),
      node.getAttribute("data-original"),
      fromSet,
    ];
    let src = "";
    for (const candidate of candidates) {
      src = absoluteMedia(candidate);
      if (src) break;
    }
    if (!src) return null;
    return {
      type: "image",
      text: "",
      props: { src, alt: cleanText(node.getAttribute("alt") || "") },
    };
  }
  if (tag === "video") {
    const source = node.querySelector("source[src]");
    const src = absoluteMedia(node.getAttribute("src") || (source && source.getAttribute("src")) || "");
    if (!src) return null;
    const poster = absoluteMedia(node.getAttribute("poster") || "");
    const props = { src };
    if (poster) props.poster = poster;
    return { type: "video", text: "", props };
  }
  return null;
}

function walkContainer(node, push) {
  let inline = [];
  const flush = () => {
    if (!inline.length) return;
    const wrapper = node.ownerDocument.createElement("div");
    for (const child of inline) wrapper.appendChild(child.cloneNode(true));
    inline = [];
    emitInline(wrapper, push);
  };

  for (const child of Array.from(node.childNodes)) {
    if (child.nodeType === 3) {
      if ((child.nodeValue || "").trim() || inline.length) inline.push(child);
      continue;
    }
    if (child.nodeType !== 1 || isDropped(child)) continue;
    const tag = child.tagName.toLowerCase();
    if (isBlockTag(tag) || hasBlockDescendant(child)) {
      flush();
      handleBlock(child, push);
    } else {
      inline.push(child);
    }
  }
  flush();
}

function emitInline(el, push) {
  const doc = el.ownerDocument;
  const clone = el.cloneNode(true);
  const media = [];

  for (const node of Array.from(clone.querySelectorAll("img,video"))) {
    const item = mediaBlock(node);
    if (!item) {
      node.remove();
      continue;
    }
    let target = node;
    const anchor = node.closest("a");
    if (anchor && anchor.querySelectorAll("img,video").length === 1 && !(anchor.textContent || "").trim()) {
      target = anchor;
    } else if (anchor && anchor.querySelector("img,video")) {
      // Unwrap mixed text/media links so the marker never lands inside the
      // link syntax, which would leave a dangling "] (url)" in the text block.
      const parent = anchor.parentNode;
      while (anchor.firstChild) parent.insertBefore(anchor.firstChild, anchor);
      anchor.remove();
    }
    const picture = target.closest("picture");
    if (picture && picture.querySelectorAll("img,video").length === 1 && !(picture.textContent || "").trim()) {
      target = picture;
    }
    media.push(item);
    target.replaceWith(doc.createTextNode(`\u0001MEDIA${media.length - 1}\u0001`));
  }

  const source = htmlToMarkdown(clone);
  const parts = source.split(/\u0001MEDIA(\d+)\u0001/g);
  for (let i = 0; i < parts.length; i += 1) {
    if (i % 2 === 1) {
      const item = media[Number(parts[i])];
      if (item) push(Object.assign({}, item, { props: Object.assign({}, item.props) }));
      continue;
    }
    // A blank line means the source had separate paragraphs, even if it used
    // <br><br> instead of <p> elements.
    for (const piece of String(parts[i] || "").split(/\n\s*\n/)) {
      const text = cleanText(piece);
      if (text) push({ type: "text", text });
    }
  }
}

function headingText(el) {
  const clone = el.cloneNode(true);
  for (const node of Array.from(clone.querySelectorAll("img,video"))) node.remove();
  return htmlToMarkdown(clone).replace(/\s*\n+\s*/g, " ").trim();
}

function emitHeading(el, push) {
  const level = Number(el.tagName.slice(1)) || 1;
  const text = headingText(el);
  if (!text) return;
  push({ type: level <= 1 ? "heading1" : level === 2 ? "heading2" : "heading3", text });
}

function emitList(list, push) {
  const ordered = list.tagName.toLowerCase() === "ol";
  for (const item of Array.from(list.children)) {
    if (item.tagName.toLowerCase() !== "li" || isHidden(item)) continue;
    const clone = item.cloneNode(true);
    const checkbox = clone.querySelector('input[type="checkbox"]');
    const isTask = Boolean(checkbox);
    const checked = Boolean(
      checkbox && (checkbox.hasAttribute("checked") || (checkbox.getAttribute("aria-checked") || "") === "true")
    );
    if (checkbox) checkbox.remove();
    clone.querySelectorAll("ul,ol").forEach((nested) => nested.remove());
    const text = htmlToMarkdown(clone).replace(/\s*\n+\s*/g, " ").trim();
    if (text) {
      push({
        type: isTask ? "todo" : ordered ? "numbered" : "bullet",
        text,
        checked: isTask && checked,
      });
    }
    for (const nested of Array.from(item.querySelectorAll("ul,ol"))) {
      if (nested.closest("li") === item) emitList(nested, push);
    }
  }
}

function cellMarkdown(cell) {
  const value = htmlToMarkdown(cell).replace(/\s*\n+\s*/g, " ").trim();
  return value.replace(/\|/g, "\\|").slice(0, MAX_CELL_TEXT);
}

function emitTable(table, push) {
  const rows = Array.from(table.rows || []).slice(0, MAX_TABLE_ROWS);
  const columns = rows.reduce((max, row) => Math.max(max, row.cells.length), 0);
  if (rows.length < 2 || columns < 2) {
    // Layout tables are common wrappers; walk their content instead.
    walkContainer(table, push);
    return;
  }
  const grid = rows.map((row) => {
    const cells = [];
    for (let i = 0; i < columns; i += 1) {
      const cell = row.cells[i];
      cells.push(cell ? cellMarkdown(cell) : "");
    }
    return cells;
  });
  const line = (cells) => "| " + cells.join(" | ") + " |";
  const lines = [line(grid[0]), line(grid[0].map(() => "---"))];
  for (const row of grid.slice(1)) lines.push(line(row));
  push({ type: "table", text: lines.join("\n") });
}

function emitFigure(figure, push) {
  const captionEl = figure.querySelector("figcaption");
  const caption = captionEl ? cleanText(htmlToMarkdown(captionEl)) : "";
  const media = Array.from(figure.querySelectorAll("img,video"));
  let added = 0;
  for (const node of media) {
    const item = mediaBlock(node);
    if (!item) continue;
    if (added === 0 && caption) item.text = caption;
    push(item);
    added += 1;
  }
  if (!added) walkContainer(figure, push);
}

function handleBlock(el, push) {
  const tag = el.tagName.toLowerCase();
  if (tag === "h1" || tag === "h2" || tag === "h3" || tag === "h4" || tag === "h5" || tag === "h6") {
    emitHeading(el, push);
    return;
  }
  if (tag === "p") {
    emitInline(el, push);
    return;
  }
  if (tag === "ul" || tag === "ol") {
    emitList(el, push);
    return;
  }
  if (tag === "blockquote") {
    const text = cleanText(htmlToMarkdown(el));
    if (text) push({ type: "quote", text });
    return;
  }
  if (tag === "pre") {
    const codeEl = el.querySelector("code") || el;
    const text = String(codeEl.textContent || "");
    if (!text.trim()) return;
    const classes = `${codeEl.className || ""} ${el.className || ""}`;
    const match = /(?:language|lang)-([a-z0-9+#._-]+)/i.exec(classes);
    push({ type: "code", text, props: match ? { language: match[1].toLowerCase() } : {} });
    return;
  }
  if (tag === "hr") {
    push({ type: "divider" });
    return;
  }
  if (tag === "table") {
    emitTable(el, push);
    return;
  }
  if (tag === "figure") {
    emitFigure(el, push);
    return;
  }
  if (tag === "img" || tag === "video") {
    const item = mediaBlock(el);
    if (item) push(item);
    return;
  }
  walkContainer(el, push);
}

function chooseRoot(body) {
  const total = (body.textContent || "").replace(/\s+/g, "").length;
  if (total < 400) return body;
  let best = null;
  let bestLength = 0;
  for (const el of Array.from(body.querySelectorAll("article, main, [role='main'], [itemprop='articleBody']"))) {
    if (isHidden(el)) continue;
    const length = (el.textContent || "").replace(/\s+/g, "").length;
    if (length > bestLength) {
      best = el;
      bestLength = length;
    }
  }
  if (best && bestLength >= 200 && bestLength >= total * 0.5) return best;
  return body;
}

/** Convert clipboard HTML into editor block descriptors. */
export function parseHtmlBlocks(html) {
  const source = String(html || "").slice(0, MAX_HTML);
  if (!source.trim() || typeof DOMParser === "undefined") return [];
  let doc;
  try {
    doc = new DOMParser().parseFromString(source, "text/html");
  } catch (error) {
    return [];
  }
  if (!doc || !doc.body) return [];
  const blocks = [];
  walkContainer(chooseRoot(doc.body), makePush(blocks));
  return blocks;
}

function isStructuralLine(line) {
  return /^#{1,6}\s+/.test(line) ||
    /^(`{3,}|~{3,})/.test(line) ||
    /^>\s?/.test(line) ||
    /^[-*+]\s+/.test(line) ||
    /^\d+[.)]\s+/.test(line);
}

function hasMarkdownStructure(lines) {
  for (const line of lines) {
    if (/^\s*(`{3,}|~{3,})/.test(line)) return true;
    if (/\|/.test(line) && TABLE_SEPARATOR.test(line)) return true;
  }
  return false;
}

function isTitleLine(line) {
  return line.length > 0 && line.length <= 100 &&
    !TITLE_END.test(line) && !isStructuralLine(line);
}

function splitSoftWrappedLines(lines) {
  const chunks = [];
  let paragraph = "";
  let previous = "";
  const flush = () => {
    if (!paragraph) return;
    chunks.push({ kind: "paragraph", text: paragraph });
    paragraph = "";
    previous = "";
  };

  for (const raw of lines) {
    const line = raw.trim();
    if (!line) {
      flush();
      continue;
    }
    if (isStructuralLine(line)) {
      flush();
      chunks.push({ kind: "line", text: line });
      continue;
    }
    if (!paragraph) {
      paragraph = line;
      previous = line;
      continue;
    }
    if (SENTENCE_END.test(previous)) flush();
    if (!paragraph) {
      paragraph = line;
    } else {
      paragraph += " " + line;
    }
    previous = line;
  }
  flush();

  let out = "";
  for (const chunk of chunks) {
    out += chunk.kind === "line" ? chunk.text + "\n" : "\n" + chunk.text + "\n";
  }
  return out.replace(/\n{3,}/g, "\n\n").trim();
}

function promoteTitle(lines) {
  const first = lines.findIndex((line) => line.trim());
  if (first < 0) return lines;
  const line = lines[first].trim();
  const nonEmpty = lines.filter((candidate) => candidate.trim()).length;
  let next = first + 1;
  while (next < lines.length && !lines[next].trim()) next += 1;
  const separated = next === lines.length || next > first + 1;
  if (separated && nonEmpty >= 3 && isTitleLine(line)) lines[first] = "# " + line;
  return lines;
}

/** Convert plain clipboard text into block descriptors. */
export function parsePlainTextBlocks(text) {
  const source = String(text || "").replace(/\r\n?/g, "\n").replace(/\u0000/g, "");
  if (!source.trim()) return [];
  const lines = source.split("\n").map(cleanLine);
  const first = lines.findIndex((line) => line.trim());
  const last = lines.length - 1 - [...lines].reverse().findIndex((line) => line.trim());
  const hasBlank = first >= 0 && lines.slice(first, last + 1).some((line) => !line.trim());
  if (hasBlank) {
    return parseMarkdownBlocks(promoteTitle(lines).join("\n").replace(/\n{3,}/g, "\n\n").trim());
  }
  if (hasMarkdownStructure(lines)) {
    return parseMarkdownBlocks(lines.join("\n").trim());
  }
  return parseMarkdownBlocks(splitSoftWrappedLines(lines));
}

function totalText(blocks) {
  return blocks.map((block) => `${block.text || ""} ${block.props?.alt || ""}`).join("").length;
}

/**
 * Pick the better representation from the two clipboard flavours. HTML wins
 * whenever it yields structure; plain text wins when HTML is a single wrapper
 * around everything and the text detector found real paragraphs.
 */
export function parseClipboardBlocks(source) {
  const html = source && source.html ? String(source.html) : "";
  const text = source && source.text ? String(source.text) : "";
  const textBlocks = text ? parsePlainTextBlocks(text) : [];
  if (!html) return textBlocks;
  const htmlBlocks = parseHtmlBlocks(html);
  if (!htmlBlocks.length) return textBlocks;
  if (!textBlocks.length) return htmlBlocks;
  if (htmlBlocks.length === 1 && textBlocks.length > 1) return textBlocks;
  const htmlLength = totalText(htmlBlocks);
  const textLength = totalText(textBlocks);
  if (textLength > 200 && htmlLength < textLength * 0.6) return textBlocks;
  return htmlBlocks;
}
