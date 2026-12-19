import { reactive, computed } from "vue";
import { api, clientId } from "./lib/api.js";
import { navigate, pagePath, router } from "./lib/router.js";
import { countWords, debounce } from "./lib/format.js";
import { copyText, downloadText } from "./lib/clipboard.js";
import { t, detectLocale, setLocale } from "./lib/i18n.js";
import { templateMeta } from "./lib/templates.js";

function uid(prefix = "blk") {
  if (window.crypto?.randomUUID) return `${prefix}_${crypto.randomUUID().replaceAll("-", "").slice(0, 16)}`;
  return `${prefix}_${Math.random().toString(36).slice(2, 12)}${Date.now().toString(36)}`;
}

function clone(value) {
  // Blocks come from reactive state, so structuredClone would reject the
  // proxies. The block model is plain JSON-safe data.
  return JSON.parse(JSON.stringify(value));
}

function normalizeBlock(block, index = 0) {
  return {
    id: block.id || uid(),
    type: block.type || "text",
    text: typeof block.text === "string" ? block.text : "",
    checked: Boolean(block.checked),
    props: block.props && typeof block.props === "object" ? { ...block.props } : {},
    _order: index,
  };
}

const PREFS_KEY = "jotxt.preferences";
const PREFERENCE_KEYS = ["theme", "tone", "density", "text", "editorMode", "reduceMotion", "sidebarCollapsed", "locale", "expandedFolders", "dailyPageId", "maxPanes"];
let preferencesSynced = false;
let suppressPreferenceSave = false;
let preferenceSaveQueue = Promise.resolve();
let preferenceSavesPending = 0;
let preferenceEpoch = 0;

function readPrefs() {
  try {
    return JSON.parse(localStorage.getItem(PREFS_KEY) || "{}") || {};
  } catch (err) {
    return {};
  }
}

const prefs = readPrefs();

const sessions = new Map();
const EMPTY_BLOCKS = [];

export const state = reactive({
  ready: false,
  loading: true,
  fatal: "",
  user: null,
  site: { siteName: "JOTXT", publicPagesEnabled: true, registrationEnabled: false },
  pages: [],
  templates: [],
  trash: [],
  folders: [],
  meta: {},
  aiUsage: { requests: 0, promptChars: 0, replyChars: 0 },
  dailyId: "",
  tabs: [],
  activeTabId: "",
  get page() {
    return sessionFor()?.page || null;
  },
  get blocks() {
    return sessionFor()?.blocks || EMPTY_BLOCKS;
  },
  get pageLoading() {
    return Boolean(sessionFor()?.loading);
  },
  get pageError() {
    return sessionFor()?.error || "";
  },
  get saveState() {
    return sessionFor()?.saveState || "saved";
  },
  get lastSavedAt() {
    return sessionFor()?.lastSavedAt || null;
  },
  get saveError() {
    return sessionFor()?.saveError || "";
  },
  get historyPast() {
    return sessionFor()?.historyPast || 0;
  },
  get historyFuture() {
    return sessionFor()?.historyFuture || 0;
  },
  searchQuery: "",
  searchResults: [],
  searchLoading: false,
  preferences: {
    theme: prefs.theme || "system",
    tone: prefs.tone === "cool" || prefs.tone === "gray" ? prefs.tone : "warm",
    density: prefs.density || "comfortable",
    text: prefs.text || "default",
    editorMode: prefs.editorMode === "plain" ? "plain" : "rich",
    reduceMotion: prefs.reduceMotion || false,
    sidebarCollapsed: prefs.sidebarCollapsed || false,
    locale: prefs.locale || detectLocale(),
    expandedFolders: Array.isArray(prefs.expandedFolders) ? prefs.expandedFolders.filter((key) => typeof key === "string") : [],
    dailyPageId: typeof prefs.dailyPageId === "string" ? prefs.dailyPageId : "",
    maxPanes: [1, 2, 3, 4].includes(Number(prefs.maxPanes)) ? Number(prefs.maxPanes) : 2,
  },
  online: navigator.onLine,
  toast: null,
  confirm: null,
});

export const ui = reactive({
  paletteOpen: false,
  quickJotOpen: false,
  quickJotSeed: "",
  quickJotDest: "",
  settingsOpen: false,
  settingsTab: "appearance",
  mobileNavOpen: false,
  iconPickerOpen: false,
  aiOpen: false,
  newPageOpen: false,
  newPageFolder: "",
  focusTitle: false,
});

export const computedState = {
  activePageId: computed(() => router.state.name === "page" ? router.state.id : ""),
  activeSession: computed(() => sessionFor()),
  canUndo: computed(() => Boolean(sessionFor()?.historyPast)),
  canRedo: computed(() => Boolean(sessionFor()?.historyFuture)),
  pinnedPages: computed(() => state.pages.filter((p) => p.pinned)),
  recentPages: computed(() => state.pages.filter((p) => !p.pinned).slice(0, 8)),
  allPages: computed(() => state.pages),
  wordCount: computed(() => countWords(state.blocks.map((b) => b.text))),
  headings: computed(() =>
    state.blocks
      .filter((b) => ["heading1", "heading2", "heading3"].includes(b.type) && b.text.trim())
      .map((b) => ({ id: b.id, type: b.type, text: b.text.trim() }))
  ),
  resolvedTheme: computed(() => {
    if (state.preferences.theme !== "system") return state.preferences.theme;
    return window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }),
  isDirty: computed(() => state.saveState === "saving" || state.saveState === "error"),
};

/* ---------------------------------------------------------------- toasts */
let toastTimer = null;
export function toast(message, { type = "success", action = null, timeout = 3200 } = {}) {
  clearTimeout(toastTimer);
  state.toast = { id: Date.now(), message, type, action };
  toastTimer = setTimeout(() => {
    state.toast = null;
  }, timeout);
}

export function dismissToast() {
  clearTimeout(toastTimer);
  state.toast = null;
}

export function askConfirm({ title, message, confirmLabel = t("common.delete"), danger = true, checkbox = null, onConfirm }) {
  state.confirm = {
    title,
    message,
    confirmLabel,
    danger,
    checkbox: checkbox ? { label: checkbox.label, checked: Boolean(checkbox.checked ?? true) } : null,
    onConfirm,
  };
}

