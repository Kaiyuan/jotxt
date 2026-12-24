/* JOTXT service worker: installable PWA plus an offline shell. */
"use strict";

const CACHE_NAME = "jotxt-static-v38";
const OFFLINE_URL = "/offline.html";

const PRECACHE = [
  OFFLINE_URL,
  "/manifest.webmanifest",
  "/css/tokens.css",
  "/css/base.css",
  "/css/app.css",
  "/css/admin.css",
  "/css/editor.css",
  "/css/overlays.css",
  "/css/auth.css",
  "/css/public.css",
  "/js/boot-theme.js",
  "/js/no-zoom.js",
  "/js/main.js",
  "/js/auth.js",
  "/js/public.js",
  "/js/public-code.js",
  "/js/App.js",
  "/js/store.js",
  "/js/lib/api.js",
  "/js/lib/attachments.js",
  "/js/lib/router.js",
  "/js/lib/format.js",
  "/js/lib/i18n.js",
  "/js/lib/i18n-extra.js",
  "/js/lib/templates.js",
  "/js/lib/blocks.js",
  "/js/lib/markdown.js",
  "/js/lib/paste.js",
  "/js/lib/caret.js",
  "/js/lib/inline-format.js",
  "/js/lib/cross-selection.js",
  "/js/lib/clipboard.js",
  "/js/lib/highlight.js",
  "/js/lib/plugins.js",
  "/js/components/Icon.js",
  "/js/components/Sidebar.js",
  "/js/components/Topbar.js",
  "/js/components/HomeView.js",
  "/js/components/FolderView.js",
  "/js/components/EditorView.js",
  "/js/components/NoteWorkspace.js",
  "/js/components/TemplatesView.js",
  "/js/components/TrashView.js",
  "/js/components/AdminView.js",
  "/js/components/CommandPalette.js",
  "/js/components/QuickJot.js",
  "/js/components/SettingsModal.js",
  "/js/components/SettingsAccount.js",
  "/js/components/SettingsAI.js",
  "/js/components/SettingsAPI.js",
  "/js/components/FileManager.js",
  "/js/components/FilesView.js",
  "/js/components/PagesView.js",
  "/js/components/StatsView.js",
  "/js/components/FileInsertModal.js",
  "/js/components/QuickPreview.js",
  "/js/components/AIModal.js",
  "/js/components/ToastStack.js",
  "/js/components/ConfirmModal.js",
  "/js/components/SlashMenu.js",
  "/js/components/BlockRow.js",
  "/js/components/WebClip.js",
  "/js/components/NewPageModal.js",
  "/vendor/vue.esm-browser.prod.js",
  "/assets/fonts/InterVariable.woff2",
  "/assets/brand/jotxt-symbol.svg",
  "/assets/covers/cover-dawn.svg",
  "/assets/covers/cover-sand.svg",
  "/assets/covers/cover-graphite.svg",
  "/assets/covers/cover-forest.svg",
  "/assets/covers/cover-ocean.svg",
  "/assets/covers/cover-clay.svg",
  "/assets/illustrations/empty-page.svg",
  "/assets/illustrations/not-found.svg",
  "/assets/icons/jotxt-icon-charcoal-120.png",
  "/assets/icons/jotxt-icon-ivory-120.png",
  "/assets/icons/jotxt-icon-charcoal-192.png",
  "/assets/icons/jotxt-icon-charcoal-512.png",
  "/assets/icons/maskable-512.png",
  "/assets/icons/apple-touch-icon.png",
];

self.addEventListener("install", (event) => {
  event.waitUntil((async () => {
    const cache = await caches.open(CACHE_NAME);
    await Promise.allSettled(
      PRECACHE.map(async (url) => {
        try {
          const response = await fetch(url, { cache: "reload", credentials: "same-origin" });
          if (response.ok) await cache.put(url, response);
        } catch (err) {
          /* one missing asset must not block the whole install */
        }
      })
    );
    await self.skipWaiting();
  })());
});

self.addEventListener("activate", (event) => {
  event.waitUntil((async () => {
    const keys = await caches.keys();
    await Promise.all(
      keys.filter((key) => key.startsWith("jotxt-") && key !== CACHE_NAME).map((key) => caches.delete(key))
    );
    await self.clients.claim();
  })());
});

function isStatic(pathname) {
  return (
    pathname.startsWith("/css/") ||
    pathname.startsWith("/js/") ||
    pathname.startsWith("/vendor/") ||
    pathname.startsWith("/assets/") ||
    pathname.startsWith("/media/") ||
    pathname === "/manifest.webmanifest" ||
    pathname === OFFLINE_URL
  );
}

async function networkFirst(request, cache, fallback, cacheResponse = true) {
  try {
    const response = await fetch(request);
    if (response && response.ok && cacheResponse) {
      cache.put(request, response.clone()).catch(() => {});
    }
    return response;
  } catch (err) {
    const cached = await cache.match(request);
    if (cached) return cached;
    if (fallback) return fallback();
    throw err;
  }
}

self.addEventListener("fetch", (event) => {
  const request = event.request;
  if (request.method !== "GET") return;

  const url = new URL(request.url);
  if (url.origin !== self.location.origin) return;
  if (url.pathname.startsWith("/api/")) return;
  if (url.pathname === "/sw.js") return;

  event.respondWith((async () => {
    const cache = await caches.open(CACHE_NAME);

    if (request.mode === "navigate") {
      return networkFirst(request, cache, async () => {
        const offline = await cache.match(OFFLINE_URL);
        return offline || new Response(
          "<!doctype html><meta charset=utf-8><title>JOTXT offline</title><body style=\"font-family:system-ui;padding:2rem\"><h1>JOTXT is offline</h1><p>Reconnect to continue.</p></body>",
          { status: 503, headers: { "Content-Type": "text/html; charset=utf-8" } }
        );
      }, false);
    }

    if (isStatic(url.pathname)) {
      return networkFirst(request, cache);
    }
    return fetch(request);
  })());
});
