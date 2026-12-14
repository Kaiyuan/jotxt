import { computed, ref } from "vue";
import AppIcon from "./Icon.js";
import { navigate, pagePath, folderPath } from "../lib/router.js";
import { formatRelative, plural } from "../lib/format.js";
import { state, movePageToFolder, openNewPage, toast } from "../store.js";
import { t } from "../lib/i18n.js";

export default {
  name: "PagesView",
  components: { AppIcon },
  setup() {
    const dragPageId = ref("");
    const dragOverFolder = ref(null);

    const sortedPages = computed(() =>
      [...state.pages].sort((a, b) => {
        if (Boolean(a.pinned) !== Boolean(b.pinned)) return a.pinned ? -1 : 1;
        return new Date(b.updatedAt || 0) - new Date(a.updatedAt || 0);
      })
    );
    const folders = computed(() => state.folders);
    const folderCounts = computed(() => {
      const counts = {};
      for (const page of state.pages) {
        if (!page.folderId) continue;
        counts[page.folderId] = (counts[page.folderId] || 0) + 1;
      }
      return counts;
    });
    const unfiledCount = computed(() => state.pages.filter((page) => !page.folderId).length);

    function openPage(id) {
      navigate(pagePath(id));
    }

    function openFolder(id) {
      if (id) navigate(folderPath(id));
    }

    function newPage() {
      openNewPage("");
    }

    function folderName(id) {
      if (!id) return t("folder.unfiled");
      return state.folders.find((folder) => folder.id === id)?.name || t("folder.unfiled");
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
      dragPageId.value = "";
      try {
        await movePageToFolder(pageId, folderId);
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function moveFromSelect(pageId, event) {
      const folderId = event.target.value || "";
      try {
        await movePageToFolder(pageId, folderId);
      } catch (err) {
        const page = state.pages.find((item) => item.id === pageId);
        event.target.value = page?.folderId || "";
        toast(err.message, { type: "error" });
      }
    }

    return {
      state,
      dragPageId,
      dragOverFolder,
      sortedPages,
      folders,
      folderCounts,
      unfiledCount,
      openPage,
      openFolder,
      newPage,
      folderName,
      startDrag,
      endDrag,
      dropOnFolder,
      moveFromSelect,
      formatRelative,
      plural,
      t,
    };
  },
  template: `
<div class="view pages-view">
  <div class="pages-view__inner">
    <div class="folder-view__eyebrow"><AppIcon name="files" :size="12" /> {{ t('pages.eyebrow') }}</div>
    <div class="folder-view__title-row">
      <h1>{{ t('pages.title') }}</h1>
      <span class="chip">{{ plural(state.pages.length, 'page') }}</span>
    </div>
    <p class="pages-view__desc">{{ t('pages.desc') }}</p>
    <div class="pages-view__actions">
      <button class="btn btn--primary btn--sm" type="button" @click="newPage">
        <AppIcon name="plus" :size="13" /> {{ t('folder.newNote') }}
      </button>
    </div>

    <section class="pages-folders" :aria-label="t('pages.folders')">
      <div class="pages-section-head">
        <div>
          <h2>{{ t('pages.folders') }}</h2>
          <p>{{ t('pages.foldersHint') }}</p>
        </div>
      </div>
      <div v-if="folders.length" class="pages-folder-grid">
        <button
          v-for="folder in folders"
          :key="folder.id"
          class="pages-folder-card"
          :class="{ 'is-drop-target': dragOverFolder === folder.id }"
          type="button"
          :title="t('folder.openHint')"
          @click="openFolder(folder.id)"
          @dragover.prevent="dragOverFolder = folder.id"
          @dragleave.self="dragOverFolder = null"
          @drop.prevent.stop="dropOnFolder(folder.id, $event)"
        >
          <span class="pages-folder-card__icon"><AppIcon name="folder" :size="16" /></span>
          <span class="pages-folder-card__copy">
            <strong>{{ folder.name }}</strong>
            <small>{{ plural(folderCounts[folder.id] || 0, 'page') }}</small>
          </span>
          <AppIcon name="chevron-right" :size="13" class="pages-folder-card__arrow" />
        </button>
      </div>
      <p v-else class="pages-folders__empty">{{ t('pages.noFolders') }}</p>
    </section>

    <section class="pages-notes" :aria-label="t('pages.allNotes')">
      <div class="pages-section-head">
        <div>
          <h2>{{ t('pages.allNotes') }}</h2>
          <p>{{ t('pages.notesHint', { unfiled: plural(unfiledCount, 'page') }) }}</p>
        </div>
      </div>
      <div v-if="sortedPages.length" class="page-table pages-table">
        <div
          v-for="page in sortedPages"
          :key="page.id"
          class="pages-row"
          :class="{ 'is-dragging': dragPageId === page.id }"
          draggable="true"
          @dragstart="startDrag(page.id, $event)"
          @dragend="endDrag"
        >
          <span class="pages-row__grip" aria-hidden="true"><AppIcon name="grip" :size="13" /></span>
          <button class="pages-row__open" type="button" @click="openPage(page.id)">
            <span class="page-row__icon page-row__icon--cover">
              <img v-if="page.cover" :src="page.cover" alt="" loading="lazy" decoding="async">
              <template v-else>{{ page.icon || '◻' }}</template>
            </span>
            <span class="pages-row__body">
              <span class="pages-row__title-line">
                <span class="pages-row__title">{{ page.title || t('common.untitled') }}</span>
                <AppIcon v-if="page.pinned" name="pin" :size="11" class="page-row__pin" />
                <span v-if="page.id === state.dailyId" class="pages-row__badge">
                  <AppIcon name="calendar" :size="10" /> {{ t('pages.daily') }}
                </span>
              </span>
              <span class="pages-row__meta">
                <span class="pages-row__folder">{{ folderName(page.folderId) }}</span>
                <span v-for="tag in (page.tags || []).slice(0, 3)" :key="tag" class="page-row__tag">#{{ tag }}</span>
                <span class="pages-row__time">{{ formatRelative(page.updatedAt) }}</span>
              </span>
            </span>
          </button>
          <label class="pages-row__move" :title="t('pages.moveTo')">
            <span class="sr-only">{{ t('pages.moveTo') }}</span>
            <select
              :value="page.folderId || ''"
              :aria-label="t('pages.moveTo')"
              draggable="false"
              @change="moveFromSelect(page.id, $event)"
              @click.stop
            >
              <option value="">{{ t('folder.unfiled') }}</option>
              <option v-for="folder in folders" :key="folder.id" :value="folder.id">{{ folder.name }}</option>
            </select>
            <AppIcon name="chevron-down" :size="11" />
          </label>
        </div>
      </div>
      <div v-else class="empty-state pages-empty">
        <AppIcon name="files" :size="28" />
        <h2>{{ t('pages.noPages') }}</h2>
        <button class="btn btn--primary btn--sm" type="button" @click="newPage">
          <AppIcon name="plus" :size="13" /> {{ t('folder.newNote') }}
        </button>
      </div>
    </section>
  </div>
</div>
`,
};
