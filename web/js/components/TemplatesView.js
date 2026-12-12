import { computed, ref } from "vue";
import AppIcon from "./Icon.js";
import {
  state,
  askConfirm,
  createFromTemplate,
  createPage,
  createTemplate,
  deleteUserTemplate,
  exportTemplate,
  importTemplateFile,
} from "../store.js";
import { navigate, pagePath } from "../lib/router.js";
import { plural } from "../lib/format.js";
import { t } from "../lib/i18n.js";
import { templateDescription, templateTitle } from "../lib/templates.js";

export default {
  name: "TemplatesView",
  components: { AppIcon },
  setup() {
    const filter = ref("all");
    const importInput = ref(null);
    const templates = computed(() => state.templates);
    const tags = computed(() => {
      const set = new Set();
      for (const tpl of templates.value) for (const tag of tpl.tags || []) set.add(tag);
      return Array.from(set);
    });
    const visible = computed(() =>
      filter.value === "all"
        ? templates.value
        : templates.value.filter((tpl) => (tpl.tags || []).includes(filter.value))
    );

    function description(tpl) {
      return templateDescription(tpl);
    }

    function isOwn(tpl) {
      return Boolean(tpl.ownerId && tpl.ownerId === state.user?.id);
    }

    async function use(tpl) {
      await createFromTemplate(tpl);
    }

    async function edit(tpl) {
      navigate(pagePath(tpl.id));
    }

    async function download(tpl) {
      await exportTemplate(tpl);
    }

    function remove(tpl) {
      askConfirm({
        title: t("templates.deleteTitle"),
        message: t("templates.deleteMessage", { title: templateTitle(tpl) }),
        confirmLabel: t("common.delete"),
        danger: true,
        onConfirm: () => deleteUserTemplate(tpl),
      });
    }

    async function blank() {
      try {
        await createPage({});
      } catch (err) {
        /* store toasts */
      }
    }

    async function newTemplate() {
      await createTemplate();
    }

    function chooseImport() {
      importInput.value?.click();
    }

    async function onImport(event) {
      const file = event.target.files?.[0];
      event.target.value = "";
      if (!file) return;
      const imported = await importTemplateFile(file);
      if (imported) filter.value = "all";
    }

    return {
      state,
      filter,
      importInput,
      tags,
      visible,
      description,
      isOwn,
      use,
      edit,
      download,
      remove,
      blank,
      newTemplate,
      chooseImport,
      onImport,
      templateTitle,
      plural,
      t,
    };
  },
  template: `
<div class="view gallery-page">
  <div class="gallery__inner">
    <div class="page-head">
      <div>
        <div class="page-head__eyebrow"><span class="dot dot--accent"></span> {{ t('templates.eyebrow') }}</div>
        <h1>{{ t('templates.title') }}</h1>
        <p>{{ t('templates.sub') }}</p>
      </div>
      <div class="page-head__actions">
        <input ref="importInput" type="file" accept=".json,application/json" class="sr-only" @change="onImport">
        <button class="btn btn--sm" type="button" @click="chooseImport">
          <AppIcon name="download" :size="13" /> {{ t('templates.import') }}
        </button>
        <button class="btn btn--sm" type="button" @click="newTemplate">
          <AppIcon name="layout-template" :size="13" /> {{ t('templates.new') }}
        </button>
        <button class="btn btn--primary btn--sm" type="button" @click="blank">
          <AppIcon name="plus" :size="13" /> {{ t('templates.blank') }}
        </button>
      </div>
    </div>

    <div style="display:flex;align-items:center;gap:.35rem;flex-wrap:wrap;margin-bottom:1.1rem">
      <button class="chip" :class="{ 'chip--accent': filter === 'all' }" type="button" @click="filter = 'all'">{{ t('templates.all') }}</button>
      <button v-for="tag in tags" :key="tag" class="chip" :class="{ 'chip--accent': filter === tag }" type="button" @click="filter = tag">
        {{ tag }}
      </button>
      <span style="margin-left:auto;font-size:.66rem;color:var(--faint)">{{ plural(visible.length, 'template') }}</span>
    </div>

    <div class="template-grid" v-if="visible.length">
      <article v-for="tpl in visible" :key="tpl.id" class="template-card">
        <button class="template-card__main" type="button" @click="use(tpl)">
          <span class="template-card__cover">
            <img :src="tpl.cover || '/assets/covers/cover-dawn.svg'" alt="" loading="lazy">
            <span class="template-card__icon">{{ tpl.icon || '◻' }}</span>
          </span>
          <span class="template-card__body">
            <span class="template-card__title">{{ templateTitle(tpl) }}</span>
            <span class="template-card__desc">{{ description(tpl) }}</span>
            <span class="template-card__meta">
              <span>{{ (tpl.tags || []).join(' · ') || t('common.template') }}</span>
              <span v-if="isOwn(tpl)" class="template-card__badge">{{ t('templates.mine') }}</span>
              <span v-else class="template-card__use"><AppIcon name="plus" :size="11" /> {{ t('templates.use') }}</span>
            </span>
          </span>
        </button>
        <div class="template-card__actions">
          <button class="template-card__action" type="button" @click="use(tpl)">
            <AppIcon name="plus" :size="11" /> {{ t('templates.use') }}
          </button>
          <button v-if="isOwn(tpl)" class="template-card__action" type="button" @click="edit(tpl)">
            <AppIcon name="edit-3" :size="11" /> {{ t('templates.edit') }}
          </button>
          <button class="template-card__action" type="button" @click="download(tpl)">
            <AppIcon name="download" :size="11" /> {{ t('templates.export') }}
          </button>
          <button v-if="isOwn(tpl)" class="template-card__action template-card__action--danger" type="button" @click="remove(tpl)">
            <AppIcon name="trash" :size="11" /> {{ t('templates.delete') }}
          </button>
        </div>
      </article>
    </div>

    <div v-else class="empty-state">
      <img src="/assets/illustrations/not-found.svg" alt="">
      <h2>{{ t('templates.noneTitle') }}</h2>
      <p>{{ t('templates.noneBody') }}</p>
      <button class="btn" type="button" @click="filter = 'all'">{{ t('templates.showAll') }}</button>
    </div>
  </div>
</div>
`,
};
