import { computed, nextTick, onBeforeUnmount, onMounted, watch } from "vue";
import AppIcon from "./components/Icon.js";
import AppSidebar from "./components/Sidebar.js";
import AppTopbar from "./components/Topbar.js";
import HomeView from "./components/HomeView.js";
import FolderView from "./components/FolderView.js";
import FilesView from "./components/FilesView.js";
import PagesView from "./components/PagesView.js";
import StatsView from "./components/StatsView.js";
import EditorView from "./components/EditorView.js";
import TemplatesView from "./components/TemplatesView.js";
import TrashView from "./components/TrashView.js";
import AdminView from "./components/AdminView.js";
import CommandPalette from "./components/CommandPalette.js";
import QuickJot from "./components/QuickJot.js";
import AIModal from "./components/AIModal.js";
import SettingsModal from "./components/SettingsModal.js";
import ToastStack from "./components/ToastStack.js";
import ConfirmModal from "./components/ConfirmModal.js";
import NewPageModal from "./components/NewPageModal.js";
import { router, syncRoute, navigate } from "./lib/router.js";
import { loadPlugins } from "./lib/plugins.js";
import { t, locale } from "./lib/i18n.js";
import {
  state,
  ui,
  loadBootstrap,
  openPage,
  openNewPage,
  flushSave,
  initPreferences,
  installShortcuts,
  openQuickJot,
  saveNow,
  installRealtime,
  stopRealtime,
} from "./store.js";

