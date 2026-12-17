import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import EditorView from "./EditorView.js";
import { navigate, pagePath } from "../lib/router.js";
import { t } from "../lib/i18n.js";
import { state, closeTab, openNewPage } from "../store.js";

const SPLIT_QUERY = "(min-width: 1180px)";

export default {
  name: "NoteWorkspace",
  components: { AppIcon, EditorView },
  setup() {
    const wide = ref(false);
    let mediaQuery = null;

    const tabs = computed(() => state.tabs);
    const maxPanes = computed(() => ([1, 2, 3, 4].includes(Number(state.preferences.maxPanes)) ? Number(state.preferences.maxPanes) : 2));
    const isSplit = computed(() => wide.value && maxPanes.value > 1 && tabs.value.length > 1);
    const activeTab = computed(() => tabs.value.find((tab) => tab.id === state.activeTabId) || null);
    const visibleTabs = computed(() => {
      if (!isSplit.value) {
        const active = activeTab.value;
        return active ? [active] : tabs.value.slice(0, 1);
      }
      return paneWindow(tabs.value, state.activeTabId, maxPanes.value);
    });

    function paneWindow(list, activeId, limit) {
      if (list.length <= limit) return list;
      let index = list.findIndex((tab) => tab.id === activeId);
      if (index < 0) index = 0;
      let start = index - Math.floor((limit - 1) / 2);
      start = Math.max(0, Math.min(start, list.length - limit));
      return list.slice(start, start + limit);
    }

    function syncWidth(event) {
      if (typeof event?.matches === "boolean") wide.value = event.matches;
      else wide.value = window.innerWidth >= 1180;
    }

    function onResize() {
      wide.value = window.innerWidth >= 1180;
    }

    function tabTitle(tab) {
      const listed = state.pages.find((page) => page.id === tab.id) || state.templates.find((tpl) => tpl.id === tab.id);
      return tab.page?.title || listed?.title || t("common.untitled");
    }

    function tabIcon(tab) {
      const listed = state.pages.find((page) => page.id === tab.id) || state.templates.find((tpl) => tpl.id === tab.id);
      return tab.page?.icon || listed?.icon || "◻";
    }

    function saveLabel(tab) {
      if (tab.saveState === "saving") return t("topbar.saving");
      if (tab.saveState === "error") return t("topbar.saveFailed");
      return t("topbar.saved");
    }

    function activate(id) {
      if (state.activeTabId === id) return;
      navigate(pagePath(id), { replace: true });
    }

    function onPanePointer(event, id) {
      const target = event.target instanceof Element ? event.target : null;
      if (target?.closest("[data-pane-no-activate]")) return;
      if (state.activeTabId !== id) navigate(pagePath(id), { replace: true });
    }

    function onPaneFocus(event, id) {
      const target = event.target instanceof Element ? event.target : null;
      if (target?.closest("[data-pane-no-activate]")) return;
      if (state.activeTabId !== id) navigate(pagePath(id), { replace: true });
    }

    function closeTabFromUi(id) {
      closeTab(id);
    }

    function newTab() {
      openNewPage();
    }

    onMounted(() => {
      if (typeof window === "undefined") return;
      mediaQuery = window.matchMedia?.(SPLIT_QUERY) || null;
      if (mediaQuery) {
        wide.value = mediaQuery.matches;
        mediaQuery.addEventListener?.("change", syncWidth);
      } else {
        wide.value = window.innerWidth >= 1180;
      }
      window.addEventListener("resize", onResize);
    });

    onBeforeUnmount(() => {
      mediaQuery?.removeEventListener?.("change", syncWidth);
      window.removeEventListener("resize", onResize);
    });

    return {
      state,
      wide,
      tabs,
      isSplit,
      visibleTabs,
      tabTitle,
      tabIcon,
      saveLabel,
      activate,
      onPanePointer,
      onPaneFocus,
      closeTabFromUi,
      newTab,
      t,
    };
  },
  template: `
<div class="note-workspace view" :class="{ 'is-split': isSplit }">
  <div class="note-tabs" role="tablist" :aria-label="t('tabs.aria')">
    <div class="note-tabs__scroll">
      <div
        v-for="tab in tabs"
        :key="tab.id"
        class="note-tab"
        :class="{ 'is-active': tab.id === state.activeTabId }"
      >
        <button
          class="note-tab__btn"
          type="button"
          role="tab"
          :aria-selected="tab.id === state.activeTabId ? 'true' : 'false'"
          :title="tabTitle(tab)"
          @click="activate(tab.id)"
          @auxclick.middle.prevent="closeTabFromUi(tab.id)"
        >
          <span class="note-tab__icon" aria-hidden="true">{{ tabIcon(tab) }}</span>
          <span class="note-tab__title">{{ tabTitle(tab) }}</span>
          <span v-if="tab.saveState === 'saving'" class="note-tab__dirty" aria-hidden="true"></span>
        </button>
        <button
          class="note-tab__close"
          type="button"
          :aria-label="t('tabs.close')"
          :title="t('tabs.close')"
          data-pane-no-activate
          @click.stop="closeTabFromUi(tab.id)"
        >
          <AppIcon name="x" :size="11" />
        </button>
      </div>
    </div>
    <button class="note-tabs__new icon-btn" type="button" :aria-label="t('tabs.new')" :title="t('tabs.new')" @click="newTab">
      <AppIcon name="plus" :size="15" />
    </button>
  </div>

  <div class="note-panes">
    <section
      v-for="tab in visibleTabs"
      :key="tab.id"
      class="note-pane"
      :class="{ 'is-active': tab.id === state.activeTabId }"
      role="tabpanel"
      @pointerdown.capture="onPanePointer($event, tab.id)"
      @focusin.capture="onPaneFocus($event, tab.id)"
    >
      <header v-if="isSplit" class="note-pane__head">
        <span class="note-pane__title">
          <span class="note-pane__icon" aria-hidden="true">{{ tabIcon(tab) }}</span>
          <span class="truncate">{{ tabTitle(tab) }}</span>
        </span>
        <span class="note-pane__state" :class="'is-' + tab.saveState">{{ saveLabel(tab) }}</span>
        <button
          class="note-pane__close"
          type="button"
          :aria-label="t('tabs.close')"
          :title="t('tabs.close')"
          data-pane-no-activate
          @click.stop="closeTabFromUi(tab.id)"
        >
          <AppIcon name="x" :size="12" />
        </button>
      </header>
      <div class="note-pane__scroll">
        <EditorView :session="tab" :active="tab.id === state.activeTabId" />
      </div>
    </section>
  </div>
</div>
`,
};
