import { computed, onMounted, reactive, ref } from "vue";
import AppIcon from "./Icon.js";
import { state, saveAIConfig, toast } from "../store.js";
import { api } from "../lib/api.js";
import { t } from "../lib/i18n.js";

export default {
  name: "SettingsAI",
  components: { AppIcon },
  setup() {
    const loading = ref(true);
    const saving = ref(false);
    const testing = ref(false);
    const testMessage = ref("");
    const testOk = ref(false);
    const clearKey = ref(false);
    const presets = ref([]);
    const form = reactive({
      provider: "openai",
      baseUrl: "",
      model: "",
      apiKey: "",
      enabled: true,
      keySet: false,
      source: "admin",
      quota: 0,
      usage: { requests: 0, promptChars: 0, replyChars: 0 },
    });

    const selectedPreset = computed(() => presets.value.find((p) => p.id === form.provider));
    const quotaLabel = computed(() => {
      if (form.quota < 0) return t("settings.ai.disabled");
      if (!form.quota) return t("settings.ai.unlimited");
      return t("settings.ai.requests", { used: form.usage.requests, quota: form.quota });
    });

    async function load() {
      loading.value = true;
      try {
        const cfg = await api.aiConfig();
        presets.value = cfg.presets || [];
        form.provider = cfg.provider || "openai";
        form.baseUrl = cfg.baseUrl || "";
        form.model = cfg.model || "";
        form.enabled = Boolean(cfg.enabled);
        form.keySet = Boolean(cfg.keySet);
        form.source = cfg.source || "admin";
        form.quota = cfg.quota || 0;
        form.usage = cfg.usage || { requests: 0, promptChars: 0, replyChars: 0 };
        form.apiKey = "";
        if (!presets.value.some((p) => p.id === form.provider)) {
          presets.value = [...presets.value, { id: form.provider, label: form.provider, baseUrl: form.baseUrl, defaultModel: form.model }];
        }
      } catch (err) {
        toast(err.message, { type: "error" });
      } finally {
        loading.value = false;
      }
    }

    function onProvider() {
      const p = selectedPreset.value;
      if (!p) return;
      if (p.baseUrl) form.baseUrl = p.baseUrl;
      if (p.defaultModel) form.model = p.defaultModel;
    }

    async function save() {
      if (saving.value) return;
      saving.value = true;
      testMessage.value = "";
      try {
        const payload = {
          provider: form.provider,
          baseUrl: form.baseUrl,
          model: form.model,
          enabled: form.enabled,
          clearKey: clearKey.value,
        };
        if (form.apiKey.trim()) payload.apiKey = form.apiKey.trim();
        await saveAIConfig(payload);
        form.apiKey = "";
        clearKey.value = false;
        await load();
        if (state.user) state.user.aiKeySet = form.keySet;
      } catch (err) {
        toast(err.message, { type: "error" });
      } finally {
        saving.value = false;
      }
    }

    async function test() {
      if (testing.value) return;
      testing.value = true;
      testMessage.value = "";
      try {
        const res = await api.testAI();
        testOk.value = true;
        testMessage.value = `${t("settings.ai.testOk")} · ${String(res.text || "").slice(0, 80)}`;
      } catch (err) {
        testOk.value = false;
        testMessage.value = `${t("settings.ai.testFail")} · ${err.message}`;
      } finally {
        testing.value = false;
      }
    }

    onMounted(load);

    return {
      loading,
      saving,
      testing,
      testMessage,
      testOk,
      clearKey,
      presets,
      form,
      quotaLabel,
      save,
      test,
      onProvider,
      t,
    };
  },
  template: `
<div>
  <div class="settings-group">
    <div class="settings-group__title">{{ t('settings.ai.title') }}</div>
    <p class="settings-note">{{ t('settings.ai.desc') }}</p>
    <div v-if="loading" class="settings-note">{{ t('settings.common.loading') }}</div>
    <template v-else>
      <div class="settings-form">
        <label class="settings-field">
          <span>{{ t('settings.ai.provider') }}</span>
          <select v-model="form.provider" @change="onProvider">
            <option v-for="p in presets" :key="p.id" :value="p.id">{{ p.label }}</option>
          </select>
        </label>
        <label class="settings-field">
          <span>{{ t('settings.ai.baseUrl') }}</span>
          <input v-model="form.baseUrl" type="url" placeholder="https://api.example.com/v1">
        </label>
        <label class="settings-field">
          <span>{{ t('settings.ai.model') }}</span>
          <input v-model="form.model" maxlength="120" placeholder="gpt-4o-mini">
        </label>
        <label class="settings-field">
          <span>{{ t('settings.ai.apiKey') }} <span v-if="form.keySet" class="chip">{{ t('settings.ai.keySaved') }}</span></span>
          <input v-model="form.apiKey" type="password" autocomplete="off" :placeholder="t('settings.ai.keyPlaceholder')">
        </label>
        <label class="settings-check">
          <button class="switch" :class="{ 'is-on': form.enabled }" type="button" role="switch" :aria-checked="form.enabled" @click="form.enabled = !form.enabled"></button>
          <span>
            <strong>{{ t('settings.ai.enabled') }}</strong>
            <small>{{ t('settings.ai.enabledDesc') }}</small>
          </span>
        </label>
        <label v-if="form.keySet" class="settings-check">
          <input v-model="clearKey" type="checkbox">
          <span>{{ t('settings.ai.clearKey') }}</span>
        </label>
        <p class="settings-note">{{ t('settings.ai.customHint') }}</p>
        <div class="settings-stat">
          <span>{{ t('settings.ai.usage') }}</span>
          <strong>{{ quotaLabel }}</strong>
        </div>
        <div class="settings-stat">
          <span>{{ form.source === 'admin' ? t('settings.ai.sourceAdmin') : t('settings.ai.sourceUser') }}</span>
          <span class="chip">{{ form.provider }}{{ form.model ? ' · ' + form.model : '' }}</span>
        </div>
        <div class="settings-actions">
          <button class="btn btn--primary btn--sm" type="button" :disabled="saving" @click="save">
            <AppIcon name="check" :size="12" /> {{ t('settings.ai.save') }}
          </button>
          <button class="btn btn--sm" type="button" :disabled="testing" @click="test">
            <AppIcon name="zap" :size="12" /> {{ testing ? t('settings.ai.testing') : t('settings.ai.test') }}
          </button>
        </div>
        <p v-if="testMessage" class="settings-result" :class="{ 'is-error': !testOk }">{{ testMessage }}</p>
      </div>
    </template>
  </div>
</div>
`,
};