export function resolveConfirm(ok) {
  const pending = state.confirm;
  state.confirm = null;
  if (!ok || !pending?.onConfirm) return;
  pending.onConfirm({ checked: Boolean(pending.checkbox?.checked) });
}

/* ---------------------------------------------------------------- preferences */
export function applyPreferences() {
  const root = document.documentElement;
  state.preferences.locale = setLocale(state.preferences.locale).id;
  root.dataset.theme = computedState.resolvedTheme.value;
  root.dataset.tone = state.preferences.tone === "cool" || state.preferences.tone === "gray" ? state.preferences.tone : "warm";
  root.dataset.density = state.preferences.density;
  root.dataset.text = state.preferences.text;
  root.dataset.motion = state.preferences.reduceMotion ? "reduced" : "full";
  try {
    localStorage.setItem(PREFS_KEY, JSON.stringify(state.preferences));
  } catch (err) {
    /* storage may be unavailable */
  }
}

function preferencePayload() {
  return {
    theme: state.preferences.theme,
    tone: state.preferences.tone,
    density: state.preferences.density,
    text: state.preferences.text,
    editorMode: state.preferences.editorMode === "plain" ? "plain" : "rich",
    reduceMotion: Boolean(state.preferences.reduceMotion),
    sidebarCollapsed: Boolean(state.preferences.sidebarCollapsed),
    locale: state.preferences.locale,
    expandedFolders: Array.isArray(state.preferences.expandedFolders) ? [...state.preferences.expandedFolders] : [],
    dailyPageId: String(state.preferences.dailyPageId || ""),
    maxPanes: [1, 2, 3, 4].includes(Number(state.preferences.maxPanes)) ? Number(state.preferences.maxPanes) : 2,
  };
}

function resolveDailyId(pages = state.pages, preferred = state.preferences.dailyPageId) {
  const list = Array.isArray(pages) ? pages : [];
  if (preferred && list.some((page) => page.id === preferred)) return preferred;
  return list.find((page) => /daily jots/i.test(page.title))?.id || list[0]?.id || "";
}

function syncDailyId() {
  state.dailyId = resolveDailyId();
  return state.dailyId;
}

function savePreferencesToServer() {
  if (suppressPreferenceSave || !state.user) return;
  const payload = preferencePayload();
  preferenceEpoch += 1;
  preferenceSavesPending += 1;
  preferenceSaveQueue = preferenceSaveQueue
    .catch(() => {})
    .then(() => api.savePreferences(payload))
    .catch(() => {})
    .finally(() => {
      preferenceSavesPending = Math.max(0, preferenceSavesPending - 1);
    });
}

function applyRemotePreferences(prefs) {
  if (!prefs || typeof prefs !== "object") return;
  const allowed = {
    theme: ["light", "dark", "system"],
    tone: ["warm", "cool", "gray"],
    density: ["comfortable", "wide"],
    text: ["default", "large"],
    editorMode: ["rich", "plain"],
    locale: ["", "en", "zh-CN", "zh-TW", "ja", "ko"],
  };
  suppressPreferenceSave = true;
  try {
    for (const key of PREFERENCE_KEYS) {
      if (key === "reduceMotion" || key === "sidebarCollapsed") {
        if (typeof prefs[key] === "boolean") state.preferences[key] = prefs[key];
        continue;
      }
      if (key === "expandedFolders") {
        if (Array.isArray(prefs.expandedFolders)) {
          state.preferences.expandedFolders = Array.from(
            new Set(prefs.expandedFolders.filter((item) => typeof item === "string" && item.trim()))
          );
        }
        continue;
      }
      if (key === "dailyPageId") {
        if (typeof prefs.dailyPageId === "string") state.preferences.dailyPageId = prefs.dailyPageId;
        continue;
      }
      if (key === "maxPanes") {
        const panes = Number(prefs.maxPanes);
        if ([1, 2, 3, 4].includes(panes)) state.preferences.maxPanes = panes;
        continue;
      }
      if (allowed[key] && allowed[key].includes(prefs[key])) {
        state.preferences[key] = prefs[key];
      }
    }
    applyPreferences();
    syncDailyId();
    preferencesSynced = true;
  } finally {
    suppressPreferenceSave = false;
  }
}

function syncPreferencesFromBootstrap(data) {
  if (!data || !data.preferences) return;
  if (preferenceSavesPending > 0) return;
  if (data.preferencesConfigured) {
    applyRemotePreferences(data.preferences);
    return;
  }
  if (preferencesSynced) return;
  // Existing installations may already have local preferences. Seed the
  // account from this device the first time it sees an unconfigured profile.
  preferencesSynced = true;
  savePreferencesToServer();
}

async function refreshPreferencesFromServer() {
  const epoch = preferenceEpoch;
  try {
    const data = await api.getPreferences();
    if (epoch === preferenceEpoch && preferenceSavesPending === 0 && data?.configured) {
      applyRemotePreferences(data.preferences);
    }
  } catch (err) {
    /* keep the current preferences if the refresh fails */
  }
}

export function setPreference(key, value) {
  state.preferences[key] = value;
  applyPreferences();
  savePreferencesToServer();
}

export function setDailyPage(pageId) {
  const id = String(pageId || "").trim();
  if (id && !state.pages.some((page) => page.id === id)) return;
  state.preferences.dailyPageId = id;
  syncDailyId();
  applyPreferences();
  savePreferencesToServer();
  toast(id ? t("toast.dailyPageSet") : t("toast.dailyPageCleared"));
}

export function cycleTheme() {
  const order = ["light", "dark", "system"];
  const next = order[(order.indexOf(state.preferences.theme) + 1) % order.length];
  setPreference("theme", next);
  toast(t("toast.theme", { theme: t(`theme.${next}`) }), { timeout: 1800 });
}

/* ---------------------------------------------------------------- note tabs */

function sessionFor(id = state.activeTabId) {
  return id ? sessions.get(id) || null : null;
}

function tabStorageKey() {
  return `jotxt.tabs.v1:${state.user?.id || "local"}`;
}

