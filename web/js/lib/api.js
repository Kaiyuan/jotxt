const BASE = "/api";

function makeClientId() {
  try {
    const existing = sessionStorage.getItem("jotxt.clientId");
    if (existing) return existing;
    const id = crypto.randomUUID ? crypto.randomUUID() : `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
    sessionStorage.setItem("jotxt.clientId", id);
    return id;
  } catch (err) {
    return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
  }
}

export const clientId = makeClientId();

function cookie(name) {
  const match = document.cookie.match(new RegExp("(?:^|; )" + name.replace(/[.*+?^${}()|[\]\\]/g, "\\$&") + "=([^;]*)"));
  return match ? decodeURIComponent(match[1]) : "";
}

export async function request(path, options = {}) {
  const method = options.method || "GET";
  const opts = {
    credentials: "same-origin",
    headers: { Accept: "application/json", "X-Client-ID": clientId, ...(options.headers || {}) },
    ...options,
    method,
  };
  if (opts.body && typeof opts.body !== "string") {
    opts.headers = { ...opts.headers, "Content-Type": "application/json" };
    opts.body = JSON.stringify(opts.body);
  }
  if (!["GET", "HEAD", "OPTIONS"].includes(method.toUpperCase())) {
    const token = cookie("jotxt_csrf");
    if (token) opts.headers["X-CSRF-Token"] = token;
  }
  let res;
  try {
    res = await fetch(BASE + path, opts);
  } catch (err) {
    const error = new Error("Can’t reach the JOTXT server. Is it running?");
    error.offline = true;
    throw error;
  }
  const type = res.headers.get("content-type") || "";
  let payload = null;
  if (type.includes("application/json")) {
    payload = await res.json().catch(() => null);
  } else {
    payload = await res.text();
  }
  if (!res.ok) {
    if (res.status === 401 && location.pathname !== "/login" && location.pathname !== "/setup") {
      location.href = "/login";
    }
    const error = new Error(payload?.error || `Request failed (${res.status})`);
    error.status = res.status;
    throw error;
  }
  return payload;
}

async function postFile(path, file) {
  const data = new FormData();
  data.append("file", file);
  const token = cookie("jotxt_csrf");
  const headers = { "X-Client-ID": clientId, Accept: "application/json" };
  if (token) headers["X-CSRF-Token"] = token;
  const res = await fetch(BASE + path, {
    method: "POST",
    body: data,
    credentials: "same-origin",
    headers,
  });
  const payload = await res.json().catch(() => null);
  if (!res.ok) {
    const error = new Error(payload?.error || `Upload failed (${res.status})`);
    error.status = res.status;
    throw error;
  }
  return payload;
}

export const api = {
  status: () => request("/auth/status"),
  setup: (payload) => request("/setup", { method: "POST", body: payload }),
  login: (payload) => request("/auth/login", { method: "POST", body: payload }),
  register: (payload) => request("/auth/register", { method: "POST", body: payload }),
  logout: () => request("/auth/logout", { method: "POST" }),
  me: () => request("/me"),
  updateMe: (payload) => request("/me", { method: "PATCH", body: payload }),
  changePassword: (payload) => request("/me/password", { method: "POST", body: payload }),
  getPreferences: () => request("/me/preferences"),
  savePreferences: (preferences) => request("/me/preferences", { method: "PUT", body: preferences }),
  stats: () => request("/me/stats"),
  files: () => request("/me/files"),
  cleanupFiles: () => request("/me/files/cleanup", { method: "POST" }),
  exportNotesUrl: () => `${BASE}/me/export`,
  importNotes: (file) => postFile("/me/import", file),

  bootstrap: () => request("/bootstrap"),
  pages: (params = "") => request("/pages" + params),
  folders: () => request("/folders"),
  createFolder: (name) => request("/folders", { method: "POST", body: { name } }),
  renameFolder: (id, name) => request(`/folders/${encodeURIComponent(id)}`, { method: "PATCH", body: { name } }),
  deleteFolder: (id) => request(`/folders/${encodeURIComponent(id)}`, { method: "DELETE" }),
  page: (id) => request(`/pages/${encodeURIComponent(id)}`),
  createPage: (payload) => request("/pages", { method: "POST", body: payload }),
  patchPage: (id, payload) => request(`/pages/${encodeURIComponent(id)}`, { method: "PATCH", body: payload }),
  trashPage: (id) => request(`/pages/${encodeURIComponent(id)}`, { method: "DELETE" }),
  restorePage: (id) => request(`/pages/${encodeURIComponent(id)}/restore`, { method: "POST" }),
  deletePage: (id, { files = false } = {}) => request(`/pages/${encodeURIComponent(id)}/permanent${files ? "?files=1" : ""}`, { method: "DELETE" }),
  duplicatePage: (id) => request(`/pages/${encodeURIComponent(id)}/duplicate`, { method: "POST" }),
  saveBlocks: (id, blocks) => request(`/pages/${encodeURIComponent(id)}/blocks`, { method: "PUT", body: { blocks } }),
  appendBlock: (id, block) => request(`/pages/${encodeURIComponent(id)}/blocks`, { method: "POST", body: block }),
  templates: () => request("/templates"),
  importTemplate: (doc) => request("/templates/import", { method: "POST", body: doc }),
  exportTemplate: (id) => request(`/templates/${encodeURIComponent(id)}/export`),
  deleteTemplate: (id) => request(`/templates/${encodeURIComponent(id)}`, { method: "DELETE" }),
  plugins: () => request("/plugins"),
  search: (q) => request(`/search?q=${encodeURIComponent(q)}`),
  health: () => request("/health"),
  exportUrl: (id) => `${BASE}/pages/${encodeURIComponent(id)}/export`,

  apiKeys: () => request("/me/api-keys"),
  createAPIKey: (name) => request("/me/api-keys", { method: "POST", body: { name } }),
  revokeAPIKey: (id) => request(`/me/api-keys/${encodeURIComponent(id)}`, { method: "DELETE" }),
  upload: (file) => postFile("/uploads", file),
  attachment: (file) => postFile("/attachments", file),

  aiPresets: () => request("/ai/presets"),
  aiConfig: () => request("/me/ai"),
  saveAI: (payload) => request("/me/ai", { method: "PUT", body: payload }),
  testAI: () => request("/me/ai/test", { method: "POST" }),
  aiChat: (payload) => request("/ai/chat", { method: "POST", body: payload }),

  adminOverview: () => request("/admin/overview"),
  adminUsers: (q = "") => request(`/admin/users${q ? `?q=${encodeURIComponent(q)}` : ""}`),
  adminCreateUser: (payload) => request("/admin/users", { method: "POST", body: payload }),
  adminPatchUser: (id, payload) => request(`/admin/users/${encodeURIComponent(id)}`, { method: "PATCH", body: payload }),
  adminSetPassword: (id, password) => request(`/admin/users/${encodeURIComponent(id)}/password`, { method: "POST", body: { password } }),
  adminDeleteUser: (id) => request(`/admin/users/${encodeURIComponent(id)}`, { method: "DELETE" }),
  adminInvites: () => request("/admin/invites"),
  adminCreateInvite: (payload) => request("/admin/invites", { method: "POST", body: payload }),
  adminDeleteInvite: (id) => request(`/admin/invites/${encodeURIComponent(id)}`, { method: "DELETE" }),
  adminSettings: () => request("/admin/settings"),
  adminSaveSettings: (payload) => request("/admin/settings", { method: "PUT", body: payload }),
  adminTestEmail: (to) => request("/admin/settings/test-email", { method: "POST", body: { to } }),
  adminBackupUrl: () => `${BASE}/admin/backup`,
  adminPurgeTrash: () => request("/admin/purge-trash", { method: "POST" }),
  adminPages: (params = "") => request("/admin/pages" + params),
  adminDeletePage: (id) => request(`/admin/pages/${encodeURIComponent(id)}`, { method: "DELETE" }),
  adminAudit: (limit = 50) => request(`/admin/audit?limit=${limit}`),
  adminPlugins: () => request("/admin/plugins"),
  adminSetPlugin: (id, enabled) => request(`/admin/plugins/${encodeURIComponent(id)}`, { method: "PATCH", body: { enabled } }),
};
