/*
 * Small, dependency-free Markdown helpers for JOTXT.
 *
 * Notes store Markdown source in block.text. The editor renders the inline
 * subset while editing and serializes formatted DOM back to Markdown. The same
 * subset is rendered for public pages by internal/markdown.
 */

const TOKEN_START = "\uE000J";
const TOKEN_END = "J\uE001";

function escapeHtml(value) {
  return String(value == null ? "" : value)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function escapeAttr(value) {
  return escapeHtml(value).replace(/'/g, "&#39;");
}

/** Allow only links that cannot execute script. */
export function safeLink(raw) {
  const value = String(raw == null ? "" : raw).trim();
  if (!value) return "";
  if (/^(https?:|mailto:)/i.test(value)) return value;
  if (/^(\/|\.\/|\.\.\/|#)/.test(value)) return value;
  return "";
}

function escapeMarkdownText(value) {
  return String(value == null ? "" : value)
    .replace(/\\/g, "\\\\")
    .replace(/`/g, "\\`")
    .replace(/\*/g, "\\*")
    .replace(/\[/g, "\\[")
    .replace(/\]/g, "\\]")
    .replace(/~/g, "\\~");
}

function codeSpan(value) {
  const content = String(value == null ? "" : value).replace(/\n/g, " ");
  let fence = "`";
  while (content.includes(fence)) fence += "`";
  const pad = content.startsWith("`") || content.endsWith("`") ||
    content.startsWith(" ") || content.endsWith(" ") ? " " : "";
  return fence + pad + content + pad + fence;
}

function emphasis(value) {
  return value
    .replace(/\*\*\*([^*]+?)\*\*\*/g, "<strong><em>$1</em></strong>")
    .replace(/\*\*([^*]+?)\*\*/g, "<strong>$1</strong>")
    .replace(/__([^_]+?)__/g, "<strong>$1</strong>")
    .replace(/~~([^~]+?)~~/g, "<del>$1</del>")
    .replace(/(^|[^\w*])\*([^*\s][^*]*?)\*(?!\*)/g, "$1<em>$2</em>")
    .replace(/(^|[^\w_])_([^_\s][^_]*?)_(?![\w_])/g, "$1<em>$2</em>");
}

function replaceCodeSpans(text, token) {
  let out = "";
  let i = 0;
  while (i < text.length) {
    if (text[i] !== "`") {
      out += text[i];
      i += 1;
      continue;
    }
    let run = 1;
    while (text[i + run] === "`") run += 1;
    const fence = "`".repeat(run);
    const close = text.indexOf(fence, i + run);
    if (close === -1) {
      out += fence;
      i += run;
      continue;
    }
    let content = text.slice(i + run, close).replace(/\n/g, " ");
    if (content.startsWith(" ") && content.endsWith(" ") && content.trim()) {
      content = content.slice(1, -1);
    }
    out += token(`<code>${escapeHtml(content)}</code>`);
    i = close + run;
  }
  return out;
}

/**
 * Render the inline Markdown subset to safe HTML. Raw HTML is always escaped.
 */
export function renderInline(input) {
  let text = String(input == null ? "" : input).replace(/\r\n?/g, "\n");
  text = text.replace(/\uE000/g, "\\uE000").replace(/\uE001/g, "\\uE001");
  const tokens = [];
  const token = (html) => {
    const index = tokens.length;
    tokens.push(html);
    return `${TOKEN_START}${index}${TOKEN_END}`;
  };

  text = text.replace(/\\([\\`*_{}\[\]()#+\-.!~|>])/g, (_, char) => token(escapeHtml(char)));
  text = replaceCodeSpans(text, token);

  text = text.replace(
    /(!?)\[([^\]]*)\]\(\s*([^\s)]+)(?:\s+"([^"]*)")?\s*\)/g,
    (match, image, label, href) => {
      const safe = safeLink(href);
      if (!safe) return token(escapeHtml(match));
      if (image) {
        return token(`<img src="${escapeAttr(safe)}" alt="${escapeAttr(label)}" loading="lazy" decoding="async">`);
      }
      return token(
        `<a href="${escapeAttr(safe)}" target="_blank" rel="noopener noreferrer nofollow">${emphasis(escapeHtml(label))}</a>`
      );
    }
  );

  text = text.replace(/<((?:https?:\/\/|mailto:)[^>\s]+)>/g, (match, url) => {
    const safe = safeLink(url);
    if (!safe) return token(escapeHtml(match));
    return token(
      `<a href="${escapeAttr(safe)}" target="_blank" rel="noopener noreferrer nofollow">${escapeHtml(url)}</a>`
    );
  });

  text = escapeHtml(text);
  text = emphasis(text);
  text = text.replace(/\n/g, "<br>");
  return text.replace(/\uE000J(\d+)J\uE001/g, (_, index) => tokens[Number(index)] || "");
}

function matchInlineSource(text, index) {
  const rest = text.slice(index);
  const prev = index > 0 ? text[index - 1] : "";
  let match;
  if (rest[0] === "\\") {
    match = /^\\([\\`*_{}\[\]()#+\-.!~|>])/.exec(rest);
    if (match) return match[0];
  }
  if (rest[0] === "`") {
    let run = 1;
    while (rest[run] === "`") run += 1;
    const fence = "`".repeat(run);
    const close = text.indexOf(fence, index + run);
    if (close !== -1) return text.slice(index, close + run);
    return "";
  }
  match = /^!?\[([^\]]*)\]\(\s*([^\s)]+)(?:\s+"([^"]*)")?\s*\)/.exec(rest);
  if (match && safeLink(match[2])) return match[0];
  match = /^<((?:https?:\/\/|mailto:)[^>\s]+)>/.exec(rest);
  if (match && safeLink(match[1])) return match[0];
  match = /^\*\*\*([^*]+?)\*\*\*/.exec(rest);
  if (match) return match[0];
  match = /^\*\*([^*]+?)\*\*/.exec(rest);
  if (match) return match[0];
  match = /^__([^_]+?)__/.exec(rest);
  if (match) return match[0];
  match = /^~~([^~]+?)~~/.exec(rest);
  if (match) return match[0];
  if (rest[0] === "*" && !/[\w*]/.test(prev)) {
    match = /^\*([^*\s][^*]*?)\*(?!\*)/.exec(rest);
    if (match) return match[0];
  }
  if (rest[0] === "_" && !/[\w_]/.test(prev)) {
    match = /^_([^_\s][^_]*?)_(?![\w_])/.exec(rest);
    if (match) return match[0];
  }
  return "";
}

/**
 * Serialize a contenteditable text node. Valid inline Markdown typed by the
 * user is preserved as Markdown source, while literal formatting characters
 * are escaped so they cannot turn into accidental formatting.
 */
function escapeMarkdownPreservingInline(value) {
  const text = String(value == null ? "" : value).replace(/\u200B/g, "");
  if (!text) return "";
  let out = "";
  let plain = "";
  let i = 0;
  const flush = () => {
    if (!plain) return;
    out += escapeMarkdownText(plain);
    plain = "";
  };
  while (i < text.length) {
    const match = matchInlineSource(text, i);
    if (match) {
      flush();
      out += match;
      i += match.length;
    } else {
      plain += text[i];
      i += 1;
    }
  }
  flush();
  return out;
}

/**
 * Convert a contenteditable subtree (element or fragment) to Markdown source.
 */
export function htmlToMarkdown(node) {
  if (!node) return "";
  const out = [];
  const push = (value) => out.push(value);
  const newline = () => {
    if (out.length && out[out.length - 1] !== "\n") push("\n");
  };
  const format = { bold: false, italic: false, strike: false };
  const children = (parent, active) => {
    for (const child of parent.childNodes) walk(child, active);
  };

  function walk(current, active) {
    if (!current) return;
    if (current.nodeType === Node.TEXT_NODE) {
      push(escapeMarkdownPreservingInline(current.nodeValue || ""));
      return;
    }
    if (current.nodeType !== Node.ELEMENT_NODE) return;
    const tag = current.tagName.toLowerCase();
    if (tag === "br") {
      push("\n");
      return;
    }
    if (tag === "script" || tag === "style") return;
    if (tag === "strong" || tag === "b") {
      const wrap = !active.bold;
      if (wrap) push("**");
      children(current, wrap ? { ...active, bold: true } : active);
      if (wrap) push("**");
      return;
    }
    if (tag === "em" || tag === "i") {
      const wrap = !active.italic;
      if (wrap) push("*");
      children(current, wrap ? { ...active, italic: true } : active);
      if (wrap) push("*");
      return;
    }
    if (tag === "del" || tag === "s" || tag === "strike") {
      const wrap = !active.strike;
      if (wrap) push("~~");
      children(current, wrap ? { ...active, strike: true } : active);
      if (wrap) push("~~");
      return;
    }
    if (tag === "code") {
      push(codeSpan(current.textContent || ""));
      return;
    }
    if (tag === "a") {
      const href = safeLink(current.getAttribute("href"));
      if (!href) {
        children(current, active);
        return;
      }
      push("[");
      children(current, active);
      push(`](${String(href).replace(/\)/g, "%29")})`);
      return;
    }
    if (tag === "img") {
      const src = safeLink(current.getAttribute("src"));
      const alt = current.getAttribute("alt") || "";
      if (src) {
        push(`![${escapeMarkdownText(alt)}](${String(src).replace(/\)/g, "%29")})`);
      } else if (alt) {
        push(escapeMarkdownText(alt));
      }
      return;
    }
    if (tag === "div" || tag === "p" || tag === "li" || tag === "blockquote") {
      newline();
      children(current, active);
      push("\n");
      return;
    }
    if (tag === "span") {
      const style = current.style || {};
      const weight = String(style.fontWeight || "");
      const bold = weight === "bold" || parseInt(weight, 10) >= 600;
      const italic = style.fontStyle === "italic";
      const strike = String(style.textDecoration || "").includes("line-through");
      const wrapBold = bold && !active.bold;
      const wrapItalic = italic && !active.italic;
      const wrapStrike = strike && !active.strike;
      if (wrapBold) push("**");
      if (wrapItalic) push("*");
      if (wrapStrike) push("~~");
      children(current, {
        bold: active.bold || bold,
        italic: active.italic || italic,
        strike: active.strike || strike,
      });
      if (wrapStrike) push("~~");
      if (wrapItalic) push("*");
      if (wrapBold) push("**");
      return;
    }
    children(current, active);
  }

  children(node, format);
  return out.join("").replace(/\n{3,}/g, "\n\n").replace(/^\n+|\n+$/g, "");
}
/**
 * Split a rendered block at the caret, returning Markdown for both sides.
 */
export function splitMarkdownAtCaret(el) {
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0) return { before: "", after: "" };
  const range = sel.getRangeAt(0);
  if (!range.collapsed) range.deleteContents();
  const start = range.startContainer;
  const startOffset = range.startOffset;

  const beforeRange = document.createRange();
  beforeRange.selectNodeContents(el);
  beforeRange.setEnd(start, startOffset);

  const afterRange = document.createRange();
  afterRange.selectNodeContents(el);
  afterRange.setStart(start, startOffset);

  return {
    before: htmlToMarkdown(beforeRange.cloneContents()),
    after: htmlToMarkdown(afterRange.cloneContents()),
  };
}

const INLINE_END = /(^|[\s(\u200B])(\*\*\*[^*\n]+\*\*\*|\*\*[^*\n]+\*\*|__[^_\n]+__|~~[^~\n]+~~|`[^`\n]+`|\[[^\]\n]+\]\([^)\s]+\)|\*[^*\s\n][^*\n]*\*|_[^_\s\n][^_\n]*_)$/;

export function hasInlineMarkdownAtEnd(text) {
  return Boolean(matchInlineMarkdownAtEnd(text));
}

export function matchInlineMarkdownAtEnd(text) {
  const value = String(text || "");
  const match = INLINE_END.exec(value);
  if (!match) return "";
  const start = match.index + match[1].length;
  if (start > 0 && value[start - 1] === "\\") return "";
  return match[2];
}

function trimBlockText(value) {
  return String(value || "").replace(/\r\n?/g, "\n").replace(/\n{3,}/g, "\n\n").trim();
}

function headingType(level) {
  if (level <= 1) return "heading1";
  if (level === 2) return "heading2";
  return "heading3";
}

function tableCells(line) {
  let value = String(line || "").trim();
  if (value.startsWith("|")) value = value.slice(1);
  if (value.endsWith("|") && !value.endsWith("\\|")) value = value.slice(0, -1);
  const cells = [];
  let cell = "";
  for (let i = 0; i < value.length; i += 1) {
    if (value[i] === "\\" && value[i + 1] === "|") {
      cell += "|";
      i += 1;
      continue;
    }
    if (value[i] === "|") {
      cells.push(cell.trim());
      cell = "";
      continue;
    }
    cell += value[i];
  }
  cells.push(cell.trim());
  return cells;
}

const TABLE_SEPARATOR = /^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?\s*$/;

export const TABLE_SKELETON = "| Column | Column |\n| --- | --- |\n|  |  |";

/** Parse a GitHub-flavored Markdown table, or return null. */
export function parseMarkdownTable(source) {
  const lines = String(source || "").replace(/\r\n?/g, "\n").split("\n")
    .map((line) => line.trim())
    .filter(Boolean);
  if (lines.length < 2) return null;
  const headers = tableCells(lines[0]);
  const separator = tableCells(lines[1]);
  if (!headers.length || separator.length !== headers.length) return null;
  const alignments = [];
  for (const cell of separator) {
    const value = cell.replace(/\s/g, "");
    if (!/^:?-{3,}:?$/.test(value)) return null;
    if (value.startsWith(":") && value.endsWith(":")) alignments.push("center");
    else if (value.endsWith(":")) alignments.push("right");
    else if (value.startsWith(":")) alignments.push("left");
    else alignments.push("");
  }
  const rows = lines.slice(2).map((line) => {
    const cells = tableCells(line).slice(0, headers.length);
    while (cells.length < headers.length) cells.push("");
    return cells;
  });
  return { headers, alignments, rows };
}

/** Render a Markdown table to safe HTML, or return "" when it is invalid. */
export function renderMarkdownTable(source) {
  const table = parseMarkdownTable(source);
  if (!table) return "";
  const cell = (tag, value, index) => {
    const align = table.alignments[index];
    const style = align ? ` style="text-align:${align}"` : "";
    return `<${tag}${style}>${renderInline(value)}</${tag}>`;
  };
  const head = `<thead><tr>${table.headers.map((value, index) => cell("th", value, index)).join("")}</tr></thead>`;
  const body = table.rows.length
    ? `<tbody>${table.rows.map((row) => `<tr>${row.map((value, index) => cell("td", value, index)).join("")}</tr>`).join("")}</tbody>`
    : "";
  return `<table class="md-table">${head}${body}</table>`;
}

/**
 * Parse a Markdown document into block descriptors. Kept deliberately
 * conservative: it never emits HTML and leaves inline syntax in block.text.
 */
export function parseMarkdownBlocks(source) {
  const text = String(source || "").replace(/\r\n?/g, "\n").replace(/\u0000/g, "");
  const lines = text.split("\n");
  const blocks = [];
  const maxBlocks = 500;
  const maxText = 8000;
  const push = (block) => {
    if (blocks.length >= maxBlocks) return;
    const value = Object.assign({ type: "text", text: "", checked: false, props: {} }, block);
    value.text = trimBlockText(value.text).slice(0, maxText);
    if (!value.text && value.type !== "divider") return;
    blocks.push(value);
  };

  let i = 0;
  while (i < lines.length && blocks.length < maxBlocks) {
    const line = lines[i];

    if (!line.trim()) {
      i += 1;
      continue;
    }

    const fence = /^\s*(`{3,}|~{3,})\s*([^\s`]*)/.exec(line);
    if (fence) {
      const marker = fence[1][0];
      const length = fence[1].length;
      const language = fence[2] || "";
      const code = [];
      i += 1;
      while (i < lines.length) {
        const close = new RegExp(`^\\s*${marker}{${length},}\\s*$`);
        if (close.test(lines[i])) {
          i += 1;
          break;
        }
        code.push(lines[i]);
        i += 1;
      }
      push({
        type: "code",
        text: code.join("\n"),
        props: language ? { language: language.toLowerCase() } : {},
      });
      continue;
    }

    const heading = /^(#{1,6})\s+(.*?)\s*#*\s*$/.exec(line);
    if (heading) {
      push({ type: headingType(heading[1].length), text: heading[2] });
      i += 1;
      continue;
    }

    if (/^\s*(?:(?:\*\s*){3,}|(?:-\s*){3,}|(?:_\s*){3,})$/.test(line)) {
      push({ type: "divider" });
      i += 1;
      continue;
    }

    if (/^\s*>/.test(line)) {
      const quote = [];
      while (i < lines.length && /^\s*>/.test(lines[i])) {
        quote.push(lines[i].replace(/^\s*>\s?/, ""));
        i += 1;
      }
      push({ type: "quote", text: quote.join("\n") });
      continue;
    }

    const image = /^\s*!\[([^\]]*)\]\(([^)\s]+)\)\s*$/.exec(line);
    if (image && safeLink(image[2])) {
      push({ type: "image", text: image[1], props: { src: safeLink(image[2]), alt: image[1] } });
      i += 1;
      continue;
    }

    if (/^\s*[-*+]\s+\[[ xX]\]\s+/.test(line) || /^\s*[-*+]\s+/.test(line) || /^\s*\d+[.)]\s+/.test(line)) {
      while (i < lines.length && lines[i].trim()) {
        const current = lines[i];
        const task = /^\s*[-*+]\s+\[([ xX])\]\s+(.*)$/.exec(current);
        const bullet = /^\s*[-*+]\s+(.*)$/.exec(current);
        const ordered = /^\s*\d+[.)]\s+(.*)$/.exec(current);
        if (task) {
          push({ type: "todo", text: task[2], checked: task[1].toLowerCase() === "x" });
        } else if (ordered) {
          push({ type: "numbered", text: ordered[1] });
        } else if (bullet) {
          push({ type: "bullet", text: bullet[1] });
        } else {
          break;
        }
        i += 1;
      }
      continue;
    }

    if (/\|/.test(line) && i + 1 < lines.length && TABLE_SEPARATOR.test(lines[i + 1])) {
      const tableLines = [line];
      i += 1;
      while (i < lines.length && lines[i].trim() && /\|/.test(lines[i])) {
        tableLines.push(lines[i]);
        i += 1;
      }
      push({ type: "table", text: tableLines.join("\n") });
      continue;
    }

    const paragraph = [line.trim()];
    i += 1;
    while (i < lines.length) {
      const next = lines[i];
      if (!next.trim()) break;
      if (/^\s*(#{1,6})\s+/.test(next) || /^\s*(`{3,}|~{3,})/.test(next) ||
          /^\s*>/.test(next) || /^\s*[-*+]\s+/.test(next) ||
          /^\s*\d+[.)]\s+/.test(next) || /^\s*(?:(?:\*\s*){3,}|(?:-\s*){3,}|(?:_\s*){3,})$/.test(next)) {
        break;
      }
      paragraph.push(next.trim());
      i += 1;
    }
    push({ type: "text", text: paragraph.join(" ") });
  }

  return blocks;
}
