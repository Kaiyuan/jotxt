import { computed, nextTick, onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import { t } from "../lib/i18n.js";
import { plural } from "../lib/format.js";
import { templateMeta } from "../lib/templates.js";
import {
  state,
  ui,
  closeNewPage,
  createPage,
  createFromTemplate,
} from "../store.js";

export default {
  name: "NewPageModal",
  components: { AppIcon },
  setup() {
    const query = ref("");
    const filter = ref("all");
    const busy = ref(false);
    const folder = ref(ui.newPageFolder || "");
    const searchEl = ref(null);

    const entries = computed(() =>
      state.templates.map((template) => {
        const meta = templateMeta(template);
        return {
          template,
          title: meta.title,
          description: meta.description,
          search: `${meta.title} ${meta.description} ${template.title || ""} ${(template.tags || []).join(" ")}`.toLowerCase(),
        };
      })
    );

    const tags = computed(() => {
      const set = new Set();
      for (const template of state.templates) {
        for (const tag of template.tags || []) set.add(tag);
      }
      return Array.from(set);
    });

    const visible = computed(() => {
      const q = query.value.trim().toLowerCase();
      return entries.value.filter((entry) => {
        if (filter.value !== "all" && !(entry.template.tags || []).includes(filter.value)) return false;
        return !q || entry.search.includes(q);
      });
    });

    async function selectBlank() {
      if (busy.value) return;
      busy.value = true;
      try {
        await createPage({ folderId: folder.value });
        closeNewPage();
      } catch (err) {
        /* the store reports the error through a toast */
      } finally {
        busy.value = false;
      }
    }

    async function selectTemplate(entry) {
      if (busy.value || !entry) return;
      busy.value = true;
      try {
        const detail = await createFromTemplate(entry.template, {
          folderId: folder.value,
          title: entry.title,
        });
        if (detail) closeNewPage();
      } finally {
        busy.value = false;
      }
    }

    function onKeydown(event) {
      if (event.key === "Escape") {
        event.preventDefault();
        closeNewPage();
      } else if (event.key === "Enter" && visible.value.length && query.value.trim()) {
        event.preventDefault();
        selectTemplate(visible.value[0]);
      }
    }

    onMounted(async () => {
      await nextTick();
      searchEl.value?.focus();
    });

    return {
      state,
      ui,
      query,
      filter,
      busy,
      folder,
      searchEl,
      tags,
      visible,
      selectBlank,
      selectTemplate,
      onKeydown,
      closeNewPage,
      plural,
      t,
    };
  },
  template: `
<div class="overlay overlay--center" @click.self="closeNewPage">
  <div class="modal modal--wide newpage" role="dialog" aria-modal="true" :aria-label="t('newPage.title')">
    <div class="modal__head">
      <div class="modal__head-copy">
        <div class="modal__eyebrow"><AppIcon name="file-plus" :size="12" /> {{ t('newPage.eyebrow') }}</div>
        <h2 class="modal__title">{{ t('newPage.title') }}</h2>
        <p class="modal__sub">{{ t('newPage.sub') }}</p>
      </div>
      <button class="icon-btn modal__close" type="button" :aria-label="t('common.close')" @click="closeNewPage">
        <AppIcon name="x" :size="16" />
      </button>
    </div>

    <div class="modal__body newpage__body">
      <div class="newpage__toolbar">
        <label class="newpage__search">
          <AppIcon name="search" :size="14" />
          <input
            ref="searchEl"
            v-model="query"
            type="search"
            :placeholder="t('newPage.search')"
            autocomplete="off"
            spellcheck="false"
            @keydown="onKeydown"
          >
        </label>
        <div class="newpage__tags">
          <button class="chip" :class="{ 'chip--accent': filter === 'all' }" type="button" @click="filter = 'all'">{{ t('templates.all') }}</button>
          <button v-for="tag in tags" :key="tag" class="chip" :class="{ 'chip--accent': filter === tag }" type="button" @click="filter = tag">{{ tag }}</button>
        </div>
      </div>

      <div class="newpage__grid">
        <button class="newpage-card newpage-card--blank" type="button" :disabled="busy" @click="selectBlank">
          <span class="newpage-card__blank"><AppIcon name="file-plus" :size="20" /></span>
          <span class="newpage-card__body">
            <span class="newpage-card__title">{{ t('templates.blank') }}</span>
            <span class="newpage-card__desc">{{ t('newPage.blankDesc') }}</span>
          </span>
          <span class="newpage-card__use">{{ t('newPage.create') }}</span>
        </button>

        <button
          v-for="entry in visible"
          :key="entry.template.id"
          class="newpage-card"
          type="button"
          :disabled="busy"
          @click="selectTemplate(entry)"
        >
          <span class="newpage-card__cover">
            <img :src="entry.template.cover || '/assets/covers/cover-dawn.svg'" alt="" loading="lazy">
            <span class="newpage-card__emoji">{{ entry.template.icon || '◻' }}</span>
          </span>
          <span class="newpage-card__body">
            <span class="newpage-card__title">{{ entry.title }}</span>
            <span class="newpage-card__desc">{{ entry.description }}</span>
            <span class="newpage-card__tags">{{ (entry.template.tags || []).join(' · ') }}</span>
          </span>
        </button>
      </div>

      <p v-if="!visible.length" class="newpage__empty">{{ t('newPage.none') }}</p>
    </div>

    <div class="modal__foot">
      <label class="newpage__folder">
        <span>{{ t('newPage.folder') }}</span>
        <select v-model="folder">
          <option value="">{{ t('newPage.noFolder') }}</option>
          <option v-for="item in state.folders" :key="item.id" :value="item.id">{{ item.name }}</option>
        </select>
      </label>
      <span class="modal__foot-hint">
        <AppIcon :name="busy ? 'loader' : 'check-circle'" :size="12" />
        {{ busy ? t('newPage.creating') : plural(visible.length, 'template') }}
      </span>
    </div>
  </div>
</div>
`,
};