function readStoredTabs() {
  try {
    const parsed = JSON.parse(localStorage.getItem(tabStorageKey()) || "{}");
    return {
      ids: Array.isArray(parsed?.ids) ? parsed.ids.filter((id) => typeof id === "string" && id) : [],
      active: typeof parsed?.active === "string" ? parsed.active : "",
    };
  } catch (err) {
    return { ids: [], active: "" };
  }
}

function persistTabs() {
  try {
    const ids = state.tabs.map((tab) => tab.id);
    const active = ids.includes(state.activeTabId) ? state.activeTabId : "";
    localStorage.setItem(tabStorageKey(), JSON.stringify({ ids, active }));
  } catch (err) {
    /* storage may be unavailable */
  }
}

function createNoteSession(id) {
  const history = { past: [], future: [], lastKey: "", lastAt: 0 };
  let saveTimer = null;
  let titleTimer = null;
  let saveSeq = 0;
  let titleSeq = 0;
  let loadSeq = 0;
  let loadPromise = null;
  let disposed = false;
  let blocksDirty = false;
  let titleDirty = false;

  const session = reactive({
    id,
    page: null,
    blocks: [],
    loading: false,
    error: "",
    loaded: false,
    saveState: "saved",
    saveError: "",
    lastSavedAt: null,
    historyPast: 0,
    historyFuture: 0,

    applyDetail(detail, { resetHistory = true } = {}) {
      session.page = detail;
      session.blocks = (detail.blocks || []).map(normalizeBlock);
      if (!session.blocks.length) session.blocks = [normalizeBlock({ type: "text" })];
      session.loaded = true;
      session.loading = false;
      session.error = "";
      session.saveState = "saved";
      session.saveError = "";
      session.lastSavedAt = detail.updatedAt || null;
      blocksDirty = false;
      titleDirty = false;
      clearTimeout(saveTimer);
      clearTimeout(titleTimer);
      saveTimer = null;
      titleTimer = null;
      if (resetHistory) {
        history.past = [];
        history.future = [];
        history.lastKey = "";
        history.lastAt = 0;
        session.historyPast = 0;
        session.historyFuture = 0;
      }
    },

    async load({ force = false } = {}) {
      if (!force && session.loaded) return;
      if (!force && loadPromise) return loadPromise;
      const seq = ++loadSeq;
      session.loading = true;
      session.error = "";
      const task = (async () => {
        try {
          const detail = await api.page(id);
          if (disposed || seq !== loadSeq || sessions.get(id) !== session) return;
          session.applyDetail(detail);
          syncDailyId();
          if (ui.quickJotDest === "" && detail.id === state.dailyId) ui.quickJotDest = detail.id;
          const listItem = state.pages.find((p) => p.id === id);
          if (listItem) {
            listItem.title = detail.title;
            listItem.updatedAt = detail.updatedAt;
          }
          if (state.activeTabId === id) {
            document.title = t("meta.pageTitle", { title: detail.title || t("common.untitled") });
          }
        } catch (err) {
          if (disposed || seq !== loadSeq || sessions.get(id) !== session) return;
          session.error = err.message;
          if (err.status === 404) {
            session.page = null;
            session.blocks = [];
          }
        } finally {
          if (seq === loadSeq && !disposed) {
            session.loading = false;
            loadPromise = null;
          }
        }
      })();
      loadPromise = task;
      return task;
    },

    markDirty() {
      if (disposed) return;
      blocksDirty = true;
      session.saveState = "saving";
      session.saveError = "";
      clearTimeout(saveTimer);
      saveTimer = setTimeout(() => {
        saveTimer = null;
        session.saveNow();
      }, 620);
    },

    async saveTitle() {
      if (!session.page || disposed) return;
      const pageId = session.id;
      const sentTitle = session.page.title;
      const seq = ++titleSeq;
      titleDirty = false;
      clearTimeout(titleTimer);
      titleTimer = null;
      try {
        const updated = await api.patchPage(pageId, { title: sentTitle });
        if (disposed || seq !== titleSeq || session.id !== pageId) return;
        if (session.page?.id === pageId) session.page.updatedAt = updated.updatedAt;
        const listItem = state.pages.find((p) => p.id === pageId);
        if (listItem) {
          listItem.title = sentTitle;
          listItem.updatedAt = updated.updatedAt;
        }
        if (session.page?.title !== sentTitle) {
          titleDirty = true;
          session.scheduleTitleSave();
        }
        session.lastSavedAt = new Date().toISOString();
        if (blocksDirty || saveTimer || titleDirty) session.saveState = "saving";
        else session.saveState = "saved";
      } catch (err) {
        if (disposed || seq !== titleSeq) return;
        titleDirty = true;
        session.saveState = "error";
        session.saveError = err.message;
      }
    },

    scheduleTitleSave() {
      if (disposed) return;
      titleDirty = true;
      clearTimeout(titleTimer);
      titleTimer = setTimeout(() => {
        titleTimer = null;
        session.saveTitle();
      }, 360);
    },

    async saveNow() {
      if (!session.page || disposed) return;
      clearTimeout(saveTimer);
      saveTimer = null;
      if (titleDirty) await session.saveTitle();
      if (disposed || !session.page) return;
      const pageId = session.id;
      const seq = ++saveSeq;
      const payload = session.blocks.map((b) => ({
        id: b.id,
        type: b.type,
        text: b.text,
        checked: b.checked,
        props: b.props || {},
      }));
      try {
        await api.saveBlocks(pageId, payload);
        if (seq !== saveSeq || disposed) return;
        blocksDirty = false;
        session.saveError = "";
        session.lastSavedAt = new Date().toISOString();
        if (!titleDirty && !saveTimer) session.saveState = "saved";
        const preview = previewFromBlocks(session.blocks);
        const listItem = state.pages.find((p) => p.id === pageId);
        if (listItem) {
          listItem.preview = preview;
          listItem.updatedAt = session.lastSavedAt;
        }
        if (session.page?.id === pageId) session.page.updatedAt = session.lastSavedAt;
      } catch (err) {
        if (seq !== saveSeq || disposed) return;
        blocksDirty = true;
        session.saveState = "error";
        session.saveError = err.message;
      }
    },

    async flushSave() {
      clearTimeout(saveTimer);
      clearTimeout(titleTimer);
      saveTimer = null;
      titleTimer = null;
      if (!session.page || disposed) return;
      if (titleDirty) await session.saveTitle();
      if (blocksDirty || session.saveState !== "saved") await session.saveNow();
    },

    snapshot(key = "edit") {
      const now = performance.now();
      if (key === history.lastKey && now - history.lastAt < 650) {
        history.lastAt = now;
        return;
      }
      history.past.push(clone(session.blocks));
      if (history.past.length > 60) history.past.shift();
      history.future = [];
      session.historyPast = history.past.length;
      session.historyFuture = 0;
      history.lastKey = key;
      history.lastAt = now;
    },

    undo() {
      if (!history.past.length) return;
      history.future.push(clone(session.blocks));
      session.blocks = history.past.pop();
      session.historyPast = history.past.length;
      session.historyFuture = history.future.length;
      history.lastKey = "";
      session.markDirty();
      toast(t("toast.undone"), { timeout: 1200 });
    },

    redo() {
      if (!history.future.length) return;
      history.past.push(clone(session.blocks));
      session.blocks = history.future.pop();
      session.historyPast = history.past.length;
      session.historyFuture = history.future.length;
      history.lastKey = "";
      session.markDirty();
      toast(t("toast.redone"), { timeout: 1200 });
    },

    updateTitle(value) {
      if (!session.page) return;
      session.page.title = value;
      const listItem = state.pages.find((p) => p.id === session.id);
      if (listItem) listItem.title = value;
      titleDirty = true;
      session.saveState = "saving";
      session.saveError = "";
      if (state.activeTabId === session.id && router.state.name === "page" && router.state.id === session.id) {
        document.title = t("meta.pageTitle", { title: value || t("common.untitled") });
      }
      session.scheduleTitleSave();
    },

    updatePageMeta(patch) {
      if (!session.page) return;
      Object.assign(session.page, patch);
      const listItem = state.pages.find((p) => p.id === session.id);
      if (listItem) Object.assign(listItem, patch);
      api.patchPage(session.id, patch).catch((err) => {
        toast(err.message, { type: "error" });
      });
    },

    updateBlockText(index, text) {
      const block = session.blocks[index];
      if (!block || block.text === text) return;
      session.snapshot(`text:${block.id}`);
      block.text = text;
      session.markDirty();
    },

    updateBlockProps(index, props) {
      const block = session.blocks[index];
      if (!block) return;
      session.snapshot(`props:${block.id}`);
      block.props = { ...block.props, ...props };
      session.markDirty();
    },

    addBlock(index, { type = "text", text = "", focus = true } = {}) {
      const block = normalizeBlock({ type, text });
      if (type === "callout") block.props = { icon: "✳", title: t("blocks.note") };
      if (type === "code") block.props = { language: "text" };
      session.snapshot("structure");
      const at = Math.max(0, Math.min(index, session.blocks.length));
      session.blocks.splice(at, 0, block);
      session.markDirty();
      return block.id;
    },

    removeBlock(index) {
      session.snapshot("structure");
      if (session.blocks.length === 1) {
        session.blocks[0] = normalizeBlock({ type: "text" });
      } else {
        session.blocks.splice(index, 1);
      }
      session.markDirty();
    },

    replaceBlockWith(index, items) {
      if (index < 0 || index >= session.blocks.length || !Array.isArray(items) || !items.length) return null;
      session.snapshot("structure");
      const normalized = items.map((item) => normalizeBlock(item));
      session.blocks.splice(index, 1, ...normalized);
      session.markDirty();
      return normalized[0]?.id || null;
    },

    replaceBlockRange(startIndex, endIndex, text, { asText = false } = {}) {
      const start = session.blocks[startIndex];
      if (!start || endIndex < startIndex) return null;
      session.snapshot("cross-select:replace");
      if (asText) {
        start.type = "text";
        start.props = {};
      }
      start.text = text;
      if (endIndex > startIndex) {
        session.blocks.splice(startIndex + 1, endIndex - startIndex);
      }
      session.markDirty();
      return start.id;
    },

    duplicateBlock(index) {
      const src = session.blocks[index];
      if (!src) return null;
      session.snapshot("structure");
      const copy = normalizeBlock({ ...clone(src), id: uid() });
      session.blocks.splice(index + 1, 0, copy);
      session.markDirty();
      return copy.id;
    },

    moveBlock(from, to) {
      if (from === to || from < 0 || to < 0 || from >= session.blocks.length) return;
      session.snapshot("structure");
      const [block] = session.blocks.splice(from, 1);
      const target = Math.max(0, Math.min(to, session.blocks.length));
      session.blocks.splice(target, 0, block);
      session.markDirty();
    },

    setBlockType(index, type) {
      const block = session.blocks[index];
      if (!block) return;
      session.snapshot("structure");
      block.type = type;
      if (type === "callout" && !block.props.icon) block.props = { icon: "✳", title: t("blocks.note"), ...block.props };
      if (type === "code" && !block.props.language) block.props = { ...block.props, language: "text" };
      if (type === "todo" && typeof block.checked !== "boolean") block.checked = false;
      session.markDirty();
    },

    toggleBlockChecked(index) {
      const block = session.blocks[index];
      if (!block) return;
      session.snapshot(`check:${block.id}`);
      block.checked = !block.checked;
      session.markDirty();
    },

    setBlocks(list) {
      session.blocks = (list || []).map(normalizeBlock);
      session.markDirty();
    },

    dispose() {
      disposed = true;
      clearTimeout(saveTimer);
      clearTimeout(titleTimer);
      saveTimer = null;
      titleTimer = null;
    },
  });

  return session;
}

