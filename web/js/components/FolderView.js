import { computed, ref } from "vue";
import AppIcon from "./Icon.js";
import { navigate, pagePath } from "../lib/router.js";
import { formatRelative, plural } from "../lib/format.js";
import { state, openNewPage } from "../store.js";
import { t } from "../lib/i18n.js";

const VIEW_STORAGE_KEY = "jotxt-folder-view";

function readStoredView() {
  try {
    return localStorage.getItem(VIEW_STORAGE_KEY);
  } catch (err) {
    return null;
  }
}

export default {
  name: "FolderView",
  components: { AppIcon },
  setup() {
    const viewMode = ref(readStoredView() === "list" ? "list" : "grid");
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

    function setView(mode) {
      viewMode.value = mode;
      try {
        localStorage.setItem(VIEW_STORAGE_KEY, mode);
      } catch (err) {
        /* storage may be unavailable in private or restricted contexts */
      }
    }

    return {
      state,
      folder,
      pages,
      viewMode,
      formatRelative,
      plural,
      openPage,
      newPage,
      goHome,
      setView,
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
        <div class="segmented folder-view__toggle" role="group" :aria-label="t('folder.layout')">
          <button
            type="button"
            :class="{ 'is-active': viewMode === 'grid' }"
            :aria-pressed="viewMode === 'grid'"
            :title="t('common.grid')"
            @click="setView('grid')"
          >
            <AppIcon name="layout-grid" :size="12" /> {{ t('common.grid') }}
          </button>
          <button
            type="button"
            :class="{ 'is-active': viewMode === 'list' }"
            :aria-pressed="viewMode === 'list'"
            :title="t('common.list')"
            @click="setView('list')"
          >
            <AppIcon name="list" :size="12" /> {{ t('common.list') }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="pages.length && viewMode === 'grid'" class="folder-grid">
      <button v-for="page in pages" :key="page.id" class="folder-card" type="button" @click="openPage(page.id)">
        <span class="folder-card__cover" :class="{ 'is-empty': !page.cover }">
          <img v-if="page.cover" :src="page.cover" alt="" loading="lazy" decoding="async">
          <span v-else class="folder-card__cover-icon">{{ page.icon || '◻' }}</span>
          <span v-if="page.cover" class="folder-card__icon">{{ page.icon || '◻' }}</span>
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

    <div v-else-if="pages.length" class="page-table folder-view__list">
      <button v-for="page in pages" :key="page.id" class="page-row" type="button" @click="openPage(page.id)">
        <span class="page-row__icon page-row__icon--cover">
          <img v-if="page.cover" :src="page.cover" alt="" loading="lazy" decoding="async">
          <template v-else>{{ page.icon || '◻' }}</template>
        </span>
        <span class="page-row__title">{{ page.title || t('common.untitled') }}</span>
        <AppIcon v-if="page.pinned" name="pin" :size="11" class="page-row__pin" />
        <span class="page-row__tags">
          <span v-for="tag in (page.tags || []).slice(0, 3)" :key="tag" class="page-row__tag">{{ tag }}</span>
        </span>
        <span class="page-row__time">{{ formatRelative(page.updatedAt) }}</span>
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
