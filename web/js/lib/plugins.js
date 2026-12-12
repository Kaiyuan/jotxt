import { markRaw, reactive, watch } from "vue";
import { request } from "./api.js";
import { navigate, router } from "./router.js";
import { locale } from "./i18n.js";
import {
  state,
  toast,
  refreshTemplates,
} from "../store.js";

// Browser-side plugin host. Plugins are plain ES modules loaded from
// /plugins/<id>/. They run with the same origin and session as the app, so the
// administrator should only install plugins they trust.
export const pluginState = reactive({
  loaded: false,
  plugins: [],
  commands: [],
  errors: [],
});

const registered = new Map();

function clone(value) {
  return value == null ? value : JSON.parse(JSON.stringify(value));
}

function emit(name, detail) {
  window.dispatchEvent(new CustomEvent(`jotxt:${name}`, { detail }));
}

function slot(name) {
  return document.querySelector(`[data-plugin-slot="${String(name).replace(/"/g, '\\"')}"]`);
}

function registerCommand(pluginId, command) {
  if (!command || !command.id || typeof command.run !== "function") {
    throw new Error("commands.register needs an id and a run function");
  }
  const id = `${pluginId}:${command.id}`;
  const item = markRaw({
    id,
    pluginId,
    title: command.title || command.id,
    description: command.description || "",
    icon: command.icon || "zap",
    keys: Array.isArray(command.keys) ? command.keys : [],
    run: command.run,
  });
  const existing = pluginState.commands.findIndex((entry) => entry.id === id);
  if (existing >= 0) pluginState.commands.splice(existing, 1, item);
  else pluginState.commands.push(item);
  return () => {
    const at = pluginState.commands.findIndex((entry) => entry.id === id);
    if (at >= 0) pluginState.commands.splice(at, 1);
  };
}

function mount(pluginId, name, node) {
  if (!node) return () => {};
  if (!(node instanceof Node)) {
    throw new Error("slots.mount needs a DOM node");
  }
  node.setAttribute("data-plugin", pluginId);
  let disposed = false;

  const attach = () => {
    if (disposed || node.isConnected) return true;
    const target = slot(name);
    if (!target) return false;
    target.appendChild(node);
    return true;
  };

  attach();
  // Slots may appear after workspace bootstrap, and Vue may replace the
  // surrounding conditional content on navigation. Re-attach when needed.
  const observer = new MutationObserver(() => {
    if (!disposed) attach();
  });
  observer.observe(document.body, { childList: true, subtree: true });

  return () => {
    disposed = true;
    observer.disconnect();
    node.remove();
  };
}

function onEvent(name, handler) {
  if (typeof handler !== "function") throw new Error("events.on needs a handler");
  const listener = (event) => handler(event.detail);
  window.addEventListener(`jotxt:${name}`, listener);
  return () => window.removeEventListener(`jotxt:${name}`, listener);
}

function pluginStorage(pluginId) {
  const prefix = `jotxt.plugin.${pluginId}.`;
  return {
    get(key, fallback = null) {
      try {
        const raw = localStorage.getItem(prefix + key);
        return raw == null ? fallback : JSON.parse(raw);
      } catch (err) {
        return fallback;
      }
    },
    set(key, value) {
      localStorage.setItem(prefix + key, JSON.stringify(value));
    },
    remove(key) {
      localStorage.removeItem(prefix + key);
    },
  };
}