function ensureSession(id) {
  let session = sessions.get(id);
  if (session) return session;
  session = createNoteSession(id);
  sessions.set(id, session);
  state.tabs.push(session);
  return session;
}

function restoreTabs() {
  const stored = readStoredTabs();
  const known = new Set([
    ...state.pages.map((page) => page.id),
    ...state.templates.map((tpl) => tpl.id),
  ]);
  if (router.state.name === "page" && router.state.id) known.add(router.state.id);
  for (const id of stored.ids) {
    if (!known.has(id) || sessions.has(id)) continue;
    ensureSession(id);
  }
  if (router.state.name === "page" && router.state.id) {
    ensureSession(router.state.id);
    state.activeTabId = router.state.id;
  } else {
    state.activeTabId = "";
  }
  persistTabs();
}

function activateTab(id) {
  const current = sessionFor();
  if (current && current.id !== id) current.flushSave();
  state.activeTabId = id;
  persistTabs();
}

export function closeTab(id, { skipSave = false, navigateAway = true } = {}) {
  const session = sessions.get(id);
  if (!session) return Promise.resolve();
  const index = state.tabs.findIndex((tab) => tab.id === id);
  const wasActive = state.activeTabId === id;
  const task = skipSave ? Promise.resolve() : session.flushSave();
  sessions.delete(id);
  const tabIndex = state.tabs.findIndex((tab) => tab.id === id);
  if (tabIndex >= 0) state.tabs.splice(tabIndex, 1);
  let nextId = "";
  if (wasActive) {
    if (state.tabs.length) {
      const next = state.tabs[Math.min(index, state.tabs.length - 1)] || state.tabs[state.tabs.length - 1];
      nextId = next.id;
      state.activeTabId = nextId;
    } else {
      state.activeTabId = "";
    }
  }
  persistTabs();
  if (wasActive && navigateAway) {
    if (nextId) navigate(pagePath(nextId), { replace: true });
    else navigate("/", { replace: true });
  }
  return task.finally(() => session.dispose());
}

