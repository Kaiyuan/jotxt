const MEDIA_URL_RE = /\/media\/[A-Za-z0-9_-]+\/[A-Za-z0-9._-]+/g;
const MEDIA_URL_ONLY_RE = /^\/media\/[A-Za-z0-9_-]+\/[A-Za-z0-9._-]+$/;
const MARKDOWN_MEDIA_RE = /!?\[([^\]]*)\]\(\s*(\/media\/[A-Za-z0-9_-]+\/[A-Za-z0-9._-]+)(?:\s+"[^"]*")?\s*\)/g;

const IMAGE_EXTS = new Set(["png", "jpg", "jpeg", "webp", "gif", "bmp", "avif"]);
const VIDEO_EXTS = new Set(["mp4", "m4v", "webm", "mov", "ogv"]);
const AUDIO_EXTS = new Set(["mp3", "m4a", "wav", "flac", "aac", "opus", "oga", "ogg", "weba"]);
const PDF_EXTS = new Set(["pdf"]);
const TEXT_EXTS = new Set(["txt", "md", "markdown", "csv", "tsv", "json", "log", "yaml", "yml"]);

function extensionOf(value) {
  const clean = String(value || "").split(/[?#]/)[0];
  const base = clean.slice(clean.lastIndexOf("/") + 1);
  const dot = base.lastIndexOf(".");
  if (dot <= 0 || dot === base.length - 1) return "";
  const ext = base.slice(dot + 1).toLowerCase();
  return /^[a-z0-9]{1,10}$/.test(ext) ? ext : "";
}

export function attachmentExtension(name, url) {
  return extensionOf(name) || extensionOf(url);
}

export function attachmentKind(ext, contentType = "") {
  const type = String(contentType || "").split(";")[0].trim().toLowerCase();
  if (type.startsWith("image/")) return "image";
  if (type.startsWith("video/")) return "video";
  if (type.startsWith("audio/")) return "audio";
  if (type === "application/pdf") return "pdf";
  if (type.startsWith("text/")) return "text";
  const value = String(ext || "").toLowerCase();
  if (IMAGE_EXTS.has(value)) return "image";
  if (VIDEO_EXTS.has(value)) return "video";
  if (AUDIO_EXTS.has(value)) return "audio";
  if (PDF_EXTS.has(value)) return "pdf";
  if (TEXT_EXTS.has(value)) return "text";
  return "file";
}

export function collectNoteAttachments({
  cover = "",
  blocks = [],
  fileMeta = {},
  coverLabel = "",
} = {}) {
  const items = [];
  const byUrl = new Map();

  function add(url, label = "") {
    if (typeof url !== "string" || !MEDIA_URL_ONLY_RE.test(url)) return;
    const cleanLabel = String(label || "").replace(/\s+/g, " ").trim().slice(0, 200);
    const existing = byUrl.get(url);
    if (existing) {
      if (!existing.labeled && cleanLabel) {
        existing.name = cleanLabel;
        existing.labeled = true;
        existing.ext = attachmentExtension(cleanLabel, url);
        existing.kind = attachmentKind(existing.ext, existing.contentType);
      }
      return;
    }
    const meta = fileMeta[url] || null;
    const base = url.slice(url.lastIndexOf("/") + 1);
    const name = cleanLabel || meta?.name || base;
    const ext = attachmentExtension(name, url);
    const contentType = meta?.contentType || "";
    const item = {
      url,
      name,
      size: Number(meta?.size) || 0,
      contentType,
      ext,
      kind: attachmentKind(ext, contentType),
      labeled: Boolean(cleanLabel),
    };
    byUrl.set(url, item);
    items.push(item);
  }

  function scanValue(value) {
    if (typeof value === "string") {
      MEDIA_URL_RE.lastIndex = 0;
      let match;
      while ((match = MEDIA_URL_RE.exec(value))) add(match[0]);
    } else if (Array.isArray(value)) {
      for (const item of value) scanValue(item);
    } else if (value && typeof value === "object") {
      for (const item of Object.values(value)) scanValue(item);
    }
  }

  if (cover) add(cover, coverLabel);
  for (const block of blocks || []) {
    const text = typeof block?.text === "string" ? block.text : "";
    const labels = new Map();
    MARKDOWN_MEDIA_RE.lastIndex = 0;
    let match;
    while ((match = MARKDOWN_MEDIA_RE.exec(text))) {
      const label = String(match[1] || "").trim();
      const url = match[2];
      if (label) labels.set(url, label);
      add(url, label);
    }
    MEDIA_URL_RE.lastIndex = 0;
    while ((match = MEDIA_URL_RE.exec(text))) {
      add(match[0], labels.get(match[0]) || "");
    }
    const props = block?.props || {};
    if (block?.type === "image" && props.src) {
      add(props.src, props.name || props.alt || "");
    } else if (block?.type === "video") {
      if (props.src) add(props.src, props.name || props.alt || "");
      if (props.poster) add(props.poster, props.name || "");
    }
    scanValue(props);
  }

  return items.map(({ labeled, ...item }) => item);
}
