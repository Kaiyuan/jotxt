import { computed, ref } from "vue";
import AppIcon from "./Icon.js";
import { state, createFromTemplate, createPage } from "../store.js";
import { plural } from "../lib/format.js";
import { t } from "../lib/i18n.js";

const DESCRIPTIONS = {
  "meeting notes": "templates.desc.meeting",
  "reading log": "templates.desc.reading",
  "weekly review": "templates.desc.weekly",
  "project brief": "templates.desc.project",
};

export default {
  name: "TemplatesView",
  components: { AppIcon },
  setup() {
    const filter = ref("all");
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
      const key = DESCRIPTIONS[(tpl.title || "").toLowerCase()];
      return key ? t(key) : tpl.preview || t("templates.fallback");
    }

    async function use(tpl) {
      await createFromTemplate(tpl);
    }

    async function blank() {
      try {
        await createPage({});
      } catch (err) {
        /* store toasts */
      }
    }

    return { state, filter, tags, visible, description, use, blank, plural, t };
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
      <button class="btn btn--primary" type="button" @click="blank">
        <AppIcon name="plus" :size="14" /> {{ t('templates.blank') }}
      </button>
    </div>

    <div style="display:flex;align-items:center;gap:.35rem;flex-wrap:wrap;margin-bottom:1.1rem">
      <button class="chip" :class="{ 'chip--accent': filter === 'all' }" type="button" @click="filter = 'all'">{{ t('templates.all') }}</button>
      <button v-for="tag in tags" :key="tag" class="chip" :class="{ 'chip--accent': filter === tag }" type="button" @click="filter = tag">
        {{ tag }}
      </button>
      <span style="margin-left:auto;font-size:.66rem;color:var(--faint)">{{ plural(visible.length, 'template') }}</span>
    </div>

    <div class="template-grid" v-if="visible.length">
      <button v-for="tpl in visible" :key="tpl.id" class="template-card" type="button" @click="use(tpl)">
        <span class="template-card__cover">
          <img :src="tpl.cover || '/assets/covers/cover-dawn.svg'" alt="" loading="lazy">
          <span class="template-card__icon">{{ tpl.icon || '◻' }}</span>
        </span>
        <span class="template-card__body">
          <span class="template-card__title">{{ tpl.title }}</span>
          <span class="template-card__desc">{{ description(tpl) }}</span>
          <span class="template-card__meta">
            <span>{{ (tpl.tags || []).join(' · ') || t('common.template') }}</span>
            <span class="template-card__use"><AppIcon name="plus" :size="11" /> {{ t('templates.use') }}</span>
          </span>
        </span>
      </button>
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
