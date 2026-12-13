import { computed } from "vue";
import AppIcon from "./Icon.js";
import { navigate, pagePath } from "../lib/router.js";
import { formatRelative, plural } from "../lib/format.js";
import { state, openNewPage } from "../store.js";
import { t } from "../lib/i18n.js";

export default {
  name: "FolderView",
  components: { AppIcon },
  setup() {
    const folder = computed(() => state.folders.find((item) => item.id === routerFolderId()));
    const pages = computed(() =>
      state.pages
        .filter((page) => page.folderId === routerFolderId())
        .sort((a, b) => {
          if (Boolean(a.pinned) !== Boolean(b.pinned)) return a.pinned ? -1 : 1;
          return new Date(b.updatedAt || 0) - new Date(a.updatedAt || 0);
        })
    );

    function routerFolderId() {
      return decodeURIComponent(location.pathname.split("/").filter(Boolean).pop() || "");
    }

    function openPage(id) {
      navigate(pagePath(id));
    }

    function newPage() {
      openNewPage(routerFolderId());
    }

    function goHome() {
      navigate("/");
    }

    return {
      state,
      folder,
      pages,
      formatRelative,
      plural,
      openPage,
      newPage,
      goHome,
      t,
    };
  },
  template: `
<div class="view folder-view">
  <div class="folder-view__inner">
    <div class="folder-view__head">
      <div class="folder-view__eyebrow"><AppIcon name="folder" :size="12" /> {{ t('folder.notes') }}</div>
      <div class="folder-view__title-row">
        <h1>{{ folder?.name || t('folder.notFound') }}</h1>
        <span class="chip">{{ plural(pages.length, 'page') }}</span>
      </div>
      <p>{{ t('folder.desc') }}</p>
      <div class="folder-view__actions">
        <button class="btn btn--primary btn--sm" type="button" @click="newPage">
          <AppIcon name="plus" :size="13" /> {{ t('folder.newNote') }}
        </button>
        <button class="btn btn--ghost btn--sm" type="button" @click="goHome">
          <AppIcon name="arrow-left" :size="13" /> {{ t('common.backHome') }}
        </button>
      </div>
    </div>

    <div v-if="pages.length" class="folder-grid">
      <button v-for="page in pages" :key="page.id" class="folder-card" type="button" @click="openPage(page.id)">
        <span class="folder-card__cover" :class="{ 'is-empty': !page.cover }">
          <img v-if="page.cover" :src="page.cover" alt="" loading="lazy" decoding="async">
          <span v-else class="folder-card__cover-icon">{{ page.icon || '◻' }}</span>
        </span>
        <span class="folder-card__body">
          <span class="folder-card__title">{{ page.title || t('common.untitled') }}</span>
          <span class="folder-card__preview">{{ page.preview || t('home.cardEmpty') }}</span>
          <span class="folder-card__meta">
            <span class="folder-card__tags">
              <span v-for="tag in (page.tags || []).slice(0, 3)" :key="tag">#{{ tag }}</span>
            </span>
            <span>{{ formatRelative(page.updatedAt) }}</span>
          </span>
        </span>
      </button>
    </div>

    <div v-else class="empty-state folder-view__empty">
      <AppIcon name="folder" :size="30" />
      <h2>{{ t('folder.noNotes') }}</h2>
      <button class="btn btn--primary btn--sm" type="button" @click="newPage">
        <AppIcon name="plus" :size="13" /> {{ t('folder.newNote') }}
      </button>
    </div>
  </div>
</div>
`,
};
