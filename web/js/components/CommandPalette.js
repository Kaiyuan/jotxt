import { computed, nextTick, onMounted, ref, watch } from "vue";
import AppIcon from "./Icon.js";
import { navigate, pagePath, router } from "../lib/router.js";
import { formatRelative, highlight, truncate, escapeHTML, plural } from "../lib/format.js";
import { t } from "../lib/i18n.js";
import { templateMeta } from "../lib/templates.js";
import { pluginState } from "../lib/plugins.js";
import {
  state,
  ui,
  runSearch,
  openNewPage,
  createFromTemplate,
  openQuickJot,
  openSettings,
  exportPage,
  cycleTheme,
} from "../store.js";

export default {
  name: "CommandPalette",
  components: { AppIcon },
  setup() {
    const query = ref("");
    const inputEl = ref(null);
    const active = ref(0);

    const actions = computed(() => {
      const list = [
        { id: "new", label: t("actions.new"), desc: t("actions.newDesc"), icon: "file-plus", run: () => openNewPage() },
        { id: "jot", label: t("actions.jot"), desc: t("actions.jotDesc"), icon: "zap", keys: ["⌘", "J"], run: () => openQuickJot() },
        { id: "templates", label: t("actions.templates"), desc: t("actions.templatesDesc"), icon: "layout-template", run: () => navigate("/templates") },
        { id: "theme", label: t("actions.theme"), desc: t("actions.themeDesc"), icon: "sun", run: () => cycleTheme() },
        { id: "settings", label: t("actions.settings"), desc: t("actions.settingsDesc"), icon: "settings", run: () => openSettings("appearance") },
        { id: "trash", label: t("actions.trash"), desc: t("actions.trashDesc"), icon: "trash", run: () => navigate("/trash") },
      ];
      if (state.page?.id) {
        list.splice(3, 0, {
          id: "export",
          label: t("actions.export"),
          desc: t("actions.exportDesc", { title: state.page.title || t("common.untitled") }),
          icon: "download",
          run: () => exportPage(),
        });
      }
      return list;
    });

    const searchItems = computed(() =>
      (state.searchResults || []).map((r) => ({
        id: r.page.id,
        type: "page",
        page: r.page,
        title: r.page.title || t("common.untitled"),
        desc: truncate(r.snippet || r.page.preview || t("palette.openPage"), 100),
        icon: r.page.icon || "◻",
        time: formatRelative(r.page.updatedAt),
        run: () => navigate(pagePath(r.page.id)),
      }))
    );

    const recentItems = computed(() =>
      [...state.pages]
        .sort((a, b) => new Date(b.updatedAt || 0) - new Date(a.updatedAt || 0))
        .slice(0, 5)
        .map((page) => ({
          id: page.id,
          type: "page",
          page,
          title: page.title || t("common.untitled"),
          desc: truncate(page.preview || t("palette.noPreview"), 100),
          icon: page.icon || "◻",
          time: formatRelative(page.updatedAt),
          run: () => navigate(pagePath(page.id)),
        }))
    );

    const templateItems = computed(() =>
      state.templates.slice(0, 6).map((tpl) => {
        const meta = templateMeta(tpl);
        return {
          id: tpl.id,
          type: "template",
          template: tpl,
          title: meta.title,
          desc: meta.description,
          icon: tpl.icon || "◻",
          run: () => createFromTemplate(tpl),
        };
      })
    );

    const actionItems = computed(() => {
      const q = query.value.trim().toLowerCase();
      return actions.value
        .filter((a) => !q || `${a.label} ${a.desc}`.toLowerCase().includes(q))
        .map((a) => ({
          ...a,
          type: "action",
          title: a.label,
          iconType: "svg",
          run: a.run,
        }));
    });

    const pluginItems = computed(() => {
      const q = query.value.trim().toLowerCase();
      return (pluginState.commands || [])
        .filter((command) => !q || `${command.title} ${command.description}`.toLowerCase().includes(q))
        .map((command) => ({
          id: command.id,
          type: "plugin",
          title: command.title,
          desc: command.description,
          icon: command.icon || "zap",
          iconType: "svg",
          keys: command.keys,
          run: async () => {
            try {
              await command.run({ user: state.user, page: state.page, apiVersion: 1 });
            } catch (err) {
              console.error(`JOTXT plugin command ${command.id} failed`, err);
            }
          },
        }));
    });

    const sections = computed(() => {
      const q = query.value.trim();
      if (!q) {
        return [
          { name: t("palette.recent"), items: recentItems.value },
          { name: t("palette.actions"), items: actionItems.value },
          { name: t("palette.plugins"), items: pluginItems.value },
          { name: t("palette.templates"), items: templateItems.value },
        ].filter((s) => s.items.length);
      }
      return [
        { name: t("palette.pages"), items: searchItems.value },
        { name: t("palette.actions"), items: actionItems.value },
        { name: t("palette.plugins"), items: pluginItems.value },
        { name: t("palette.templates"), items: templateItems.value.filter((tpl) => tpl.title.toLowerCase().includes(q.toLowerCase())) },
      ].filter((s) => s.items.length);
    });

    const flat = computed(() => sections.value.flatMap((s) => s.items));

    watch(flat, () => {
      if (active.value >= flat.value.length) active.value = Math.max(0, flat.value.length - 1);
    });

    function onQueryInput() {
      active.value = 0;
      runSearch(query.value);
    }

    function renderTitle(item) {
      if (item.type === "page" && query.value) return highlight(item.title, query.value);
      return escapeHTML(item.title || "");
    }

    function renderDesc(item) {
      if (item.type === "page" && query.value) return highlight(item.desc, query.value);
      return escapeHTML(item.desc || "");
    }

    function run(item) {
      if (!item) return;
      ui.paletteOpen = false;
      const result = item.run?.();
      if (result?.catch) result.catch(() => {});
    }

    function onKeydown(event) {
      if (event.key === "ArrowDown") {
        event.preventDefault();
        if (flat.value.length) active.value = (active.value + 1) % flat.value.length;
      } else if (event.key === "ArrowUp") {
        event.preventDefault();
        if (flat.value.length) active.value = (active.value - 1 + flat.value.length) % flat.value.length;
      } else if (event.key === "Enter") {
        event.preventDefault();
        run(flat.value[active.value]);
      } else if (event.key === "Escape") {
        event.preventDefault();
        ui.paletteOpen = false;
      }
    }

    onMounted(async () => {
      await nextTick();
      inputEl.value?.focus();
    });

    return {
      state,
      ui,
      query,
      inputEl,
      active,
      sections,
      flat,
      router,
      onQueryInput,
      run,
      onKeydown,
      highlight,
      truncate,
      formatRelative,
      plural,
      renderTitle,
      renderDesc,
      t,
    };
  },
  template: `
<div class="overlay overlay--top" @click.self="ui.paletteOpen = false">
  <div class="palette" role="dialog" aria-modal="true" :aria-label="t('palette.aria')">
    <div class="palette__search">
      <AppIcon name="search" :size="18" />
      <input
        ref="inputEl"
        v-model="query"
        class="palette__input"
        type="text"
        :placeholder="t('palette.placeholder')"
        autocomplete="off"
        spellcheck="false"
        @input="onQueryInput"
        @keydown="onKeydown"
      >
      <span class="kbd palette__esc">esc</span>
    </div>

    <div class="palette__results">
      <div v-if="state.searchLoading && query" style="padding:1rem;text-align:center;font-size:.7rem;color:var(--faint)">
        {{ t('palette.searching') }}
      </div>

      <div v-for="section in sections" :key="section.name" class="palette__group">
        <div class="palette__label">
          <span>{{ section.name }}</span>
          <span>{{ section.items.length }}</span>
        </div>
        <template v-for="item in section.items" :key="item.type + '-' + item.id">
          <button
            class="palette-item"
            :class="{ 'is-active': flat.indexOf(item) === active }"
            type="button"
            @mouseenter="active = flat.indexOf(item)"
            @click="run(item)"
          >
            <span class="palette-item__icon">
              <AppIcon v-if="item.iconType === 'svg'" :name="item.icon" :size="15" />
              <template v-else>{{ item.icon }}</template>
            </span>
            <span class="palette-item__copy">
              <span class="palette-item__title" v-html="renderTitle(item)"></span>
              <span class="palette-item__sub" v-html="renderDesc(item)"></span>
            </span>
            <span class="palette-item__meta" v-if="item.time">{{ item.time }}</span>
            <span class="palette-item__meta" v-else-if="item.keys">
              <kbd v-for="k in item.keys" :key="k" class="kbd">{{ k }}</kbd>
            </span>
            <span class="palette-item__meta" v-else-if="item.type === 'template'">
              <AppIcon name="plus" :size="13" />
            </span>
          </button>
        </template>
      </div>

      <div v-if="!sections.length" class="palette__empty">
        <img src="/assets/illustrations/not-found.svg" alt="">
        <p>{{ t('palette.noMatch', { query }) }}</p>
        <span>{{ t('palette.noMatchHint') }}</span>
      </div>
    </div>

    <div class="palette__foot">
      <span><kbd>↑</kbd><kbd>↓</kbd> {{ t('palette.navigate') }}</span>
      <span><kbd>↵</kbd> {{ t('palette.open') }}</span>
      <span><kbd>esc</kbd> {{ t('palette.close') }}</span>
      <span class="foot-right"><AppIcon name="search" :size="11" /> {{ t('palette.local') }} · {{ t('palette.indexed', { pages: plural(state.meta.pageCount || state.pages.length, 'page') }) }}</span>
    </div>
  </div>
</div>
`,
};