export function deactivateActiveTab() {
  const current = sessionFor();
  if (state.activeTabId) {
    state.activeTabId = "";
    persistTabs();
  }
  if (current) current.flushSave();
}

export function initPreferences() {
  applyPreferences();
  const mq = window.matchMedia?.("(prefers-color-scheme: dark)");
  mq?.addEventListener?.("change", () => {
    if (state.preferences.theme === "system") applyPreferences();
  });
  window.addEventListener("online", () => {
    state.online = true;
    if (state.pageError) openPage(state.page?.id || router.state.id, { force: true });
  });
  window.addEventListener("offline", () => {
    state.online = false;
  });
}

/* ---------------------------------------------------------------- data loading */
export async function loadBootstrap() {
  state.loading = true;
  state.fatal = "";
  try {
    const data = await api.bootstrap();
    state.pages = data.pages || [];
    state.templates = data.templates || [];
    state.trash = data.trash || [];
    state.folders = data.folders || [];
    state.meta = data.meta || {};
    state.user = data.user || null;
    state.site = data.site || state.site;
    state.aiUsage = data.aiUsage || state.aiUsage;
    syncPreferencesFromBootstrap(data);
    syncDailyId();
    restoreTabs();
    state.ready = true;
    if (router.state.name === "page" && router.state.id) {
      await openPage(router.state.id, { force: true });
    }
  } catch (err) {
    state.fatal = err.message;
    toast(err.message, { type: "error", timeout: 6000 });
  } finally {
    state.loading = false;
  }
}

export async function refreshLists() {
  try {
    const data = await api.bootstrap();
    state.pages = data.pages || [];
    state.templates = data.templates || [];
    state.trash = data.trash || [];
    state.folders = data.folders || [];
    state.meta = data.meta || {};
    state.user = data.user || state.user;
    state.site = data.site || state.site;
    state.aiUsage = data.aiUsage || state.aiUsage;
    syncDailyId();
  } catch (err) {
    /* keep current lists on background refresh failure */
  }
}

export async function openPage(id, { force = false } = {}) {
  if (!id) return;
  const session = ensureSession(id);
  if (state.activeTabId !== id) activateTab(id);
  if (force) await session.load({ force: true });
  else if (!session.loaded) await session.load();
  if (state.activeTabId === id && session.page) {
    document.title = t("meta.pageTitle", { title: session.page.title || t("common.untitled") });
  }
}

export async function createPage({ title = "", icon = "◻", cover = "", templateId = "", note = "", folderId = "" } = {}) {
  const detail = await api.createPage({ title, icon, cover, templateId, folderId });
  state.pages = [detail, ...state.pages.filter((p) => p.id !== detail.id)];
  syncDailyId();
  const session = ensureSession(detail.id);
  session.applyDetail(detail);
  if (!templateId && !note) ui.focusTitle = true;
  if (note) {
    await api.saveBlocks(detail.id, [{ type: "text", text: note, checked: false, props: {} }]);
    await session.load({ force: true });
  }
  activateTab(detail.id);
  navigate(pagePath(detail.id));
  document.title = t("meta.pageTitle", { title: detail.title || t("common.untitled") });
  toast(templateId ? t("toast.templatePage") : t("toast.newPage"));
  return detail;
}

export async function createFromTemplate(template, { folderId = "", title = "" } = {}) {
  try {
    const meta = templateMeta(template);
    const detail = await api.createPage({
      templateId: template.id,
      folderId,
      title: title || meta.title,
    });
    state.pages = [detail, ...state.pages.filter((p) => p.id !== detail.id)];
    const session = ensureSession(detail.id);
    session.applyDetail(detail);
    activateTab(detail.id);
    navigate(pagePath(detail.id));
    toast(t("toast.templateAdded", { title: meta.title }));
    return detail;
  } catch (err) {
    toast(err.message, { type: "error" });
    return null;
  }
}

export async function refreshTemplates() {
  try {
    const res = await api.templates();
    state.templates = res.templates || [];
  } catch (err) {
    toast(err.message, { type: "error" });
  }
}

export async function setPageTemplate(id, isTemplate) {
  if (!id) return null;
  try {
    const updated = await api.patchPage(id, { isTemplate });
    const session = sessionFor(id);
    if (session?.page?.id === id) Object.assign(session.page, updated);
    if (isTemplate) {
      state.pages = state.pages.filter((page) => page.id !== id);
    } else if (!state.pages.some((page) => page.id === id)) {
      state.pages = [updated, ...state.pages];
    }
    syncDailyId();
    await refreshTemplates();
    toast(isTemplate ? t("toast.templateSaved") : t("toast.templateRemoved"));
    return updated;
  } catch (err) {
    toast(err.message, { type: "error" });
    return null;
  }
}

