import { computed, nextTick, ref } from "vue";
import AppIcon from "./Icon.js";
import { router, navigate, pagePath, folderPath } from "../lib/router.js";
import { t } from "../lib/i18n.js";
import { initials } from "../lib/format.js";
import {
  state,
  ui,
  computedState,
  openNewPage,
  createFolder,
  renameFolder,
  deleteFolder,
  movePageToFolder,
  setPreference,
  openSettings,
  openQuickJot,
  togglePin,
  logout,
  askConfirm,
  toast,
} from "../store.js";

export default {
  name: "AppSidebar",
  components: { AppIcon },
  setup() {
    const sortedPages = computed(() =>
      [...state.pages].sort((a, b) => {
        if (Boolean(a.pinned) !== Boolean(b.pinned)) return a.pinned ? -1 : 1;
        return new Date(b.updatedAt || 0) - new Date(a.updatedAt || 0);
      })
    );
    const isDark = computed(() => computedState.resolvedTheme.value === "dark");
    const dailyId = computed(() => state.dailyId);
    const collapsed = computed(() => state.preferences.sidebarCollapsed);
    const isAdmin = computed(() => state.user?.role === "admin");
    const repoUrl = "https://github.com/Kaiyuan/jotxt";
    const folders = computed(() => state.folders);
    const addingFolder = ref(false);
    const folderDraft = ref("");
    const folderInput = ref(null);
    const dragPageId = ref("");
    const dragOverFolder = ref(null);
    const folderClickTimers = new Map();

    const unfiledPages = computed(() => sortedPages.value.filter((p) => !p.folderId));
    const groups = computed(() => {
      const out = folders.value.map((folder) => ({
        type: "folder",
        id: folder.id,
        name: folder.name,
        pages: sortedPages.value.filter((p) => p.folderId === folder.id),
      }));
      out.push({ type: "unfiled", id: "", name: t("folder.unfiled"), pages: unfiledPages.value });
      return out;
    });

    function go(path) {
      navigate(path);
      ui.mobileNavOpen = false;
    }

    function openDoc(id) {
      if (router.state.name === "page" && router.state.id === id) {
        ui.mobileNavOpen = false;
        return;
      }
      go(pagePath(id));
    }

    function openDaily() {
      if (dailyId.value) openDoc(dailyId.value);
      else go("/");
    }

    function newPage() {
      ui.mobileNavOpen = false;
      openNewPage(state.page?.folderId || "");
    }

    function settings() {
      ui.mobileNavOpen = false;
      openSettings("appearance");
    }

    function isActivePage(id) {
      return router.state.name === "page" && router.state.id === id;
    }

    function folderStateKey(id) {
      return id || "__unfiled";
    }

    function isCollapsed(id) {
      const expanded = Array.isArray(state.preferences.expandedFolders)
        ? state.preferences.expandedFolders
        : [];
      return !expanded.includes(folderStateKey(id));
    }

    function toggleFolder(id) {
      const key = folderStateKey(id);
      const expanded = Array.isArray(state.preferences.expandedFolders)
        ? state.preferences.expandedFolders
        : [];
      const next = expanded.includes(key)
        ? expanded.filter((item) => item !== key)
        : [...expanded, key];
      setPreference("expandedFolders", next);
    }

    function folderClick(group) {
      if (group.type !== "folder") {
        toggleFolder(group.id);
        return;
      }
      const key = group.id;
      clearTimeout(folderClickTimers.get(key));
      folderClickTimers.set(
        key,
        setTimeout(() => {
          folderClickTimers.delete(key);
          toggleFolder(key);
        }, 200)
      );
    }

    function openFolder(group) {
      if (group.type !== "folder") return;
      clearTimeout(folderClickTimers.get(group.id));
      folderClickTimers.delete(group.id);
      go(folderPath(group.id));
    }

    async function startFolder() {
      addingFolder.value = true;
      await nextTick();
      folderInput.value?.focus();
    }

    function cancelFolder() {
      addingFolder.value = false;
      folderDraft.value = "";
    }

    async function commitFolder() {
      const name = folderDraft.value.trim();
      if (!name) {
        cancelFolder();
        return;
      }
      try {
        await createFolder(name);
        cancelFolder();
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function rename(folder) {
      const name = window.prompt(t("folder.renamePrompt"), folder.name);
      if (!name || name.trim() === folder.name) return;
      try {
        await renameFolder(folder.id, name.trim());
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    function remove(folder) {
      askConfirm({
        title: t("folder.deleteTitle"),
        message: t("folder.deleteMessage", { name: folder.name }),
        confirmLabel: t("folder.delete"),
        onConfirm: async () => {
          try {
            await deleteFolder(folder.id);
          } catch (err) {
            toast(err.message, { type: "error" });
          }
        },
      });
    }

    function startDrag(pageId, event) {
      dragPageId.value = pageId;
      if (event?.dataTransfer) {
        event.dataTransfer.effectAllowed = "move";
        event.dataTransfer.setData("text/plain", pageId);
      }
    }

    function endDrag() {
      dragPageId.value = "";
      dragOverFolder.value = null;
    }

    async function dropOnFolder(folderId, event) {
      const pageId =
        dragPageId.value ||
        event?.dataTransfer?.getData("text/plain") ||
        "";
      dragOverFolder.value = null;
      if (!pageId) return;
      try {
        await movePageToFolder(pageId, folderId);
      } catch (err) {
        toast(err.message, { type: "error" });
      } finally {
        dragPageId.value = "";
      }
    }

    return {
      state,
      ui,
      router,
      repoUrl,
      sortedPages,
      isDark,
      dailyId,
      collapsed,
      isAdmin,
      initials,
      folders,
      groups,
      addingFolder,
      folderDraft,
      folderInput,
      dragPageId,
      dragOverFolder,
      go,
      openDoc,
      openDaily,
      newPage,
      settings,
      isActivePage,
      isCollapsed,
      toggleFolder,
      folderClick,
      openFolder,
      startFolder,
      cancelFolder,
      commitFolder,
      rename,
      remove,
      startDrag,
      endDrag,
      dropOnFolder,
      openSettings,
      openQuickJot,
      togglePin,
      logout,
      t,
    };
  },
  template: `
<aside class="sidebar" :aria-label="t('sidebar.navAria')">
  <div class="sidebar__brand">
    <div class="brand-mark" aria-hidden="true">
      <img :src="isDark ? '/assets/icons/jotxt-icon-ivory-120.png' : '/assets/icons/jotxt-icon-charcoal-120.png'" alt="">
    </div>
    <div class="brand-copy">
      <span class="brand-name">JOTXT</span>
      <span class="brand-sub">{{ t('brand.sub') }}</span>
    </div>
  </div>

  <div class="sidebar__top">
    <button class="search-trigger" type="button" @click="ui.paletteOpen = true">
      <AppIcon name="search" :size="15" />
      <span>{{ t('sidebar.search') }}</span>
      <span class="kbd">⌘K</span>
    </button>
    <button class="new-page" type="button" @click="newPage">
      <AppIcon name="plus" :size="15" />
      <span>{{ t('sidebar.newPage') }}</span>
    </button>
  </div>

  <div class="sidebar__scroll">
    <nav class="nav-group" :aria-label="t('sidebar.workspaceAria')">
      <div class="nav-list">
        <button class="nav-item" :class="{ 'is-active': router.state.name === 'home' }" type="button" @click="go('/')">
          <AppIcon name="home" :size="16" />
          <span class="nav-item__label">{{ t('sidebar.home') }}</span>
        </button>
        <button class="nav-item" :class="{ 'is-active': isActivePage(dailyId) }" type="button" @click="openDaily" :disabled="!dailyId">
          <AppIcon name="calendar" :size="16" />
          <span class="nav-item__label">{{ t('sidebar.daily') }}</span>
          <span class="nav-item__badge" v-if="dailyId">{{ t('sidebar.today') }}</span>
        </button>
        <button class="nav-item" :class="{ 'is-active': router.state.name === 'stats' }" type="button" @click="go('/stats')">
          <AppIcon name="bar-chart" :size="16" />
          <span class="nav-item__label">{{ t('sidebar.stats') }}</span>
        </button>
        <button class="nav-item" :class="{ 'is-active': router.state.name === 'templates' }" type="button" @click="go('/templates')">
          <AppIcon name="layout-template" :size="16" />
          <span class="nav-item__label">{{ t('sidebar.templates') }}</span>
        </button>
        <button class="nav-item" :class="{ 'is-active': router.state.name === 'files' }" type="button" @click="go('/files')">
          <AppIcon name="hard-drive" :size="16" />
          <span class="nav-item__label">{{ t('sidebar.files') }}</span>
        </button>
        <button class="nav-item" :class="{ 'is-active': router.state.name === 'trash' }" type="button" @click="go('/trash')">
          <AppIcon name="trash" :size="16" />
          <span class="nav-item__label">{{ t('sidebar.trash') }}</span>
          <span class="nav-item__badge" v-if="state.trash.length">{{ state.trash.length }}</span>
        </button>
        <button v-if="isAdmin" class="nav-item" :class="{ 'is-active': router.state.name === 'admin' }" type="button" @click="go('/admin')">
          <AppIcon name="server" :size="16" />
          <span class="nav-item__label">{{ t('sidebar.admin') }}</span>
        </button>
      </div>
    </nav>

    <nav class="nav-group" :aria-label="t('sidebar.pagesAria')">
      <div class="section-label">
        <button
          class="section-label__link"
          :class="{ 'is-active': router.state.name === 'pages' }"
          type="button"
          :title="t('pages.title')"
          @click="go('/pages')"
        >
          {{ t('sidebar.pages') }}
        </button>
        <span class="section-label__actions">
          <button type="button" :title="t('folder.new')" @click="startFolder"><AppIcon name="folder" :size="13" /></button>
          <button type="button" :title="t('sidebar.newPage')" @click="newPage"><AppIcon name="plus" :size="13" /></button>
        </span>
      </div>

      <div v-if="addingFolder" class="folder-create">
        <AppIcon name="folder" :size="13" />
        <input
          ref="folderInput"
          v-model="folderDraft"
          maxlength="80"
          :placeholder="t('folder.newPlaceholder')"
          :aria-label="t('folder.new')"
          @keydown.enter.prevent="commitFolder"
          @keydown.esc.prevent="cancelFolder"
          @blur="commitFolder"
        >
      </div>

      <div
        v-for="group in groups"
        :key="group.type + ':' + group.id"
        class="folder-group"
        :class="{ 'is-drop-target': dragOverFolder === group.id }"
        @dragover.prevent="dragOverFolder = group.id"
        @dragleave.self="dragOverFolder = null"
        @drop.prevent="dropOnFolder(group.id, $event)"
      >
        <div
          class="folder-row"
          :class="{ 'is-active': router.state.name === 'folder' && router.state.id === group.id }"
          :title="group.type === 'folder' ? t('folder.openHint') : ''"
          @click="folderClick(group)"
          @dblclick="openFolder(group)"
        >
          <span class="folder-row__chevron">
            <AppIcon :name="isCollapsed(group.id) ? 'chevron-right' : 'chevron-down'" :size="11" />
          </span>
          <AppIcon :name="group.type === 'folder' ? 'folder' : 'files'" :size="13" class="folder-row__icon" />
          <span class="folder-row__name">{{ group.name }}</span>
          <span class="folder-row__count">{{ group.pages.length }}</span>
          <template v-if="group.type === 'folder'">
            <button class="folder-row__action" type="button" :title="t('folder.rename')" @click.stop="rename(group)">
              <AppIcon name="edit-3" :size="11" />
            </button>
            <button class="folder-row__action" type="button" :title="t('folder.delete')" @click.stop="remove(group)">
              <AppIcon name="trash" :size="11" />
            </button>
          </template>
        </div>

        <div v-if="!isCollapsed(group.id)" class="nav-list folder-pages">
          <div
            v-for="page in group.pages"
            :key="page.id"
            class="nav-item-wrap"
            draggable="true"
            @dragstart="startDrag(page.id, $event)"
            @dragend="endDrag"
          >
            <button class="nav-item" :class="{ 'is-active': isActivePage(page.id) }" type="button" @click="openDoc(page.id)">
              <span class="nav-item__emoji">{{ page.icon || '◻' }}</span>
              <span class="nav-item__label">{{ page.title || t('common.untitled') }}</span>
              <AppIcon v-if="page.pinned" name="pin" :size="12" class="nav-item__pin" />
            </button>
            <button class="nav-item__action" type="button" :title="page.pinned ? t('sidebar.unpin') : t('sidebar.pin')" @click.stop="togglePin(page.id)">
              <AppIcon name="pin" :size="12" />
            </button>
          </div>
          <div v-if="group.type === 'unfiled' && !group.pages.length && folders.length" class="sidebar__empty sidebar__empty--small">
            {{ t('folder.emptyUnfiled') }}
          </div>
        </div>
      </div>

      <div v-if="!sortedPages.length && !folders.length" class="sidebar__empty">
        {{ t('sidebar.empty') }}
      </div>
    </nav>
  </div>

  <div class="sidebar__footer">
    <div class="sidebar__user" v-if="state.user">
      <span class="sidebar__avatar">{{ initials(state.user.username) }}</span>
      <span class="sidebar__user-copy">
        <strong>{{ state.user.username }}</strong>
      </span>
      <button class="icon-btn sidebar__logout" type="button" :title="t('sidebar.logout')" @click="logout">
        <AppIcon name="log-out" :size="14" />
      </button>
    </div>
    <div class="sidebar__footer-actions">
      <a
        class="sidebar__repo"
        :href="repoUrl"
        target="_blank"
        rel="noopener noreferrer"
        :title="t('sidebar.github')"
        :aria-label="t('sidebar.github')"
      >
        <AppIcon name="github" :size="13" />
        <span class="version">v{{ state.meta.version }}</span>
      </a>
      <button class="icon-btn" type="button" :title="t('sidebar.settings')" @click="settings">
        <AppIcon name="settings" :size="15" />
      </button>
    </div>
  </div>
</aside>
`,
};
