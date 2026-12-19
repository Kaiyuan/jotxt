import { computed, ref } from "vue";
import AppIcon from "./Icon.js";
import { state, ui, setPreference, loadBootstrap, openQuickJot } from "../store.js";
import { navigate } from "../lib/router.js";
import { t, LOCALES } from "../lib/i18n.js";
import SettingsAccount from "./SettingsAccount.js";
import SettingsAI from "./SettingsAI.js";
import SettingsAPI from "./SettingsAPI.js";

const SHORTCUTS = [
  { key: "settings.shortcut.search", keys: ["⌘", "K"] },
  { key: "settings.shortcut.new", keys: ["⌘", "N"] },
  { key: "settings.shortcut.jot", keys: ["⌘", "J"] },
  { key: "settings.shortcut.save", keys: ["⌘", "S"] },
  { key: "settings.shortcut.insert", keys: ["/"] },
  { key: "settings.shortcut.newBlock", keys: ["↵"] },
  { key: "settings.shortcut.merge", keys: ["⌫"] },
  { key: "settings.shortcut.close", keys: ["esc"] },
  { key: "settings.shortcut.todo", keys: ["⌘", "↵"] },
];

export default {
  name: "SettingsModal",
  components: { AppIcon, SettingsAccount, SettingsAI, SettingsAPI },
  setup() {
    const tab = ref(ui.settingsTab || "appearance");
    const refreshing = ref(false);

    const meta = computed(() => state.meta || {});
    const prefs = computed(() => state.preferences);

    function set(key, value) {
      setPreference(key, value);
    }

    async function refresh() {
      refreshing.value = true;
      await loadBootstrap();
      refreshing.value = false;
    }

    function close() {
      ui.settingsOpen = false;
    }

    function goTemplates() {
      close();
      navigate("/templates");
    }

    return {
      state,
      ui,
      tab,
      meta,
      prefs,
      refreshing,
      SHORTCUTS,
      locales: LOCALES,
      set,
      refresh,
      close,
      goTemplates,
      openQuickJot,
      navigate,
      t,
    };
  },
  template: `
<div class="overlay overlay--center" @click.self="close">
  <div class="modal modal--wide" role="dialog" aria-modal="true" :aria-label="t('settings.aria')">
    <div class="modal__head">
      <div class="modal__head-copy">
        <div class="modal__eyebrow"><AppIcon name="settings" :size="12" /> {{ t('settings.eyebrow') }}</div>
        <h2 class="modal__title">{{ t('settings.title') }}</h2>
        <p class="modal__sub">{{ t('settings.sub') }}</p>
      </div>
      <button class="icon-btn modal__close" type="button" :aria-label="t('common.close')" @click="close">
        <AppIcon name="x" :size="16" />
      </button>
    </div>

    <div class="settings">
      <nav class="settings__nav" :aria-label="t('settings.navAria')">
        <button class="settings-tab" :class="{ 'is-active': tab === 'appearance' }" type="button" @click="tab = 'appearance'">
          <AppIcon name="palette" :size="14" /> {{ t('settings.tab.appearance') }}
        </button>
        <button class="settings-tab" :class="{ 'is-active': tab === 'account' }" type="button" @click="tab = 'account'">
          <AppIcon name="user" :size="14" /> {{ t('settings.tab.account') }}
        </button>
        <button class="settings-tab" :class="{ 'is-active': tab === 'ai' }" type="button" @click="tab = 'ai'">
          <AppIcon name="sparkles" :size="14" /> {{ t('settings.tab.ai') }}
        </button>
        <button class="settings-tab" :class="{ 'is-active': tab === 'api' }" type="button" @click="tab = 'api'">
          <AppIcon name="key" :size="14" /> {{ t('settings.tab.api') }}
        </button>
        <button class="settings-tab" :class="{ 'is-active': tab === 'shortcuts' }" type="button" @click="tab = 'shortcuts'">
          <AppIcon name="keyboard" :size="14" /> {{ t('settings.tab.shortcuts') }}
        </button>
        <button class="settings-tab" :class="{ 'is-active': tab === 'workspace' }" type="button" @click="tab = 'workspace'">
          <AppIcon name="server" :size="14" /> {{ t('settings.tab.workspace') }}
        </button>
        <button class="settings-tab" :class="{ 'is-active': tab === 'about' }" type="button" @click="tab = 'about'">
          <AppIcon name="info" :size="14" /> {{ t('settings.tab.about') }}
        </button>
      </nav>

      <div class="settings__content">
        <template v-if="tab === 'appearance'">
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.language') }}</div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.interfaceLanguage') }}</div>
                <div class="setting-row__desc">{{ t('settings.languageDesc') }}</div>
              </div>
              <select class="setting-select" :value="prefs.locale" @change="set('locale', $event.target.value)">
                <option v-for="item in locales" :key="item.id" :value="item.id" :lang="item.lang">{{ item.label }}</option>
              </select>
            </div>
          </div>

          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.theme') }}</div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.colorMode') }}</div>
                <div class="setting-row__desc">{{ t('settings.colorDesc') }}</div>
              </div>
              <div class="segmented">
                <button type="button" :class="{ 'is-active': prefs.theme === 'light' }" @click="set('theme', 'light')">
                  <AppIcon name="sun" :size="12" /> {{ t('settings.light') }}
                </button>
                <button type="button" :class="{ 'is-active': prefs.theme === 'dark' }" @click="set('theme', 'dark')">
                  <AppIcon name="moon" :size="12" /> {{ t('settings.dark') }}
                </button>
                <button type="button" :class="{ 'is-active': prefs.theme === 'system' }" @click="set('theme', 'system')">
                  <AppIcon name="monitor" :size="12" /> {{ t('settings.auto') }}
                </button>
              </div>
            </div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.palette') }}</div>
                <div class="setting-row__desc">{{ t('settings.paletteDesc') }}</div>
              </div>
              <div class="segmented">
                <button
                  type="button"
                  class="palette-option palette-option--warm"
                  :class="{ 'is-active': prefs.tone !== 'cool' && prefs.tone !== 'gray' }"
                  :aria-pressed="prefs.tone !== 'cool' && prefs.tone !== 'gray'"
                  @click="set('tone', 'warm')"
                >
                  <AppIcon name="flame" :size="12" /> {{ t('settings.warm') }}
                </button>
                <button
                  type="button"
                  class="palette-option palette-option--cool"
                  :class="{ 'is-active': prefs.tone === 'cool' }"
                  :aria-pressed="prefs.tone === 'cool'"
                  @click="set('tone', 'cool')"
                >
                  <AppIcon name="snowflake" :size="12" /> {{ t('settings.cool') }}
                </button>
                <button
                  type="button"
                  class="palette-option palette-option--gray"
                  :class="{ 'is-active': prefs.tone === 'gray' }"
                  :aria-pressed="prefs.tone === 'gray'"
                  @click="set('tone', 'gray')"
                >
                  <AppIcon name="contrast" :size="12" /> {{ t('settings.gray') }}
                </button>
              </div>
            </div>
          </div>

          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.readWrite') }}</div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.pageWidth') }}</div>
                <div class="setting-row__desc">{{ t('settings.pageWidthDesc') }}</div>
              </div>
              <div class="segmented">
                <button type="button" :class="{ 'is-active': prefs.density === 'comfortable' }" @click="set('density', 'comfortable')">{{ t('settings.comfortable') }}</button>
                <button type="button" :class="{ 'is-active': prefs.density === 'wide' }" @click="set('density', 'wide')">{{ t('settings.wide') }}</button>
              </div>
            </div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.textSize') }}</div>
                <div class="setting-row__desc">{{ t('settings.textSizeDesc') }}</div>
              </div>
              <div class="segmented">
                <button type="button" :class="{ 'is-active': prefs.text === 'default' }" @click="set('text', 'default')">{{ t('settings.default') }}</button>
                <button type="button" :class="{ 'is-active': prefs.text === 'large' }" @click="set('text', 'large')">{{ t('settings.large') }}</button>
              </div>
            </div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.editorMode') }}</div>
                <div class="setting-row__desc">{{ t('settings.editorModeDesc') }}</div>
              </div>
              <div class="segmented" role="group" :aria-label="t('settings.editorMode')">
                <button type="button" :class="{ 'is-active': prefs.editorMode !== 'plain' }" :aria-pressed="prefs.editorMode !== 'plain'" @click="set('editorMode', 'rich')">{{ t('editor.richText') }}</button>
                <button type="button" :class="{ 'is-active': prefs.editorMode === 'plain' }" :aria-pressed="prefs.editorMode === 'plain'" @click="set('editorMode', 'plain')">{{ t('editor.plainText') }}</button>
              </div>
            </div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.reduceMotion') }}</div>
                <div class="setting-row__desc">{{ t('settings.reduceMotionDesc') }}</div>
              </div>
              <button class="switch" :class="{ 'is-on': prefs.reduceMotion }" type="button" role="switch" :aria-checked="prefs.reduceMotion" @click="set('reduceMotion', !prefs.reduceMotion)"></button>
            </div>
          </div>

          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.layout') }}</div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.maxPanes') }}</div>
                <div class="setting-row__desc">{{ t('settings.maxPanesDesc') }}</div>
              </div>
              <div class="segmented" role="group" :aria-label="t('settings.maxPanes')">
                <button
                  v-for="count in 4"
                  :key="count"
                  type="button"
                  :class="{ 'is-active': prefs.maxPanes === count }"
                  :aria-pressed="prefs.maxPanes === count"
                  @click="set('maxPanes', count)"
                >{{ count }}</button>
              </div>
            </div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.hideSidebar') }}</div>
                <div class="setting-row__desc">{{ t('settings.hideSidebarDesc') }}</div>
              </div>
              <button class="switch" :class="{ 'is-on': prefs.sidebarCollapsed }" type="button" role="switch" :aria-checked="prefs.sidebarCollapsed" @click="set('sidebarCollapsed', !prefs.sidebarCollapsed)"></button>
            </div>
          </div>
        </template>

        <template v-else-if="tab === 'account'">
          <SettingsAccount />
        </template>

        <template v-else-if="tab === 'ai'">
          <SettingsAI />
        </template>

        <template v-else-if="tab === 'api'">
          <SettingsAPI />
        </template>


        <template v-else-if="tab === 'shortcuts'">
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.keyboard') }}</div>
            <div class="shortcut-list">
              <div v-for="shortcut in SHORTCUTS" :key="shortcut.key" class="shortcut-row">
                <span>{{ t(shortcut.key) }}</span>
                <span class="shortcut-row__keys">
                  <kbd v-for="key in shortcut.keys" :key="key" class="kbd">{{ key }}</kbd>
                </span>
              </div>
            </div>
          </div>
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.markdown') }}</div>
            <div class="shortcut-list">
              <div class="shortcut-row"><span>{{ t('settings.md.h1') }}</span><span class="shortcut-row__keys"><kbd class="kbd">#</kbd><kbd class="kbd">##</kbd><kbd class="kbd">###</kbd></span></div>
              <div class="shortcut-row"><span>{{ t('settings.md.bullet') }}</span><span class="shortcut-row__keys"><kbd class="kbd">-</kbd><kbd class="kbd">{{ t('settings.space') }}</kbd></span></div>
              <div class="shortcut-row"><span>{{ t('settings.md.todo') }}</span><span class="shortcut-row__keys"><kbd class="kbd">[ ]</kbd><kbd class="kbd">{{ t('settings.space') }}</kbd></span></div>
              <div class="shortcut-row"><span>{{ t('settings.md.quote') }}</span><span class="shortcut-row__keys"><kbd class="kbd">&gt;</kbd><kbd class="kbd">{{ t('settings.space') }}</kbd></span></div>
              <div class="shortcut-row"><span>{{ t('settings.md.code') }}</span><span class="shortcut-row__keys"><kbd class="kbd">\`\`\`</kbd><kbd class="kbd">{{ t('settings.space') }}</kbd></span></div>
              <div class="shortcut-row"><span>{{ t('settings.md.inline') }}</span><span class="shortcut-row__keys"><kbd class="kbd">**</kbd><kbd class="kbd">*</kbd><kbd class="kbd">~~</kbd><kbd class="kbd">\`</kbd></span></div>
              <div class="shortcut-row"><span>{{ t('settings.md.link') }}</span><span class="shortcut-row__keys"><kbd class="kbd">[text](url)</kbd></span></div>
              <div class="shortcut-row"><span>{{ t('settings.md.table') }}</span><span class="shortcut-row__keys"><kbd class="kbd">/table</kbd></span></div>
              <div class="shortcut-row"><span>{{ t('settings.md.shortcuts') }}</span><span class="shortcut-row__keys"><kbd class="kbd">⌘B</kbd><kbd class="kbd">⌘I</kbd><kbd class="kbd">⌘E</kbd><kbd class="kbd">⌘K</kbd></span></div>
            </div>
          </div>
        </template>

        <template v-else-if="tab === 'workspace'">
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.server') }}</div>
            <div class="server-card">
              <div class="server-item">
                <div class="server-item__label">{{ t('settings.node') }}</div>
                <div class="server-item__value">{{ meta.node || 'jotxt-host-01' }}</div>
              </div>
              <div class="server-item">
                <div class="server-item__label">{{ t('settings.version') }}</div>
                <div class="server-item__value">v{{ meta.version }}</div>
              </div>
              <div class="server-item">
                <div class="server-item__label">{{ t('settings.engine') }}</div>
                <div class="server-item__value">{{ meta.engine || 'Go · SQLite WAL' }}</div>
              </div>
              <div class="server-item">
                <div class="server-item__label">{{ t('settings.database') }}</div>
                <div class="server-item__value">{{ meta.database || 'jotxt.db' }}</div>
              </div>
              <div class="server-item">
                <div class="server-item__label">{{ t('settings.pages') }}</div>
                <div class="server-item__value">{{ meta.pageCount ?? state.pages.length }}</div>
              </div>
              <div class="server-item">
                <div class="server-item__label">{{ t('settings.words') }}</div>
                <div class="server-item__value">{{ meta.wordCount ?? 0 }}</div>
              </div>
            </div>
          </div>
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.maintenance') }}</div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.refresh') }}</div>
                <div class="setting-row__desc">{{ t('settings.refreshDesc') }}</div>
              </div>
              <button class="btn btn--sm" type="button" :disabled="refreshing" @click="refresh">
                <AppIcon name="refresh" :size="12" :class="{ spin: refreshing }" /> {{ refreshing ? t('settings.refreshing') : t('settings.refreshBtn') }}
              </button>
            </div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.quickCapture') }}</div>
                <div class="setting-row__desc">{{ t('settings.quickCaptureDesc') }}</div>
              </div>
              <button class="btn btn--sm" type="button" @click="close(); openQuickJot()">
                <AppIcon name="zap" :size="12" /> {{ t('settings.open') }}
              </button>
            </div>
          </div>
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.storage') }}</div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.localFirst') }}</div>
                <div class="setting-row__desc">{{ t('settings.localFirstDesc') }}</div>
              </div>
              <span class="chip chip--accent">SQLite WAL</span>
            </div>
          </div>
        </template>

        <template v-else>
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.product') }}</div>
            <div class="about-brand">
              <img src="/assets/brand/jotxt-symbol.svg" alt="">
              <div>
                <div class="about-brand__name">JOTXT</div>
                <div class="about-brand__tag">{{ t('brand.taglinePeriod') }}</div>
              </div>
              <span class="about-brand__ver">v{{ meta.version }}</span>
            </div>
            <p style="margin-top:.8rem;font-size:.74rem;line-height:1.65;color:var(--muted)">
              {{ t('settings.aboutBody') }}
            </p>
          </div>
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.builtWith') }}</div>
            <div class="shortcut-list">
              <div class="shortcut-row"><span>{{ t('settings.serverApi') }}</span><span class="chip">Go · net/http</span></div>
              <div class="shortcut-row"><span>{{ t('settings.storage') }}</span><span class="chip">SQLite · WAL</span></div>
              <div class="shortcut-row"><span>{{ t('settings.interface') }}</span><span class="chip">Vue 3 · browser-rendered</span></div>
              <div class="shortcut-row"><span>{{ t('settings.buildStep') }}</span><span class="chip">{{ t('settings.noneNode') }}</span></div>
            </div>
          </div>
          <div class="settings-group">
            <div class="settings-group__title">{{ t('settings.brand') }}</div>
            <div class="setting-row">
              <div class="setting-row__copy">
                <div class="setting-row__title">{{ t('settings.visualAssets') }}</div>
                <div class="setting-row__desc">{{ t('settings.visualAssetsDesc') }}</div>
              </div>
              <button class="btn btn--sm" type="button" @click="goTemplates">
                <AppIcon name="layout-template" :size="12" /> {{ t('sidebar.templates') }}
              </button>
            </div>
          </div>
        </template>
      </div>
    </div>

    <div class="modal__foot">
      <div class="modal__foot-hint"><AppIcon name="check-circle" :size="12" /> {{ t('settings.footerHint') }}</div>
      <div class="modal__foot-actions">
        <button class="btn btn--primary btn--sm" type="button" @click="close">{{ t('settings.done') }}</button>
      </div>
    </div>
  </div>
</div>
`,
};