export async function createTemplate() {
  try {
    const page = await api.createPage({
      title: t("templates.newTitle"),
      icon: "◻",
      cover: "/assets/covers/cover-dawn.svg",
    });
    const tpl = await api.patchPage(page.id, { isTemplate: true });
    state.pages = state.pages.filter((item) => item.id !== tpl.id);
    await refreshTemplates();
    const session = ensureSession(tpl.id);
    session.applyDetail(tpl);
    activateTab(tpl.id);
    navigate(pagePath(tpl.id));
    ui.focusTitle = true;
    toast(t("toast.templateCreated"));
    return tpl;
  } catch (err) {
    toast(err.message, { type: "error" });
    return null;
  }
}

export async function importTemplateDocument(doc) {
  const page = await api.importTemplate(doc);
  state.templates = [page, ...state.templates.filter((item) => item.id !== page.id)];
  toast(t("toast.templateImported", { title: page.title || t("common.untitled") }));
  return page;
}

export async function importTemplateFile(file) {
  if (!file) return null;
  if (file.size > 8 << 20) {
    toast(t("templates.importTooLarge"), { type: "error" });
    return null;
  }
  try {
    const doc = JSON.parse(await file.text());
    return await importTemplateDocument(doc);
  } catch (err) {
    toast(err.status ? err.message : t("templates.importFailed"), { type: "error" });
    return null;
  }
}

export async function importNotesFile(file) {
  if (!file) return null;
  if (file.size > 64 << 20) {
    toast(t("settings.account.importTooLarge"), { type: "error" });
    return null;
  }
  try {
    const result = await api.importNotes(file);
    await refreshLists();
    toast(
      t("settings.account.importDone", {
        notes: result.notes ?? result.imported ?? 0,
        folders: result.folders ?? 0,
        attachments: result.attachments ?? 0,
      })
    );
    return result;
  } catch (err) {
    if (err.status === 413) {
      toast(t("settings.account.importTooLarge"), { type: "error" });
    } else if (err.status === 400) {
      toast(t("settings.account.importFailed"), { type: "error" });
    } else {
      toast(err.message, { type: "error" });
    }
    return null;
  }
}

