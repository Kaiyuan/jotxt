import { reactive } from "vue";

const state = reactive({
  name: "home",
  id: "",
  path: "/",
  query: new URLSearchParams(),
});

function parse(pathname = location.pathname, search = location.search) {
  const path = pathname.replace(/\/+$/, "") || "/";
  const query = new URLSearchParams(search);
  if (path === "/" || path === "") {
    return { name: "home", id: "", path: "/", query };
  }
  let m = path.match(/^\/p\/([^/]+)$/);
  if (m) {
    return { name: "page", id: decodeURIComponent(m[1]), path, query };
  }
  let folder = path.match(/^\/folders\/([^/]+)$/);
  if (folder) {
    return { name: "folder", id: decodeURIComponent(folder[1]), path, query };
  }
  if (path === "/pages") return { name: "pages", id: "", path, query };
  if (path === "/templates") return { name: "templates", id: "", path, query };
  if (path === "/stats") return { name: "stats", id: "", path, query };
  if (path === "/files") return { name: "files", id: "", path, query };
  if (path === "/trash") return { name: "trash", id: "", path, query };
  if (path === "/admin") return { name: "admin", id: "", path, query };
  if (path === "/search") return { name: "search", id: "", path, query };
  return { name: "notfound", id: "", path, query };
}

export function syncRoute() {
  const next = parse();
  Object.assign(state, next);
}

export function navigate(path, { replace = false } = {}) {
  if (path === state.path) {
    syncRoute();
    return;
  }
  if (replace) history.replaceState({}, "", path);
  else history.pushState({}, "", path);
  syncRoute();
}

export function pagePath(id) {
  return `/p/${encodeURIComponent(id)}`;
}

export function folderPath(id) {
  return `/folders/${encodeURIComponent(id)}`;
}

syncRoute();

export const router = {
  state,
  syncRoute,
  navigate,
  pagePath,
  folderPath,
};
