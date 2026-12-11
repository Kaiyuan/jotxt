import { onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import { askConfirm, createAPIKey, revokeAPIKey, toast } from "../store.js";
import { api } from "../lib/api.js";
import { t } from "../lib/i18n.js";
import { copyText } from "../lib/clipboard.js";
import { formatRelative, formatShortDate } from "../lib/format.js";

export default {
  name: "SettingsAPI",
  components: { AppIcon },
  setup() {
    const keys = ref([]);
    const name = ref("");
    const loading = ref(true);
    const busy = ref(false);
    const secret = ref("");
    const serviceURL = location.origin;

    async function load() {
      loading.value = true;
      try {
        const res = await api.apiKeys();
        keys.value = res.keys || [];
      } catch (err) {
        toast(err.message, { type: "error" });
      } finally {
        loading.value = false;
      }
    }

    async function create() {
      if (busy.value) return;
      busy.value = true;
      try {
        const res = await createAPIKey(name.value || t("settings.api.namePlaceholder"));
        secret.value = res.secret;
        name.value = "";
        await load();
      } catch (err) {
        toast(err.message, { type: "error" });
      } finally {
        busy.value = false;
      }
    }

    async function copySecret() {
      const ok = await copyText(secret.value);
      toast(ok ? t("settings.api.copied") : t("toast.linkCopyFailed"), { type: ok ? "success" : "error" });
    }

    function revoke(key) {
      askConfirm({
        title: t("settings.api.revoke"),
        message: `${key.name} · ${key.prefix}…`,
        confirmLabel: t("settings.api.revoke"),
        onConfirm: async () => {
          try {
            await revokeAPIKey(key.id);
            await load();
          } catch (err) {
            toast(err.message, { type: "error" });
          }
        },
      });
    }

    onMounted(load);

    return {
      keys,
      name,
      loading,
      busy,
      secret,
      serviceURL,
      create,
      copySecret,
      revoke,
      formatRelative,
      formatShortDate,
      t,
    };
  },
  template: `
<div>
  <div class="settings-group">
    <div class="settings-group__title">{{ t('settings.api.title') }}</div>
    <p class="settings-note">{{ t('settings.api.desc') }}</p>
    <div class="settings-form">
      <label class="settings-field">
        <span>{{ t('settings.api.name') }}</span>
        <input v-model="name" maxlength="60" :placeholder="t('settings.api.namePlaceholder')">
      </label>
      <div class="settings-actions">
        <button class="btn btn--primary btn--sm" type="button" :disabled="busy" @click="create">
          <AppIcon name="key" :size="12" /> {{ t('settings.api.create') }}
        </button>
      </div>
    </div>

    <div v-if="secret" class="settings-secret">
      <div class="settings-secret__title"><AppIcon name="alert" :size="12" /> {{ t('settings.api.created') }}</div>
      <p>{{ t('settings.api.createdDesc') }}</p>
      <code>{{ secret }}</code>
      <button class="btn btn--sm" type="button" @click="copySecret">
        <AppIcon name="copy" :size="12" /> {{ t('settings.api.copy') }}
      </button>
    </div>

    <div v-if="loading" class="settings-note">{{ t('settings.common.loading') }}</div>
    <div v-else-if="!keys.length" class="settings-note">{{ t('settings.api.none') }}</div>
    <div v-else class="settings-keys">
      <div v-for="key in keys" :key="key.id" class="settings-key">
        <div class="settings-key__main">
          <strong>{{ key.name }}</strong>
          <span class="settings-key__meta">{{ key.prefix }}… · {{ formatShortDate(key.createdAt) }} · {{ t('settings.api.lastUsed') }}: {{ key.lastUsedAt ? formatRelative(key.lastUsedAt) : t('settings.api.never') }}</span>
        </div>
        <button class="btn btn--ghost btn--sm" type="button" @click="revoke(key)">{{ t('settings.api.revoke') }}</button>
      </div>
    </div>

    <div class="settings-stat settings-stat--stack">
      <strong>{{ t('settings.api.extension') }}</strong>
      <span>{{ t('settings.api.extensionDesc', { url: serviceURL }) }}</span>
    </div>
  </div>
</div>
`,
};
