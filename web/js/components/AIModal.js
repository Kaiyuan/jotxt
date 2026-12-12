import { computed, ref } from "vue";
import AppIcon from "./Icon.js";
import { state, ui, openSettings, appendBlockRemote, runAIChat, saveNow, toast } from "../store.js";
import { t } from "../lib/i18n.js";
import { parseMarkdownBlocks } from "../lib/markdown.js";
import { copyText } from "../lib/clipboard.js";

const PRESETS = [
  { id: "summarize", key: "ai.summarize" },
  { id: "improve", key: "ai.improve" },
  { id: "continue", key: "ai.continue" },
];

export default {
  name: "AIModal",
  components: { AppIcon },
  setup() {
    const prompt = ref("");
    const result = ref("");
    const busy = ref(false);
    const error = ref("");
    const promptEl = ref(null);

    const context = computed(() => {
      const parts = [];
      for (const block of state.blocks) {
        const text = (block.text || "").trim();
        if (!text || block.type === "divider") continue;
        parts.push(text);
      }
      return parts.join("\n\n").slice(0, 16000);
    });
    const hasContext = computed(() => Boolean(context.value) || Boolean(state.page?.title));

    function close() {
      ui.aiOpen = false;
    }

    function choose(preset) {
      if (preset.id === "summarize") prompt.value = t("ai.promptSummarize");
      else if (preset.id === "improve") prompt.value = t("ai.promptImprove");
      else prompt.value = t("ai.promptContinue");
      promptEl.value?.focus();
    }

    async function run() {
      if (busy.value) return;
      const instruction = prompt.value.trim();
      if (!instruction) {
        promptEl.value?.focus();
        return;
      }
      busy.value = true;
      error.value = "";
      result.value = "";
      try {
        const contextText = context.value
          ? `${t("ai.contextLabel")}\n\n${context.value}\n\n---\n\n${instruction}`
          : instruction;
        const res = await runAIChat({
          system: t("ai.systemPrompt"),
          messages: [{ role: "user", content: contextText }],
          maxTokens: 1200,
        });
        result.value = String(res.text || "").trim();
        if (!result.value) error.value = t("ai.empty");
      } catch (err) {
        if (err.status === 429) error.value = t("ai.quota");
        else if (/disabled by the administrator/i.test(err.message || "")) error.value = t("ai.disabled");
        else if (err.status === 400 || /key|disabled|configure/i.test(err.message || "")) {
          error.value = t("ai.needConfig");
        } else {
          error.value = `${t("ai.failed")} · ${err.message}`;
        }
      } finally {
        busy.value = false;
      }
    }

    async function insert() {
      if (!result.value || !state.page?.id) return;
      try {
        await saveNow();
        const parsed = parseMarkdownBlocks(result.value);
        if (!parsed.length) {
          parsed.push({ type: "text", text: result.value.trim(), checked: false, props: {} });
        }
        for (const item of parsed) {
          const block = await appendBlockRemote(state.page.id, {
            type: item.type,
            text: item.text,
            checked: item.checked,
            props: item.props,
          });
          state.blocks.push({
            id: block.id,
            pageId: state.page.id,
            type: block.type || item.type || "text",
            text: block.text ?? item.text,
            checked: block.checked ?? item.checked ?? false,
            props: block.props || item.props || {},
            _order: state.blocks.length,
          });
        }
        toast(t("ai.inserted"));
        close();
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function copy() {
      const ok = await copyText(result.value);
      toast(ok ? t("ai.copied") : t("toast.linkCopyFailed"), { type: ok ? "success" : "error" });
    }

    function openAISettings() {
      close();
      openSettings("ai");
    }

    return {
      state,
      ui,
      prompt,
      promptEl,
      result,
      busy,
      error,
      context,
      hasContext,
      presets: PRESETS,
      close,
      choose,
      run,
      insert,
      copy,
      openAISettings,
      t,
    };
  },
  template: `
<div class="overlay overlay--center" @click.self="close">
  <div class="modal ai-modal" role="dialog" aria-modal="true" :aria-label="t('ai.title')">
    <div class="modal__head">
      <div class="modal__head-copy">
        <div class="modal__eyebrow"><AppIcon name="sparkles" :size="12" /> {{ t('ai.eyebrow') }}</div>
        <h2 class="modal__title">{{ t('ai.title') }}</h2>
        <p class="modal__sub">{{ t('ai.sub') }}</p>
      </div>
      <button class="icon-btn modal__close" type="button" :aria-label="t('common.close')" @click="close">
        <AppIcon name="x" :size="16" />
      </button>
    </div>

    <div class="modal__body ai-modal__body">
      <div class="ai-modal__context">
        <AppIcon name="file-text" :size="12" />
        <span>{{ t('ai.context', { count: state.blocks.length }) }}</span>
      </div>

      <div class="ai-modal__presets">
        <button v-for="preset in presets" :key="preset.id" class="chip" type="button" @click="choose(preset)">
          {{ t(preset.key) }}
        </button>
      </div>

      <label class="settings-field ai-modal__prompt">
        <span>{{ t('ai.prompt') }}</span>
        <textarea ref="promptEl" v-model="prompt" rows="4" :placeholder="t('ai.promptPlaceholder')"></textarea>
      </label>

      <div class="ai-modal__actions">
        <button class="btn btn--primary btn--sm" type="button" :disabled="busy || !prompt.trim()" @click="run">
          <AppIcon name="sparkles" :size="12" /> {{ busy ? t('ai.running') : t('ai.run') }}
        </button>
        <button class="btn btn--ghost btn--sm" type="button" @click="openAISettings">
          <AppIcon name="settings" :size="12" /> {{ t('ai.openSettings') }}
        </button>
      </div>

      <div v-if="error" class="settings-result is-error">{{ error }}</div>

      <div v-if="result" class="ai-modal__result">
        <div class="ai-modal__result-head">
          <strong>{{ t('ai.result') }}</strong>
          <span class="ai-modal__result-actions">
            <button class="btn btn--ghost btn--sm" type="button" @click="copy"><AppIcon name="copy" :size="11" /> {{ t('ai.copy') }}</button>
            <button class="btn btn--primary btn--sm" type="button" @click="insert"><AppIcon name="corner-down-left" :size="11" /> {{ t('ai.insert') }}</button>
          </span>
        </div>
        <div class="ai-modal__result-text">{{ result }}</div>
      </div>
    </div>

    <div class="modal__foot">
      <div class="modal__foot-hint">{{ t('ai.footer') }}</div>
      <div class="modal__foot-actions">
        <button class="btn btn--ghost btn--sm" type="button" @click="close">{{ t('common.close') }}</button>
      </div>
    </div>
  </div>
</div>
`,
};
