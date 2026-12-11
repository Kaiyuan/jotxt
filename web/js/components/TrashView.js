import AppIcon from "./Icon.js";
import { state, restorePage, deleteForever } from "../store.js";
import { navigate } from "../lib/router.js";
import { formatRelative, plural } from "../lib/format.js";
import { t } from "../lib/i18n.js";

export default {
  name: "TrashView",
  components: { AppIcon },
  setup() {
    return { state, restorePage, deleteForever, formatRelative, plural, navigate, t };
  },
  template: `
<div class="view gallery-page">
  <div class="gallery__inner">
    <div class="page-head">
      <div>
        <div class="page-head__eyebrow"><span class="dot dot--muted"></span> {{ t('trash.eyebrow') }}</div>
        <h1>{{ t('trash.title') }}</h1>
        <p>{{ t('trash.sub') }}</p>
      </div>
      <span class="chip">{{ plural(state.trash.length, 'page') }}</span>
    </div>

    <div v-if="state.trash.length" class="trash-list">
      <div v-for="page in state.trash" :key="page.id" class="trash-row">
        <span class="trash-row__icon">{{ page.icon || '◻' }}</span>
        <div class="trash-row__main">
          <div class="trash-row__title">{{ page.title || t('common.untitled') }}</div>
          <div class="trash-row__meta">{{ t('trash.deleted', { time: formatRelative(page.trashedAt) }) }} · {{ (page.tags || []).join(' · ') || t('common.noTags') }}</div>
        </div>
        <div class="trash-row__actions">
          <button class="btn btn--ghost btn--sm" type="button" @click="restorePage(page.id)">
            <AppIcon name="rotate-ccw" :size="13" /> {{ t('trash.restore') }}
          </button>
          <button class="icon-btn" type="button" :title="t('trash.deleteForever')" @click="deleteForever(page.id)">
            <AppIcon name="trash" :size="15" />
          </button>
        </div>
      </div>
    </div>

    <div v-else class="empty-state">
      <img src="/assets/illustrations/empty-page.svg" alt="">
      <h2>{{ t('trash.emptyTitle') }}</h2>
      <p>{{ t('trash.emptyBody') }}</p>
      <button class="btn" type="button" @click="navigate('/')">
        {{ t('trash.back') }}
      </button>
    </div>
  </div>
</div>
`,
};