export async function exportTemplate(tpl) {
  if (!tpl?.id) return;
  try {
    const doc = await api.exportTemplate(tpl.id);
    const title = (tpl.title || "template").replace(/[\\/:*?"<>|]/g, "-");
    downloadText(`${title}.jotxt-template.json`, JSON.stringify(doc, null, 2), "application/json;charset=utf-8");
    toast(t("toast.templateExported"));
  } catch (err) {
    toast(err.message || t("toast.templateExportFailed"), { type: "error" });
  }
}

export async function deleteUserTemplate(tpl) {
  if (!tpl?.id) return false;
  try {
    await api.deleteTemplate(tpl.id);
    state.templates = state.templates.filter((item) => item.id !== tpl.id);
    toast(t("toast.templateDeleted"));
    return true;
  } catch (err) {
    toast(err.message, { type: "error" });
    return false;
  }
}

export function openNewPage(folderId = "") {  ui.paletteOpen = false;
  ui.quickJotOpen = false;
  ui.settingsOpen = false;
  ui.aiOpen = false;
  ui.newPageFolder = folderId || state.page?.folderId || "";
  ui.newPageOpen = true;
}

export function closeNewPage() {
  ui.newPageOpen = false;
}

/* ---------------------------------------------------------------- dirty versioning */
export function markDirty() {
  sessionFor()?.markDirty();
}

export function scheduleTitleSave() {
  sessionFor()?.scheduleTitleSave();
}

export async function saveNow() {
  await sessionFor()?.saveNow();
}

export function saveAllTabs() {
  for (const session of sessions.values()) {
    if (session.page && session.saveState !== "saved") session.saveNow();
  }
}

export function hasUnsavedTabs() {
  for (const session of sessions.values()) {
    if (session.page && session.saveState !== "saved") return true;
  }
  return false;
}

export async function flushSave() {
  await sessionFor()?.flushSave();
}

function previewFromBlocks(blocks) {
  for (const b of blocks) {
    const text = (b.text || "").trim();
    if (text && b.type !== "divider") return text.slice(0, 180);
  }
  return "";
}

/* ---------------------------------------------------------------- history */
export function canUndo() {
  return Boolean(sessionFor()?.historyPast);
}

export function canRedo() {
  return Boolean(sessionFor()?.historyFuture);
}

export function undo() {
  sessionFor()?.undo();
}

export function redo() {
  sessionFor()?.redo();
}

/* ---------------------------------------------------------------- block editing */
export function updateBlockText(index, text) {
  sessionFor()?.updateBlockText(index, text);
}

export function updateBlockProps(index, props) {
  sessionFor()?.updateBlockProps(index, props);
}

export function addBlock(index, options) {
  return sessionFor()?.addBlock(index, options) || null;
}

export function removeBlock(index) {
  sessionFor()?.removeBlock(index);
}

// Replace a contiguous text range that may span several blocks. Cross-block
// selection uses this so the whole operation is a single undo step.
export function replaceBlockWith(index, items) {
  return sessionFor()?.replaceBlockWith(index, items) || null;
}

export function replaceBlockRange(startIndex, endIndex, text, options) {
  return sessionFor()?.replaceBlockRange(startIndex, endIndex, text, options) || null;
}

export function duplicateBlock(index) {
  return sessionFor()?.duplicateBlock(index) || null;
}

export function moveBlock(from, to) {
  sessionFor()?.moveBlock(from, to);
}

export function setBlockType(index, type) {
  sessionFor()?.setBlockType(index, type);
}

export function toggleBlockChecked(index) {
  sessionFor()?.toggleBlockChecked(index);
}

export function setBlocks(blocks) {
  sessionFor()?.setBlocks(blocks);
}

/* ---------------------------------------------------------------- page actions */
export function updateTitle(value) {
  sessionFor()?.updateTitle(value);
}

export function updatePageMeta(patch) {
  sessionFor()?.updatePageMeta(patch);
}

export async function togglePin(id) {
  const page = state.pages.find((p) => p.id === id);
  if (!page) return;
  try {
    await api.patchPage(id, { pinned: !page.pinned });
    page.pinned = !page.pinned;
    state.pages = [...state.pages].sort((a, b) => Number(b.pinned) - Number(a.pinned));
    toast(page.pinned ? t("toast.pinned") : t("toast.unpinned"), { timeout: 1600 });
  } catch (err) {
    toast(err.message, { type: "error" });
  }
}

export async function trashPage(id) {
  const session = sessionFor(id);
  const page = state.pages.find((p) => p.id === id) || session?.page;
  if (!page) return;
  try {
    await api.trashPage(id);
    state.pages = state.pages.filter((p) => p.id !== id);
    state.trash = [{ ...page, trashedAt: new Date().toISOString() }, ...state.trash];
    syncDailyId();
    if (session) await closeTab(id, { skipSave: true });
    toast(t("toast.trashed"), {
      action: { label: t("toast.undo"), run: () => restorePage(id) },
    });
  } catch (err) {
    toast(err.message, { type: "error" });
  }
}

export async function restorePage(id) {
  try {
    const page = await api.restorePage(id);
    state.trash = state.trash.filter((p) => p.id !== id);
    state.pages = [page, ...state.pages];
    syncDailyId();
    toast(t("toast.restored"));
  } catch (err) {
    toast(err.message, { type: "error" });
  }
}

export function deleteForever(id) {
  const page = state.trash.find((p) => p.id === id);
  askConfirm({
    title: t("confirm.deleteTitle"),
    message: t("confirm.deleteMessage", { title: page?.title || t("common.untitled") }),
    confirmLabel: t("confirm.deleteLabel"),
    checkbox: { label: t("confirm.deleteFiles"), checked: true },
    onConfirm: async ({ checked }) => {
      try {
        const result = await api.deletePage(id, { files: checked });
        state.trash = state.trash.filter((p) => p.id !== id);
        if (checked && result?.deletedFiles) {
          toast(t("toast.deletedFiles", { n: result.deletedFiles }));
        } else {
          toast(t("toast.deleted"));
        }
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    },
  });
}

export async function duplicatePage(id) {
  try {
    const detail = await api.duplicatePage(id);
    state.pages = [detail, ...state.pages];
    toast(t("toast.duplicated"), {
      action: { label: t("toast.open"), run: () => navigate(pagePath(detail.id)) },
    });
    return detail;
  } catch (err) {
    toast(err.message, { type: "error" });
    return null;
  }
}

export async function appendBlockRemote(pageId, block) {
  return api.appendBlock(pageId, block);
}

export async function quickJot(text, { pageId = "", tags = [] } = {}) {
  const clean = text.trim();
  if (!clean) return false;
  const targetId = pageId || ui.quickJotDest || state.dailyId || state.pages[0]?.id;
  if (!targetId) {
    toast(t("toast.noPage"), { type: "error" });
    return false;
  }
  try {
    const block = await api.appendBlock(targetId, { text: clean });
    const target = state.pages.find((p) => p.id === targetId);
    const targetSession = sessionFor(targetId);
    if (targetSession?.loaded && targetSession.page?.id === targetId) {
      targetSession.blocks.push(normalizeBlock(block));
      targetSession.markDirty();
    }
    if (target) {
      target.updatedAt = new Date().toISOString();
      target.preview = target.preview || clean;
    }
    if (tags.length) {
      const page = state.pages.find((p) => p.id === targetId);
      if (page) {
        const merged = Array.from(new Set([...(page.tags || []), ...tags]));
        api.patchPage(targetId, { tags: merged }).catch(() => {});
        page.tags = merged;
      }
    }
    toast(t("toast.jotted", { title: target?.title || t("common.untitled") }), {
      action: { label: t("toast.open"), run: () => navigate(pagePath(targetId)) },
    });
    return true;
  } catch (err) {
    toast(err.message, { type: "error" });
    return false;
  }
}

/* ---------------------------------------------------------------- search */
let searchSeq = 0;
export const runSearch = debounce(async (q) => {
  const query = q.trim();
  state.searchQuery = q;
  if (!query) {
    state.searchResults = [];
    state.searchLoading = false;
    return;
  }
  const seq = ++searchSeq;
  state.searchLoading = true;
  try {
    const data = await api.search(query);
    if (seq !== searchSeq) return;
    state.searchResults = data.results || [];
  } catch (err) {
    if (seq === searchSeq) state.searchResults = [];
  } finally {
    if (seq === searchSeq) state.searchLoading = false;
  }
}, 180);

/* ---------------------------------------------------------------- export + share */
export async function exportPage(id = state.page?.id) {
  if (!id) return;
  try {
    const res = await fetch(api.exportUrl(id));
    if (!res.ok) throw new Error(t("toast.exportFailed"));
    const md = await res.text();
    const name = (state.page?.title || "untitled").replace(/[\\/:*?"<>|]/g, "-");
    downloadText(`${name}.md`, md);
    toast(t("toast.exported"));
  } catch (err) {
    toast(err.message, { type: "error" });
  }
}

export async function sharePage() {
  const url = location.href;
  const ok = await copyText(url);
  toast(ok ? t("toast.linkCopied") : t("toast.linkCopyFailed"), {
    type: ok ? "success" : "error",
  });
}

export function openSettings(tab = "appearance") {
  ui.settingsTab = tab;
  ui.settingsOpen = true;
}

export function openQuickJot(seed = "") {
  if (state.page?.id) ui.quickJotDest = state.page.id;
  else if (!ui.quickJotDest) ui.quickJotDest = state.dailyId;
  ui.quickJotSeed = seed;
  ui.quickJotOpen = true;
}

/* ---------------------------------------------------------------- folders */
export async function createFolder(name) {
  const res = await api.createFolder(name);
  state.folders = [...state.folders, res.folder].sort((a, b) => a.position - b.position);
  toast(t("toast.folderCreated"));
  return res.folder;
}

export async function renameFolder(id, name) {
  const res = await api.renameFolder(id, name);
  state.folders = state.folders.map((f) => (f.id === id ? res.folder : f));
  toast(t("toast.folderRenamed"));
  return res.folder;
}

export async function deleteFolder(id) {
  await api.deleteFolder(id);
  state.folders = state.folders.filter((f) => f.id !== id);
  state.pages = state.pages.map((p) => (p.folderId === id ? { ...p, folderId: "" } : p));
  for (const tab of state.tabs) {
    if (tab.page?.folderId === id) tab.page.folderId = "";
  }
  toast(t("toast.folderDeleted"));
}

export async function movePageToFolder(pageId, folderId) {
  const updated = await api.patchPage(pageId, { folderId: folderId || "" });
  const session = sessionFor(pageId);
  if (session?.page?.id === pageId) Object.assign(session.page, updated);
  const listItem = state.pages.find((p) => p.id === pageId);
  if (listItem) Object.assign(listItem, updated);
  toast(t("toast.pageMoved"));
  return updated;
}

/* ---------------------------------------------------------------- realtime */
let eventSource = null;

async function handlePageRemoved(pageId, { notify = true } = {}) {
  const session = sessionFor(pageId);
  if (!session) return;
  const wasActive = state.activeTabId === pageId;
  await closeTab(pageId, { skipSave: true });
  if (notify && wasActive) toast(t("realtime.pageRemoved"), { type: "error" });
}

async function refreshPageFromRemote(pageId) {
  const session = sessionFor(pageId);
  if (!session || !session.loaded) return;
  if (session.saveState !== "saved") {
    toast(t("realtime.conflict"));
    return;
  }
  try {
    const detail = await api.page(pageId);
    if (!sessionFor(pageId)) return;
    session.applyDetail(detail);
    const listItem = state.pages.find((p) => p.id === pageId);
    if (listItem) {
      listItem.title = detail.title;
      listItem.preview = previewFromBlocks(session.blocks);
      listItem.updatedAt = detail.updatedAt;
    }
    if (state.activeTabId === pageId && router.state.name === "page" && router.state.id === pageId) {
      document.title = t("meta.pageTitle", { title: detail.title || t("common.untitled") });
    }
  } catch (err) {
    if (err.status === 404) {
      await handlePageRemoved(pageId);
    }
  }
}

export function installRealtime() {
  if (eventSource || typeof EventSource === "undefined") return;
  eventSource = new EventSource(`/api/events?clientId=${encodeURIComponent(clientId)}`);
  eventSource.addEventListener("open", () => {
    // Catch up on settings changed while this tab was disconnected.
    refreshPreferencesFromServer();
  });
  eventSource.addEventListener("update", async (event) => {
    let message;
    try {
      message = JSON.parse(event.data || "{}");
    } catch (err) {
      return;
    }
    if (message.clientId && message.clientId === clientId) return;
    if (message.type === "page.updated") {
      await refreshPageFromRemote(message.pageId);
    } else if (message.type === "page.removed") {
      await handlePageRemoved(message.pageId, { notify: true });
      await refreshLists();
    } else if (message.type === "lists") {
      await refreshLists();
    } else if (message.type === "preferences") {
      if (message.preferences && preferenceSavesPending === 0) {
        applyRemotePreferences(message.preferences);
      } else if (!message.preferences) {
        await refreshPreferencesFromServer();
      }
    }
  });
}

export function stopRealtime() {
  if (eventSource) {
    eventSource.close();
    eventSource = null;
  }
}

/* ---------------------------------------------------------------- account */
export function publicPageURL(page = state.page) {
  if (!page?.publicSlug || !state.user?.username) return "";
  return `${location.origin}/u/${encodeURIComponent(state.user.username)}/${encodeURIComponent(page.publicSlug)}`;
}

export async function setPagePublic(id, isPublic) {
  try {
    const updated = await api.patchPage(id, { isPublic });
    const session = sessionFor(id);
    if (session?.page?.id === id) Object.assign(session.page, updated);
    const listItem = state.pages.find((p) => p.id === id);
    if (listItem) Object.assign(listItem, updated);
    const link = publicPageURL(updated);
    if (isPublic && link) {
      toast(t("toast.pagePublic"), {
        action: {
          label: t("toast.copyLink"),
          run: async () => {
            const ok = await copyText(link);
            toast(ok ? t("toast.linkCopied") : t("toast.linkCopyFailed"), { type: ok ? "success" : "error" });
          },
        },
      });
    } else {
      toast(t("toast.pagePrivate"));
    }
    return updated;
  } catch (err) {
    toast(err.message, { type: "error" });
    return null;
  }
}

export async function logout() {
  try {
    await api.logout();
  } catch (err) {
    /* clear the client session anyway */
  }
  location.href = "/login";
}

export async function createAPIKey(name) {
  const result = await api.createAPIKey(name);
  toast(t("toast.apiKeyCreated"));
  return result;
}

export async function revokeAPIKey(id) {
  await api.revokeAPIKey(id);
  toast(t("toast.apiKeyRevoked"));
}

export async function saveAIConfig(payload) {
  const result = await api.saveAI(payload);
  toast(t("toast.aiSaved"));
  return result;
}

export async function runAIChat(payload) {
  const result = await api.aiChat(payload);
  state.aiUsage = result.usage || state.aiUsage;
  return result;
}

export function closeOverlays() {
  ui.paletteOpen = false;
  ui.quickJotOpen = false;
  ui.settingsOpen = false;
  ui.aiOpen = false;
  ui.newPageOpen = false;
  state.confirm = null;
  ui.mobileNavOpen = false;
  ui.iconPickerOpen = false;
}

/* keyboard shortcuts */
export function installShortcuts() {
  window.addEventListener("keydown", (event) => {
    const mod = event.metaKey || event.ctrlKey;
    if (mod && event.key.toLowerCase() === "k") {
      event.preventDefault();
      ui.paletteOpen = !ui.paletteOpen;
      ui.quickJotOpen = false;
      return;
    }
    if (mod && event.key.toLowerCase() === "j") {
      event.preventDefault();
      openQuickJot();
      return;
    }
    if (mod && event.key.toLowerCase() === "n") {
      event.preventDefault();
      openNewPage();
      return;
    }
    if (mod && event.key.toLowerCase() === "s") {
      event.preventDefault();
      saveNow();
      toast(t("toast.saved"), { timeout: 1400 });
      return;
    }
    if (mod && event.key.toLowerCase() === "z") {
      event.preventDefault();
      if (event.shiftKey) redo();
      else undo();
      return;
    }
    if (mod && event.key.toLowerCase() === "y") {
      event.preventDefault();
      redo();
      return;
    }
    if (event.key === "Escape") {
      if (ui.paletteOpen || ui.quickJotOpen || ui.settingsOpen || ui.aiOpen || ui.newPageOpen || state.confirm) {
        closeOverlays();
      }
    }
  });
}

export { uid };
