import { currentIntl, t } from "./i18n.js";

export function toDate(value) {
  if (!value) return null;
  const d = value instanceof Date ? value : new Date(value);
  return Number.isNaN(d.getTime()) ? null : d;
}

function intlDate(options, value) {
  const d = toDate(value);
  if (!d) return "";
  try {
    return new Intl.DateTimeFormat(currentIntl(), options).format(d);
  } catch (err) {
    return d.toDateString();
  }
}

export function formatLongDate(value) {
  return intlDate({ weekday: "long", year: "numeric", month: "long", day: "numeric" }, value);
}

export function formatShortDate(value) {
  const d = toDate(value);
  if (!d) return "";
  const now = new Date();
  if (d.getFullYear() !== now.getFullYear()) {
    return intlDate({ month: "short", day: "numeric", year: "numeric" }, d);
  }
  return intlDate({ month: "short", day: "numeric" }, d);
}

export function formatRelative(value) {
  const d = toDate(value);
  if (!d) return "";
  const diff = Date.now() - d.getTime();
  const min = Math.round(diff / 60000);
  if (min < 1) return t("time.justNow");
  if (min < 60) return t("time.minutesAgo", { n: min });
  const hours = Math.round(min / 60);
  if (hours < 24) return t("time.hoursAgo", { n: hours });
  const days = Math.round(hours / 24);
  if (days === 1) return t("time.yesterday");
  if (days < 7) return t("time.daysAgo", { n: days });
  return formatShortDate(d);
}

export function formatTime(value) {
  const d = toDate(value) || new Date();
  try {
    return new Intl.DateTimeFormat(currentIntl(), { hour: "numeric", minute: "2-digit" }).format(d);
  } catch (err) {
    return d.toLocaleTimeString();
  }
}

export function todayEyebrow() {
  return formatLongDate(new Date());
}

export function greeting(date = new Date()) {
  const h = date.getHours();
  if (h < 5) return t("home.greeting.stillUp");
  if (h < 12) return t("home.greeting.morning");
  if (h < 18) return t("home.greeting.afternoon");
  return t("home.greeting.evening");
}

export function formatBytes(value) {
  const bytes = Math.max(0, Number(value) || 0);
  if (bytes < 1024) return `${Math.round(bytes)} B`;
  const units = ["KB", "MB", "GB", "TB"];
  let size = bytes / 1024;
  let index = 0;
  while (size >= 1024 && index < units.length - 1) {
    size /= 1024;
    index += 1;
  }
  try {
    return `${new Intl.NumberFormat(currentIntl(), { maximumFractionDigits: 1 }).format(size)} ${units[index]}`;
  } catch (err) {
    return `${size.toFixed(1)} ${units[index]}`;
  }
}

export function countWords(texts) {
  let count = 0;
  let segmenter = null;
  try {
    segmenter = new Intl.Segmenter(currentIntl(), { granularity: "word" });
  } catch (err) {
    segmenter = null;
  }
  for (const text of texts) {
    if (!text) continue;
    if (segmenter) {
      for (const part of segmenter.segment(text)) {
        if (part.isWordLike) count += 1;
      }
    } else {
      const matches = text.trim().match(/\S+/g);
      if (matches) count += matches.length;
    }
  }
  return count;
}

export function plural(n, unit) {
  return t(`units.${unit}.${n === 1 ? "one" : "other"}`, { n });
}

export function escapeHTML(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

export function highlight(value, query) {
  const safe = escapeHTML(value || "");
  const q = (query || "").trim();
  if (!q) return safe;
  const escaped = escapeHTML(q).replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  return safe.replace(new RegExp(`(${escaped})`, "gi"), "<mark>$1</mark>");
}

export function truncate(value, max = 160) {
  const text = String(value || "").replace(/\s+/g, " ").trim();
  if (text.length <= max) return text;
  return text.slice(0, max - 1).trimEnd() + "…";
}

export function initials(name) {
  return String(name || "")
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((w) => w[0])
    .join("")
    .toUpperCase();
}

export function debounce(fn, delay = 300) {
  let timer;
  const wrapped = (...args) => {
    clearTimeout(timer);
    timer = setTimeout(() => fn(...args), delay);
  };
  wrapped.cancel = () => clearTimeout(timer);
  wrapped.flush = (...args) => {
    clearTimeout(timer);
    fn(...args);
  };
  return wrapped;
}