export default {
  name: "JotxtApp",
  components: {
    AppIcon,
    AppSidebar,
    AppTopbar,
    HomeView,
    FolderView,
    FilesView,
    PagesView,
    StatsView,
    EditorView,
    TemplatesView,
    TrashView,
    AdminView,
    CommandPalette,
    QuickJot,
    AIModal,
    SettingsModal,
    ToastStack,
    ConfirmModal,
    NewPageModal,
  },
  setup() {
    const shellClass = computed(() => ({
      "is-collapsed": state.preferences.sidebarCollapsed,
      "is-mobile-open": ui.mobileNavOpen,
    }));

    const view = computed(() => {
      switch (router.state.name) {
        case "home":
          return "HomeView";
        case "folder":
          return "FolderView";
        case "pages":
          return "PagesView";
        case "files":
          return "FilesView";
        case "stats":
          return "StatsView";
        case "page":
          return "EditorView";
        case "templates":
          return "TemplatesView";
        case "trash":
          return "TrashView";
        case "admin":
          return "AdminView";
        default:
          return null;
      }
    });

    async function handleRouteChange() {
      ui.mobileNavOpen = false;
      const current = router.state;
      if (current.name === "admin" && state.user && state.user.role !== "admin") {
        navigate("/");
        return;
      }
      if (current.name === "page" && current.id) {
        await openPage(current.id);
      } else {
        await flushSave();
        state.page = null;
        state.blocks = [];
        state.pageError = "";
        state.pageLoading = false;
      }
      applyTitle();
      document.querySelector(".view")?.scrollTo({ top: 0 });
    }

    function applyTitle() {
      const current = router.state;
      if (current.name === "page") {
        document.title = state.page
          ? t("meta.pageTitle", { title: state.page.title || t("common.untitled") })
          : t("meta.page");
      } else if (current.name === "folder") {
        const folder = state.folders.find((item) => item.id === current.id);
        document.title = folder
          ? t("meta.pageTitle", { title: folder.name })
          : t("meta.home");
      } else if (current.name === "pages") {
        document.title = t("meta.pages");
      } else if (current.name === "files") {
        document.title = t("meta.files");
      } else if (current.name === "stats") {
        document.title = t("meta.stats");
      } else if (current.name === "templates") {
        document.title = t("meta.templates");
      } else if (current.name === "trash") {
        document.title = t("meta.trash");
      } else if (current.name === "admin") {
        document.title = t("meta.admin");
      } else {
        document.title = t("meta.home");
      }
    }

    watch(locale, () => applyTitle());

    let lastKey = "";
    watch(
      () => `${router.state.name}:${router.state.id}`,
      async (key) => {
        if (key === lastKey) return;
        lastKey = key;
        await handleRouteChange();
      }
    );

    function onPopState() {
      syncRoute();
    }

    function onVisibility() {
      if (document.visibilityState === "hidden") saveNow();
    }

    function onBeforeUnload(event) {
      if (state.saveState === "saving") {
        event.preventDefault();
        event.returnValue = "";
      }
    }

    function onResize() {
      if (window.innerWidth > 960) ui.mobileNavOpen = false;
    }

    function onGlobalKey(event) {
      if (event.key === "Escape" && ui.mobileNavOpen) ui.mobileNavOpen = false;
    }

    onMounted(async () => {
      initPreferences();
      installShortcuts();
      window.addEventListener("popstate", onPopState);
      window.addEventListener("resize", onResize);
      window.addEventListener("keydown", onGlobalKey);
      document.addEventListener("visibilitychange", onVisibility);
      window.addEventListener("beforeunload", onBeforeUnload);
      await loadBootstrap();
      lastKey = `${router.state.name}:${router.state.id}`;
      applyTitle();
      installRealtime();
      await nextTick();
      loadPlugins();
      const params = new URLSearchParams(location.search);
      if (params.get("jot") === "1") {
        openQuickJot();
        history.replaceState({}, "", location.pathname);
      } else if (params.get("new") === "1") {
        history.replaceState({}, "", location.pathname);
        openNewPage();
      }
    });

    onBeforeUnmount(() => {
      stopRealtime();
      window.removeEventListener("popstate", onPopState);
      window.removeEventListener("resize", onResize);
      window.removeEventListener("keydown", onGlobalKey);
      document.removeEventListener("visibilitychange", onVisibility);
      window.removeEventListener("beforeunload", onBeforeUnload);
    });

    return {
      state,
      ui,
      router,
      shellClass,
      view,
      navigate,
      syncRoute,
      t,
    };
  },
  template: `
<div v-if="!state.ready && !state.fatal" class="boot">
  <img src="/assets/brand/jotxt-symbol.svg" alt="">
  <span>{{ t('brand.tagline') }}</span>
</div>

<div v-else-if="state.fatal" class="boot boot--error">
  <img src="/assets/brand/jotxt-symbol.svg" alt="">
  <div style="text-align:center;max-width:24rem">
    <div style="font-size:1rem;font-weight:600;color:#171717;margin-bottom:.35rem">{{ t('boot.errorTitle') }}</div>
    <div style="font-size:.8rem;line-height:1.6;color:#7a7369">{{ state.fatal }}</div>
    <button class="btn" style="margin-top:1rem" type="button" @click="syncRoute(); $forceUpdate(); window.location.reload()">{{ t('boot.tryAgain') }}</button>
  </div>
</div>

<div v-else class="app-shell" :class="shellClass">
  <AppSidebar />
  <div v-if="ui.mobileNavOpen" class="scrim" @click="ui.mobileNavOpen = false"></div>

  <main class="main">
    <AppTopbar />
    <div v-if="!state.online" class="offline-banner">
      <AppIcon name="cloud-off" :size="13" /> {{ t('app.offline') }}
    </div>

    <component v-if="view" :is="view" class="view" :key="router.state.name + ':' + router.state.id" />

    <div v-else class="view">
      <div class="empty-state" style="height:100%;min-height:65vh">
        <img src="/assets/illustrations/not-found.svg" alt="">
        <h2>{{ t('app.notFoundTitle') }}</h2>
        <p>{{ t('app.notFoundBody') }}</p>
        <button class="btn" type="button" @click="navigate('/')">
          <AppIcon name="arrow-left" :size="13" /> {{ t('common.backWorkspace') }}
        </button>
      </div>
    </div>
  </main>

  <CommandPalette v-if="ui.paletteOpen" />
  <QuickJot v-if="ui.quickJotOpen" />
  <AIModal v-if="ui.aiOpen" />
  <SettingsModal v-if="ui.settingsOpen" />
  <NewPageModal v-if="ui.newPageOpen" />
  <ConfirmModal />
  <ToastStack />
</div>
`,
};
