import { nextTick, onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import { t } from "../lib/i18n.js";
import { state, ui, quickJot, createPage, toast } from "../store.js";

export default {
  name: "QuickJot",
  components: { AppIcon },
  setup() {
    const text = ref(ui.quickJotSeed || "");
    const tags = ref([]);
    const tagDraft = ref("");
    const dest = ref(ui.quickJotDest || state.dailyId || state.pages[0]?.id || "");
    const inputEl = ref(null);
    const tagEl = ref(null);
    const busy = ref(false);

    const destinations = state.pages;

    function autoGrow() {
      if (!inputEl.value) return;
      inputEl.value.style.height = "auto";
      inputEl.value.style.height = Math.min(inputEl.value.scrollHeight, 220) + "px";
    }

    function addTag() {
      const raw = tagDraft.value.trim().replace(/^#/, "").replace(/\s+/g, "-");
      if (raw && !tags.value.includes(raw)) tags.value.push(raw);
      tagDraft.value = "";
    }

    function removeTag(tag) {
      tags.value = tags.value.filter((t) => t !== tag);
    }

    function close() {
      ui.quickJotOpen = false;
    }

    async function submit(asPage = false) {
      const clean = text.value.trim();
      if (!clean || busy.value) return;
      busy.value = true;
      try {
        if (asPage || dest.value === "__new") {
          const lines = clean.split("\n");
          const title = lines[0].slice(0, 90);
          const rest = lines.slice(1).join("\n").trim();
          await createPage({ title, note: rest });
          toast(t("jot.pageCreated"));
          close();
          return;
        }
        const ok = await quickJot(clean, { pageId: dest.value, tags: tags.value });
        if (ok) close();
      } catch (err) {
        toast(err.message || t("jot.couldNotSave"), { type: "error" });
      } finally {
        busy.value = false;
      }
    }

    onMounted(async () => {
      await nextTick();
      inputEl.value?.focus();
      inputEl.value?.setSelectionRange(text.value.length, text.value.length);
      autoGrow();
    });

    return {
      state,
      ui,
      text,
      tags,
      tagDraft,
      dest,
      inputEl,
      tagEl,
      busy,
      destinations,
      addTag,
      removeTag,
      close,
      submit,
      autoGrow,
      t,
    };
  },
  template: `
<div class="overlay overlay--center" @click.self="close">
  <div class="modal jot" role="dialog" aria-modal="true" :aria-label="t('jot.aria')">
    <div class="modal__head">
      <div class="modal__head-copy">
        <div class="modal__eyebrow"><AppIcon name="zap" :size="12" /> {{ t('jot.eyebrow') }}</div>
        <h2 class="modal__title">{{ t('jot.title') }}</h2>
        <p class="modal__sub">{{ t('jot.sub') }}</p>
      </div>
      <button class="icon-btn modal__close" type="button" :aria-label="t('common.close')" @click="close">
        <AppIcon name="x" :size="16" />
      </button>
    </div>

    <div class="modal__body">
      <div class="jot__input-wrap">
        <textarea
          ref="inputEl"
          v-model="text"
          class="jot__input"
          rows="3"
          :placeholder="t('jot.placeholder')"
          :aria-label="t('jot.textAria')"
          @input="autoGrow"
          @keydown.enter.exact.prevent="submit(false)"
          @keydown.meta.enter.prevent="submit(true)"
          @keydown.ctrl.enter.prevent="submit(true)"
        ></textarea>
        <div class="jot__tags">
          <span v-for="tag in tags" :key="tag" class="jot__tag">
            #{{ tag }}
            <button type="button" :aria-label="t('jot.removeTag')" @click="removeTag(tag)"><AppIcon name="x" :size="9" /></button>
          </span>
          <input
            ref="tagEl"
            v-model="tagDraft"
            class="jot__tag-input"
            placeholder="+ tag"
            :aria-label="t('jot.addTag')"
            @keydown.enter.prevent="addTag"
          >
        </div>
      </div>

      <div class="jot__dest">
        <span>{{ t('jot.appendTo') }}</span>
        <select v-model="dest" :aria-label="t('jot.destination')">
          <option v-for="page in destinations" :key="page.id" :value="page.id">{{ page.title || t('common.untitled') }}</option>
          <option value="__new">{{ t('jot.newPage') }}</option>
        </select>
      </div>
    </div>

    <div class="modal__foot">
      <div class="jot__hints">
        <span><kbd>↵</kbd> {{ t('jot.hintJot') }}</span>
        <span><kbd>⇧↵</kbd> {{ t('jot.newLine') }}</span>
        <span><kbd>⌘↵</kbd> {{ t('jot.newPageHint') }}</span>
      </div>
      <div class="modal__foot-actions">
        <button class="btn btn--ghost btn--sm" type="button" @click="close">{{ t('jot.cancel') }}</button>
        <button class="btn btn--primary btn--sm" type="button" :disabled="!text.trim() || busy" @click="submit(false)">
          <AppIcon name="corner-down-left" :size="13" /> {{ t('jot.submit') }}
        </button>
      </div>
    </div>
  </div>
</div>
`,
};
