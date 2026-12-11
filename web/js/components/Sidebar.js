import { computed } from "vue";
import AppIcon from "./Icon.js";
import { router, navigate, pagePath } from "../lib/router.js";
import { t } from "../lib/i18n.js";
import { plural, initials } from "../lib/format.js";
import {
  state,
  ui,
  computedState,
  createPage,
  openSettings,
  openQuickJot,
  togglePin,
  logout,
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

    async function newPage() {
      ui.mobileNavOpen = false;
      try {
        await createPage({});
      } catch (err) {
        /* store reports through toast */
      }
    }

    function settings() {
      ui.mobileNavOpen = false;
      openSettings("appearance");
    }

    function isActivePage(id) {
      return router.state.name === "page" && router.state.id === id;
    }

    return {
      state,
      ui,
      router,
      sortedPages,
      isDark,
      dailyId,
      collapsed,
      isAdmin,
      initials,
      logout,
      go,
      openDoc,
      openDaily,
      newPage,
      settings,
      isActivePage,
      openSettings,
      openQuickJot,
      togglePin,
      t,
      plural,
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
        <button class="nav-item" :class="{ 'is-active': router.state.name === 'templates' }" type="button" @click="go('/templates')">
          <AppIcon name="layout-template" :size="16" />
          <span class="nav-item__label">{{ t('sidebar.templates') }}</span>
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
        <span>{{ t('sidebar.pages') }}</span>
        <button type="button" :title="t('sidebar.newPage')" @click="newPage"><AppIcon name="plus" :size="13" /></button>
      </div>
      <div class="nav-list">
        <div v-for="page in sortedPages" :key="page.id" class="nav-item-wrap">
          <button class="nav-item" :class="{ 'is-active': isActivePage(page.id) }" type="button" @click="openDoc(page.id)">
            <span class="nav-item__emoji">{{ page.icon || '◻' }}</span>
            <span class="nav-item__label">{{ page.title || t('common.untitled') }}</span>
            <AppIcon v-if="page.pinned" name="pin" :size="12" class="nav-item__pin" />
          </button>
          <button class="nav-item__action" type="button" :title="page.pinned ? t('sidebar.unpin') : t('sidebar.pin')" @click.stop="togglePin(page.id)">
            <AppIcon name="pin" :size="12" />
          </button>
        </div>
        <div v-if="!sortedPages.length" class="sidebar__empty">
          {{ t('sidebar.empty') }}
        </div>
      </div>
    </nav>
  </div>

  <div class="sidebar__footer">
    <div class="sidebar__user" v-if="state.user">
      <span class="sidebar__avatar">{{ initials(state.user.username) }}</span>
      <span class="sidebar__user-copy">
        <strong>{{ state.user.username }}</strong>
        <small>{{ state.user.email }}</small>
      </span>
      <button class="icon-btn sidebar__logout" type="button" :title="t('sidebar.logout')" @click="logout">
        <AppIcon name="log-out" :size="14" />
      </button>
    </div>
    <div class="status-card">
      <div class="status-row">
        <span class="dot"></span>
        <span>{{ t('sidebar.synced') }}</span>
        <span class="chip" style="margin-left:auto">{{ state.meta.engine || 'SQLite' }}</span>
      </div>
      <div class="status-meta">
        <span>{{ plural(state.meta.pageCount || state.pages.length, 'page') }} · {{ plural(state.meta.wordCount || 0, 'word') }}</span>
        <span>{{ state.meta.database || 'jotxt.db' }}</span>
      </div>
    </div>
    <div class="sidebar__footer-actions">
      <span class="version">{{ t('common.selfHostedVersion', { version: state.meta.version || '1.2.0' }) }}</span>
      <button class="icon-btn" type="button" :title="t('sidebar.settings')" @click="settings">
        <AppIcon name="settings" :size="15" />
      </button>
    </div>
  </div>
</aside>
`,
};
