import { computed, nextTick, ref, watch } from "vue";
import AppIcon from "./Icon.js";
import { navigate, pagePath } from "../lib/router.js";
import { greeting, formatLongDate, formatRelative, todayEyebrow, plural } from "../lib/format.js";
import { t } from "../lib/i18n.js";
import { templateTitle } from "../lib/templates.js";
import {
  state,
  createPage,
  createFromTemplate,
  openNewPage,
  quickJot,
  openQuickJot,
} from "../store.js";

export default {
  name: "HomeView",
  components: { AppIcon },
  setup() {
    const note = ref("");
    const noteEl = ref(null);
    const showAll = ref(false);
    const dest = ref(state.dailyId || state.pages[0]?.id || "");

    const sorted = computed(() =>
      [...state.pages].sort((a, b) => new Date(b.updatedAt || 0) - new Date(a.updatedAt || 0))
    );
    const recents = computed(() => sorted.value.slice(0, 3));
    const tablePages = computed(() => (showAll.value ? sorted.value : sorted.value.slice(0, 6)));
    const templates = computed(() => state.templates.slice(0, 3));
    const daily = computed(() => state.pages.find((p) => p.id === dest.value));
    const dateLine = computed(() => todayEyebrow());
    let lastDailyId = state.dailyId;
    watch(
      () => state.dailyId,
      (id) => {
        if (id && dest.value === lastDailyId) dest.value = id;
        lastDailyId = id;
      }
    );

    function autoGrow() {
      const el = noteEl.value;
      if (!el) return;
      el.style.height = "auto";
      el.style.height = Math.min(el.scrollHeight, 190) + "px";
    }

    async function submitNote(createNew = false) {
      const text = note.value.trim();
      if (!text) {
        noteEl.value?.focus();
        return;
      }
      if (createNew) {
        const lines = text.split("\n");
        const title = lines[0].slice(0, 80);
        const body = lines.slice(1).join("\n").trim();
        note.value = "";
        autoGrow();
        try {
          await createPage({ title, note: body });
        } catch (err) {
          /* store toasts */
        }
        return;
      }
      const ok = await quickJot(text, { pageId: dest.value });
      if (ok) {
        note.value = "";
        await nextTick();
        autoGrow();
      }
    }

    function openPage(id) {
      navigate(pagePath(id));
    }

    function openDaily() {
      if (state.dailyId) openPage(state.dailyId);
    }

    function newPage() {
      openNewPage();
    }

    return {
      state,
      note,
      noteEl,
      dest,
      showAll,
      sorted,
      recents,
      tablePages,
      templates,
      daily,
      dateLine,
      greeting,
      formatLongDate,
      formatRelative,
      plural,
      autoGrow,
      submitNote,
      openPage,
      openDaily,
      newPage,
      createFromTemplate,
      templateTitle,
      openQuickJot,
      navigate,
      t,
    };
  },
  template: `
<div class="view home">
  <div class="home__inner">
    <div class="home__eyebrow">
      <span class="dot"></span>
      <span>{{ dateLine }}</span>
      <span style="opacity:.5">·</span>
      <span>{{ t('home.localFirst') }}</span>
    </div>

    <h1 class="home__title">{{ greeting() }}{{ t('home.greetingEnd') }}</h1>
    <p class="home__sub">{{ t('home.sub') }}</p>

    <div class="composer">
      <textarea
        ref="noteEl"
        v-model="note"
        class="composer__input"
        rows="2"
        :placeholder="t('home.composer')"
        :aria-label="t('jot.aria')"
        @input="autoGrow"
        @keydown.enter.exact.prevent="submitNote(false)"
        @keydown.meta.enter.prevent="submitNote(true)"
        @keydown.ctrl.enter.prevent="submitNote(true)"
      ></textarea>
      <div class="composer__foot">
        <label class="composer__dest">
          <AppIcon name="corner-down-left" :size="12" />
          <span>{{ t('home.to') }}</span>
          <select v-model="dest" :aria-label="t('jot.destination')">
            <option v-for="page in sorted" :key="page.id" :value="page.id">{{ page.title || t('common.untitled') }}</option>
          </select>
        </label>
        <span class="composer__hint">
          <kbd>↵</kbd> {{ t('home.save') }}
          <span>·</span>
          <kbd>⌘↵</kbd> {{ t('home.newPage') }}
        </span>
        <button class="btn btn--ghost btn--sm" type="button" @click="submitNote(true)" :title="t('home.asPage')">
          <AppIcon name="file-plus" :size="13" /> {{ t('home.asPage') }}
        </button>
        <button class="btn btn--primary btn--sm" type="button" @click="submitNote(false)" :disabled="!note.trim()">
          <AppIcon name="plus" :size="13" /> {{ t('home.jot') }}
        </button>
      </div>
    </div>

    <section class="home__section" aria-labelledby="jump-heading">
      <div class="section-head">
        <div>
          <h2 id="jump-heading">{{ t('home.jump') }}</h2>
          <p>{{ t('home.jumpSub') }}</p>
        </div>
        <button class="link" type="button" @click="openDaily">
          {{ t('home.daily') }} <AppIcon name="arrow-right" :size="12" />
        </button>
      </div>

      <div class="recents" v-if="recents.length">
        <button
          v-for="(page, index) in recents"
          :key="page.id"
          class="recent-card"
          :class="{ 'recent-card--featured': index === 0 }"
          type="button"
          @click="openPage(page.id)"
        >
          <span class="recent-card__cover" :class="{ 'is-empty': !page.cover }">
            <img v-if="page.cover" :src="page.cover" alt="" loading="lazy" decoding="async">
            <span v-else class="recent-card__cover-icon">{{ page.icon || '◻' }}</span>
            <span v-if="page.cover" class="recent-card__icon">{{ page.icon || '◻' }}</span>
          </span>
          <span class="recent-card__body">
            <span class="recent-card__title">{{ page.title || t('common.untitled') }}</span>
            <span class="recent-card__date">{{ formatRelative(page.updatedAt) }}</span>
            <span class="recent-card__preview">{{ page.preview || t('home.cardEmpty') }}</span>
            <span class="recent-card__foot">
              <span>{{ (page.tags || []).join(' · ') || t('common.noTags') }}</span>
              <span class="recent-card__arrow"><AppIcon name="arrow-up-right" :size="13" /></span>
            </span>
          </span>
        </button>
      </div>
      <div v-else class="empty-state" style="padding:2rem 1rem">
        <h2>{{ t('home.emptyTitle') }}</h2>
        <p>{{ t('home.emptyBody') }}</p>
      </div>
    </section>

    <section class="home__section" aria-labelledby="templates-heading">
      <div class="section-head">
        <div>
          <h2 id="templates-heading">{{ t('home.templates') }}</h2>
          <p>{{ t('home.templatesSub') }}</p>
        </div>
        <button class="link" type="button" @click="navigate('/templates')">
          {{ t('home.browseAll') }} <AppIcon name="arrow-right" :size="12" />
        </button>
      </div>
      <div class="template-strip">
        <button v-for="tpl in templates" :key="tpl.id" class="template-mini" type="button" @click="createFromTemplate(tpl)">
          <span class="template-mini__cover">
            <img :src="tpl.cover || '/assets/covers/cover-dawn.svg'" alt="" loading="lazy">
          </span>
          <span class="template-mini__body">
            <span class="template-mini__icon">{{ tpl.icon || '◻' }}</span>
            <span class="template-mini__name">{{ templateTitle(tpl) }}</span>
            <AppIcon name="plus" :size="13" style="margin-left:auto;color:var(--faint)" />
          </span>
        </button>
      </div>
    </section>

    <section class="home__section" aria-labelledby="pages-heading">
      <div class="section-head">
        <div>
          <h2 id="pages-heading">{{ t('home.allPages') }}</h2>
          <p>{{ t('home.pageCount', { pages: plural(state.pages.length, 'page') }) }}</p>
        </div>
        <button class="link" type="button" @click="showAll = !showAll">
          {{ showAll ? t('home.showLess') : t('home.viewAll') }} <AppIcon :name="showAll ? 'chevron-up' : 'arrow-right'" :size="12" />
        </button>
      </div>
      <div class="page-table">
        <button v-for="page in tablePages" :key="page.id" class="page-row" type="button" @click="openPage(page.id)">
          <span class="page-row__icon page-row__icon--cover">
            <img v-if="page.cover" :src="page.cover" alt="" loading="lazy" decoding="async">
            <template v-else>{{ page.icon || '◻' }}</template>
          </span>
          <span class="page-row__title">{{ page.title || t('common.untitled') }}</span>
          <AppIcon v-if="page.pinned" name="pin" :size="11" class="page-row__pin" />
          <span class="page-row__tags">
            <span v-for="tag in (page.tags || []).slice(0,2)" :key="tag" class="page-row__tag">{{ tag }}</span>
          </span>
          <span class="page-row__time">{{ formatRelative(page.updatedAt) }}</span>
        </button>
        <div v-if="!tablePages.length" class="sidebar__empty">{{ t('home.noPages') }}</div>
      </div>
    </section>
  </div>
</div>
`,
};