function createApi(definition) {
  const id = definition.id;
  const manifest = definition.manifest || pluginState.plugins.find((item) => item.id === id) || {};
  return {
    apiVersion: 1,
    id,
    manifest,
    get user() {
      return clone(state.user);
    },
    get site() {
      return clone(state.site);
    },
    get locale() {
      return locale.value;
    },
    get version() {
      return state.meta?.version || "";
    },
    t(key, fallback) {
      return fallback ?? key;
    },
    toast,
    navigate,
    request,
    commands: {
      register: (command) => registerCommand(id, command),
    },
    slots: {
      mount: (name, node) => mount(id, name, node),
    },
    events: {
      on: onEvent,
    },
    pages: {
      list: () => clone(state.pages),
      get: (pageId) => request(`/pages/${encodeURIComponent(pageId)}`),
      create: (payload) => request("/pages", { method: "POST", body: payload }),
      saveBlocks: (pageId, blocks) =>
        request(`/pages/${encodeURIComponent(pageId)}/blocks`, { method: "PUT", body: { blocks } }),
      appendBlock: (pageId, block) =>
        request(`/pages/${encodeURIComponent(pageId)}/blocks`, { method: "POST", body: block }),
    },
    templates: {
      list: () => clone(state.templates),
      export: (templateId) => request(`/templates/${encodeURIComponent(templateId)}/export`),
      import: async (document) => {
        const page = await request("/templates/import", { method: "POST", body: document });
        await refreshTemplates();
        return page;
      },
    },
    storage: pluginStorage(id),
    ui: {
      button(label, onClick, options = {}) {
        const button = document.createElement("button");
        button.type = "button";
        button.className = options.className || "btn btn--ghost btn--sm plugin-button";
        button.textContent = label;
        if (onClick) button.addEventListener("click", onClick);
        return button;
      },
      element(tag, props = {}, children = []) {
        const node = document.createElement(tag);
        for (const [key, value] of Object.entries(props)) {
          if (key === "className") node.className = value;
          else if (key === "text") node.textContent = value;
          else if (key === "html") node.innerHTML = value;
          else if (key === "style" && value && typeof value === "object") Object.assign(node.style, value);
          else if (key === "dataset" && value && typeof value === "object") Object.assign(node.dataset, value);
          else if (key.startsWith("on") && typeof value === "function") node.addEventListener(key.slice(2).toLowerCase(), value);
          else if (value != null) node.setAttribute(key, String(value));
        }
        for (const child of [].concat(children)) {
          if (child != null) node.append(child instanceof Node ? child : document.createTextNode(String(child)));
        }
        return node;
      },
    },
    style(css) {
      const node = document.createElement("style");
      node.dataset.plugin = id;
      node.textContent = String(css || "");
      document.head.appendChild(node);
      return () => node.remove();
    },
  };
}

export function registerPlugin(definition) {
  if (!definition || !definition.id) throw new Error("registerPlugin needs an id");
  const id = String(definition.id);
  if (registered.has(id)) return registered.get(id);
  if (typeof definition.setup !== "function") {
    throw new Error(`plugin ${id} has no setup() function`);
  }
  const api = createApi({ ...definition, id });
  registered.set(id, api);
  try {
    const result = definition.setup(api);
    if (result && typeof result.catch === "function") {
      result.catch((err) => {
        console.error(`JOTXT plugin ${id} failed`, err);
        pluginState.errors.push({ id, message: String(err?.message || err) });
      });
    }
  } catch (err) {
    console.error(`JOTXT plugin ${id} failed`, err);
    pluginState.errors.push({ id, message: String(err?.message || err) });
  }
  return api;
}

if (typeof window !== "undefined") {
  window.JOTXT = window.JOTXT || {};
  window.JOTXT.apiVersion = 1;
  window.JOTXT.registerPlugin = registerPlugin;
}

let loadPromise = null;
let watchersInstalled = false;

function installWatchers() {
  if (watchersInstalled) return;
  watchersInstalled = true;
  watch(
    () => router.state.path,
    (to, from) => emit("route", { to, from, name: router.state.name })
  );
  watch(
    () => state.page?.id,
    (id) => {
      if (id) emit("page-open", { id, page: clone(state.page) });
    }
  );
  watch(
    () => state.saveState,
    (next, previous) => {
      if (previous === "saving" && next === "saved") {
        emit("page-saved", { id: state.page?.id, savedAt: state.lastSavedAt });
      }
    }
  );
}

export function loadPlugins() {
  if (loadPromise) return loadPromise;
  loadPromise = (async () => {
    installWatchers();
    let payload;
    try {
      payload = await request("/plugins");
    } catch (err) {
      pluginState.errors.push({ id: "*", message: String(err?.message || err) });
      pluginState.loaded = true;
      return;
    }
    pluginState.plugins = payload.plugins || [];
    for (const plugin of pluginState.plugins) {
      for (const href of plugin.styleUrls || []) {
        if (document.querySelector(`link[data-plugin="${plugin.id}"]`)) continue;
        const link = document.createElement("link");
        link.rel = "stylesheet";
        link.href = href;
        link.dataset.plugin = plugin.id;
        document.head.appendChild(link);
      }
      if (!plugin.mainUrl) continue;
      try {
        const url = `${plugin.mainUrl}?v=${encodeURIComponent(plugin.version || "1")}`;
        const module = await import(url);
        if (module?.default && !registered.has(plugin.id)) {
          registerPlugin({ ...module.default, id: plugin.id, manifest: plugin });
        }
      } catch (err) {
        console.error(`JOTXT plugin ${plugin.id} failed to load`, err);
        pluginState.errors.push({ id: plugin.id, message: String(err?.message || err) });
      }
    }
    pluginState.loaded = true;
  })();
  return loadPromise;
}
