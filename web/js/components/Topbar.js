import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import { navigate, pagePath, router } from "../lib/router.js";
import { t } from "../lib/i18n.js";
import { formatTime } from "../lib/format.js";
import { copyText } from "../lib/clipboard.js";
import {
  state,
  ui,
  computedState,
  undo,
  redo,
  sharePage,
  exportPage,
  duplicatePage,
  trashPage,
  updatePageMeta,
  askConfirm,
  setPreference,
  setDailyPage,
  openNewPage,
  setPagePublic,
  publicPageURL,
  movePageToFolder,
  setPageTemplate,
  exportTemplate,
  toast,
} from "../store.js";

export default {
  name: "AppTopbar",
  components: { AppIcon },
  setup() {
    const canUndo = computedState.canUndo;
    const canRedo = computedState.canRedo;
    const menuOpen = ref(false);
    const menuRef = ref(null);
    const rootRef = ref(null);

    const routeLabel = computed(() => {
      switch (router.state.name) {
        case "page":
          return state.page?.title || t("common.untitled");
        case "folder": {
          const folder = state.folders.find((item) => item.id === router.state.id);
          return folder?.name || t("folder.notFound");
        }
        case "pages":
          return t("pages.title");
        case "files":
          return t("sidebar.files");
        case "stats":
          return t("sidebar.stats");
        case "templates":
          return t("sidebar.templates");
        case "trash":
          return t("sidebar.trash");
        case "admin":
          return t("sidebar.admin");
        case "search":
          return t("topbar.search");
        default:
          return t("sidebar.home");
      }
    });

    const isPage = computed(() => Boolean(state.page?.id));
    const isTemplate = computed(() => Boolean(state.page?.isTemplate));
    const isOwnTemplate = computed(
      () => isTemplate.value && state.page?.ownerId && state.page.ownerId === state.user?.id
    );
    const pinned = computed(() => Boolean(state.page?.pinned));
    const isDailyPage = computed(
      () => Boolean(state.page?.id) && state.preferences.dailyPageId === state.page.id
    );
    const isPublic = computed(() => Boolean(state.page?.isPublic));
    const publicLink = computed(() => publicPageURL(state.page));
    const currentFolder = computed(() => state.page?.folderId || "");
    const collapsed = computed(() => state.preferences.sidebarCollapsed);
    const saveLabel = computed(() => {
      if (state.saveState === "saving") return t("topbar.saving");
      if (state.saveState === "error") return t("topbar.saveFailed");
      return t("topbar.saved");
    });
    const saveIcon = computed(() => {
      if (state.saveState === "saving") return "loader";
      if (state.saveState === "error") return "alert";
      return "check-circle";
    });

    function toggleSidebar() {
      if (window.innerWidth <= 960) {
        ui.mobileNavOpen = !ui.mobileNavOpen;
      } else {
        setPreference("sidebarCollapsed", !collapsed.value);
      }
    }

    function closeMenu() {
      menuOpen.value = false;
    }

    function onDocumentPointer(event) {
      if (menuOpen.value && rootRef.value && !rootRef.value.contains(event.target)) closeMenu();
    }

    onMounted(() => document.addEventListener("pointerdown", onDocumentPointer));
    onBeforeUnmount(() => document.removeEventListener("pointerdown", onDocumentPointer));

    function togglePinCurrent() {
      if (!state.page) return;
      const next = !state.page.pinned;
      state.page.pinned = next;
      updatePageMeta({ pinned: next });
      closeMenu();
    }

    function toggleDailyCurrent() {
      closeMenu();
      if (!state.page || isTemplate.value) return;
      setDailyPage(isDailyPage.value ? "" : state.page.id);
    }

    async function duplicateCurrent() {
      closeMenu();
      const copy = await duplicatePage(state.page.id);
      if (copy) navigate(pagePath(copy.id));
    }

    function exportCurrent() {
      closeMenu();
      exportPage();
    }

    function trashCurrent() {
      closeMenu();
      askConfirm({
        title: t("topbar.trashTitle"),
        message: t("topbar.trashMessage", { title: state.page?.title || t("common.untitled") }),
        confirmLabel: t("topbar.trashConfirm"),
        danger: false,
        onConfirm: () => trashPage(state.page.id),
      });
    }

    function newPage() {
      closeMenu();
      openNewPage(router.state.name === "folder" ? router.state.id : state.page?.folderId || "");
    }

    async function togglePublicCurrent() {
      closeMenu();
      if (!state.page) return;
      await setPagePublic(state.page.id, !state.page.isPublic);
    }

    async function copyPublicLink() {
      closeMenu();
      if (!publicLink.value) return;
      const ok = await copyText(publicLink.value);
      toast(ok ? t("toast.linkCopied") : t("toast.linkCopyFailed"), { type: ok ? "success" : "error" });
    }

    async function changeFolder(folderId) {
      closeMenu();
      if (!state.page) return;
      try {
        await movePageToFolder(state.page.id, folderId);
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    function saveAsTemplate() {
      closeMenu();
      if (state.page) setPageTemplate(state.page.id, true);
    }

    function removeTemplate() {
      closeMenu();
      if (state.page) setPageTemplate(state.page.id, false);
    }

    function exportCurrentTemplate() {
      closeMenu();
      if (state.page) exportTemplate(state.page);
    }

    return {
      state,
      ui,
      router,
      menuOpen,
      menuRef,
      rootRef,
      routeLabel,
      isPage,
      isTemplate,
      isOwnTemplate,
      pinned,
      isDailyPage,
      isPublic,
      publicLink,
      currentFolder,
      collapsed,
      saveLabel,
      saveIcon,
      canUndo,
      canRedo,
      undo,
      redo,
      sharePage,
      toggleSidebar,
      closeMenu,
      togglePinCurrent,
      toggleDailyCurrent,
      duplicateCurrent,
      exportCurrent,
      trashCurrent,
      togglePublicCurrent,
      copyPublicLink,
      changeFolder,
      saveAsTemplate,
      removeTemplate,
      exportCurrentTemplate,
          navigate,
      newPage,
      computedState,
      t,
      formatTime,
    };
  },
  template: `
<header class="topbar">
  <div class="topbar__left">
    <button class="icon-btn sidebar-toggle mobile-only" type="button" :aria-label="t('topbar.openNav')" @click="toggleSidebar">
      <AppIcon name="menu" :size="17" />
    </button>
    <button class="icon-btn sidebar-toggle desktop-only" type="button" :aria-label="collapsed ? t('topbar.showSidebar') : t('topbar.hideSidebar')" @click="toggleSidebar">
      <AppIcon name="panel-left" :size="16" />
    </button>
    <nav class="crumbs" :aria-label="t('topbar.breadcrumb')">
      <button class="crumbs__item" type="button" @click="navigate('/')">
        {{ t('topbar.workspace') }}
      </button>
      <span class="crumbs__sep">/</span>
      <span class="crumbs__item crumbs__item--current truncate">{{ routeLabel }}</span>
    </nav>
  </div>

  <div class="topbar__right" ref="rootRef">
    <div class="plugin-slot" data-plugin-slot="topbar"></div>
    <template v-if="isPage">
      <span class="save-state" :class="{ 'save-state--saving': state.saveState === 'saving', 'save-state--error': state.saveState === 'error' }" :title="state.lastSavedAt ? t('topbar.lastSaved', { time: formatTime(state.lastSavedAt) }) : ''">
        <AppIcon :name="saveIcon" :class="{ spin: state.saveState === 'saving' }" :size="13" />
        <span>{{ saveLabel }}</span>
      </span>
      <span class="topbar__divider"></span>
      <button class="icon-btn desktop-only" type="button" :title="t('topbar.undo')" :disabled="!canUndo" @click="undo">
        <AppIcon name="undo" :size="16" />
      </button>
      <button class="icon-btn desktop-only" type="button" :title="t('topbar.redo')" :disabled="!canRedo" @click="redo">
        <AppIcon name="redo" :size="16" />
      </button>
      <span class="topbar__divider desktop-only"></span>
      <button class="icon-btn" type="button" :title="t('topbar.copyLink')" @click="sharePage">
        <AppIcon name="share" :size="16" />
      </button>
      <div class="menu-anchor" ref="menuRef">
        <button class="icon-btn" type="button" :title="t('topbar.more')" :aria-expanded="menuOpen" @click="menuOpen = !menuOpen">
          <AppIcon name="more-horizontal" :size="17" />
        </button>
        <div v-if="menuOpen" class="menu-pop">
          <div class="menu-pop__label">{{ t('topbar.pageMenu') }}</div>
          <label class="menu-folder">
            <span>{{ t('folder.moveTo') }}</span>
            <select :value="currentFolder" @change="changeFolder($event.target.value)">
              <option value="">{{ t('folder.unfiled') }}</option>
              <option v-for="folder in state.folders" :key="folder.id" :value="folder.id">{{ folder.name }}</option>
            </select>
          </label>
          <button class="menu-item" type="button" @click="togglePinCurrent">
            <AppIcon name="pin" :size="14" /> {{ pinned ? t('topbar.unpin') : t('topbar.pin') }}
          </button>
          <button v-if="!isTemplate" class="menu-item" type="button" @click="toggleDailyCurrent">
            <AppIcon name="calendar" :size="14" /> {{ isDailyPage ? t('topbar.unsetDaily') : t('topbar.setDaily') }}
          </button>
          <button class="menu-item" type="button" @click="duplicateCurrent">
            <AppIcon name="files" :size="14" /> {{ t('topbar.duplicate') }}
          </button>
          <button class="menu-item" type="button" @click="exportCurrent">
            <AppIcon name="download" :size="14" /> {{ t('topbar.export') }}
          </button>
          <button v-if="!isTemplate" class="menu-item" type="button" @click="saveAsTemplate">
            <AppIcon name="layout-template" :size="14" /> {{ t('topbar.saveAsTemplate') }}
          </button>
          <button v-else-if="isOwnTemplate" class="menu-item" type="button" @click="removeTemplate">
            <AppIcon name="layout-template" :size="14" /> {{ t('topbar.removeTemplate') }}
          </button>
          <button v-if="isTemplate" class="menu-item" type="button" @click="exportCurrentTemplate">
            <AppIcon name="download" :size="14" /> {{ t('topbar.exportTemplate') }}
          </button>
          <button class="menu-item" type="button" @click="togglePublicCurrent">
            <AppIcon name="eye" :size="14" /> {{ isPublic ? t('topbar.makePrivate') : t('topbar.makePublic') }}
          </button>
          <button v-if="isPublic" class="menu-item" type="button" @click="copyPublicLink">
            <AppIcon name="external-link" :size="14" /> {{ t('topbar.publicLink') }}
          </button>
          <button class="menu-item" type="button" @click="sharePage(); closeMenu()">
            <AppIcon name="link" :size="14" /> {{ t('topbar.copyLink') }}
          </button>
          <div class="menu-divider"></div>
          <button class="menu-item menu-item--danger" type="button" @click="trashCurrent">
            <AppIcon name="trash" :size="14" /> {{ t('topbar.trash') }}
          </button>
        </div>
      </div>
    </template>
    <template v-else>
      <button class="btn btn--primary btn--sm desktop-only" type="button" @click="newPage">
        <AppIcon name="plus" :size="13" /> {{ t('topbar.newPage') }}
      </button>
    </template>
  </div>
</header>
`,
};
