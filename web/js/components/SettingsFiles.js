import { computed, onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import { askConfirm, toast } from "../store.js";
import { api } from "../lib/api.js";
import { t } from "../lib/i18n.js";
import { formatBytes, formatRelative } from "../lib/format.js";

const IMAGE_NAME = /\.(png|jpe?g|webp|gif)$/i;

export default {
  name: "SettingsFiles",
  components: { AppIcon },
  setup() {
    const files = ref([]);
    const summary = ref({ totalCount: 0, unusedCount: 0, totalSize: 0, unusedSize: 0 });
    const loading = ref(true);
    const busy = ref(false);

    const unusedText = computed(() =>
      t("settings.files.cleanupMessage", {
        count: summary.value.unusedCount,
        size: formatBytes(summary.value.unusedSize),
      })
    );

    async function load() {
      loading.value = true;
      try {
        const data = await api.files();
        files.value = data.files || [];
        summary.value = {
          totalCount: data.totalCount || 0,
          unusedCount: data.unusedCount || 0,
          totalSize: data.totalSize || 0,
          unusedSize: data.unusedSize || 0,
        };
      } catch (err) {
        toast(t("settings.files.loadError"), { type: "error" });
      } finally {
        loading.value = false;
      }
    }

    function isImage(file) {
      return IMAGE_NAME.test(file.name || "");
    }

    function noteLabel(note) {
      return note.title || t("common.untitled");
    }

    function cleanup() {
      if (busy.value || !summary.value.unusedCount) {
        if (!summary.value.unusedCount) toast(t("settings.files.cleanupNone"), { timeout: 1800 });
        return;
      }
      askConfirm({
        title: t("settings.files.cleanupTitle"),
        message: unusedText.value,
        confirmLabel: t("settings.files.cleanup"),
        onConfirm: async () => {
          busy.value = true;
          try {
            const result = await api.cleanupFiles();
            if (result.deleted) {
              toast(
                t("settings.files.cleanupDone", {
                  count: result.deleted,
                  size: formatBytes(result.bytes),
                })
              );
            } else {
              toast(t("settings.files.cleanupNone"), { timeout: 1800 });
            }
            await load();
          } catch (err) {
            toast(err.message, { type: "error" });
          } finally {
            busy.value = false;
          }
        },
      });
    }

    onMounted(load);

    return {
      files,
      summary,
      loading,
      busy,
      load,
      cleanup,
      isImage,
      noteLabel,
      formatBytes,
      formatRelative,
      t,
    };
  },
  template: `
<div>
  <div class="settings-group">
    <div class="settings-group__title">{{ t('settings.files.title') }}</div>
    <p class="settings-note">{{ t('settings.files.desc') }}</p>

    <div class="settings-files__summary">
      <div class="settings-files__stat">
        <strong>{{ summary.totalCount }}</strong>
        <span>{{ t('settings.files.totalLabel') }}</span>
      </div>
      <div class="settings-files__stat" :class="{ 'is-warning': summary.unusedCount > 0 }">
        <strong>{{ summary.unusedCount }}</strong>
        <span>{{ t('settings.files.unusedLabel') }}</span>
      </div>
      <div class="settings-files__stat">
        <strong>{{ formatBytes(summary.totalSize) }}</strong>
        <span>{{ t('settings.files.storageLabel') }}</span>
      </div>
    </div>

    <div class="settings-files__actions">
      <button class="btn btn--sm" type="button" :disabled="loading" @click="load">
        <AppIcon name="refresh" :size="12" /> {{ t('settings.files.refresh') }}
      </button>
      <button
        class="btn btn--danger btn--sm"
        type="button"
        :disabled="busy || loading || !summary.unusedCount"
        @click="cleanup"
      >
        <AppIcon name="trash" :size="12" /> {{ t('settings.files.cleanup') }}
      </button>
    </div>

    <div v-if="loading" class="settings-note">{{ t('settings.common.loading') }}</div>
    <div v-else-if="!files.length" class="settings-note">{{ t('settings.files.empty') }}</div>
    <div v-else class="settings-files">
      <div v-for="file in files" :key="file.name" class="settings-file" :class="{ 'is-unused': !file.used }">
        <div class="settings-file__preview">
          <img v-if="isImage(file)" :src="file.url" alt="" loading="lazy">
          <AppIcon v-else name="file-text" :size="18" />
        </div>
        <div class="settings-file__main">
          <div class="settings-file__name" :title="file.name">{{ file.name }}</div>
          <div class="settings-file__meta">{{ formatBytes(file.size) }} · {{ formatRelative(file.modified) }}</div>
          <div v-if="file.notes && file.notes.length" class="settings-file__notes">
            <span class="settings-file__notes-label">{{ t('settings.files.usedBy') }}</span>
            <span v-for="note in file.notes" :key="note.id" class="settings-file__note">
              {{ noteLabel(note) }}
              <em v-if="note.trashed">{{ t('settings.files.trashBadge') }}</em>
              <em v-if="note.template">{{ t('settings.files.templateBadge') }}</em>
            </span>
          </div>
          <div v-else class="settings-file__unused-note">{{ t('settings.files.noNote') }}</div>
        </div>
        <span v-if="!file.used" class="settings-file__badge is-unused">
          {{ t('settings.files.unusedBadge') }}
        </span>
      </div>
    </div>
  </div>
</div>
`,
};
