import { computed, nextTick, onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import { api } from "../lib/api.js";
import { t } from "../lib/i18n.js";
import { formatBytes } from "../lib/format.js";
import { attachmentExtension, attachmentKind } from "../lib/attachments.js";
import { toast } from "../store.js";

const MAX_UPLOAD_BYTES = 32 * 1024 * 1024;

export default {
  name: "FileInsertModal",
  components: { AppIcon },
  emits: ["close", "select", "select-many"],
  setup(props, { emit }) {
    const files = ref([]);
    const loading = ref(true);
    const query = ref("");
    const searchEl = ref(null);
    const uploadInput = ref(null);
    const uploading = ref(false);
    const uploadStatus = ref("");
    const uploadError = ref("");
    const dragActive = ref(false);

    const filtered = computed(() => {
      const q = query.value.trim().toLowerCase();
      if (!q) return files.value;
      return files.value.filter((file) => {
        if (String(file.name || "").toLowerCase().includes(q)) return true;
        return (file.notes || []).some((note) => String(note.title || "").toLowerCase().includes(q));
      });
    });

    async function load() {
      loading.value = true;
      try {
        const data = await api.files();
        files.value = data.files || [];
      } catch (err) {
        files.value = [];
      } finally {
        loading.value = false;
      }
    }

    function isImage(file) {
      const ext = attachmentExtension(file.filename || file.name, file.url);
      return attachmentKind(ext, file.contentType) === "image";
    }

    function isVideo(file) {
      const ext = attachmentExtension(file.filename || file.name, file.url);
      return attachmentKind(ext, file.contentType) === "video";
    }

    function noteLabel(note) {
      return note.title || t("common.untitled");
    }

    function close() {
      if (uploading.value) return;
      emit("close");
    }

    function choose(file) {
      if (uploading.value) return;
      emit("select", file);
    }

    function pickLocal() {
      if (uploading.value) return;
      uploadError.value = "";
      uploadInput.value?.click();
    }

    function onUploadChange(event) {
      const list = Array.from(event.target.files || []);
      event.target.value = "";
      uploadMany(list);
    }

    function onDragOver(event) {
      if (uploading.value) return;
      event.preventDefault();
      if (event.dataTransfer) event.dataTransfer.dropEffect = "copy";
      dragActive.value = true;
    }

    function onDrop(event) {
      dragActive.value = false;
      if (uploading.value) return;
      uploadMany(Array.from(event.dataTransfer?.files || []));
    }

    async function uploadMany(list) {
      const chosen = Array.from(list || []).filter(Boolean);
      if (!chosen.length || uploading.value) return;
      uploadError.value = "";
      uploading.value = true;
      const uploaded = [];
      const errors = [];
      try {
        for (let index = 0; index < chosen.length; index += 1) {
          const file = chosen[index];
          uploadStatus.value = t("files.uploadProgress", { current: index + 1, total: chosen.length });
          const label = file.name || t("attachments.file");
          if (file.size > MAX_UPLOAD_BYTES) {
            errors.push(t("files.uploadTooLarge", { name: label }));
            continue;
          }
          try {
            const res = await api.attachment(file);
            if (!res?.url) {
              errors.push(t("files.uploadFailed", { name: label }));
              continue;
            }
            const filename = res.filename || file.name || res.name || "";
            uploaded.push({
              ...res,
              filename,
              size: Number.isFinite(Number(res.size)) ? Number(res.size) : file.size,
              contentType: res.contentType || "",
            });
          } catch (err) {
            if (err?.message) {
              errors.push(t("files.uploadFailedDetail", { name: label, message: err.message }));
            } else {
              errors.push(t("files.uploadFailed", { name: label }));
            }
          }
        }
      } finally {
        uploading.value = false;
        uploadStatus.value = "";
      }
      if (errors.length) {
        uploadError.value = errors.join(" ");
        if (uploaded.length) toast(errors[0], { type: "error", timeout: 5000 });
      }
      if (uploaded.length) emit("select-many", uploaded);
    }

    onMounted(async () => {
      await load();
      await nextTick();
      searchEl.value?.focus();
    });

    return {
      files,
      filtered,
      loading,
      query,
      searchEl,
      uploadInput,
      uploading,
      uploadStatus,
      uploadError,
      dragActive,
      isImage,
      isVideo,
      noteLabel,
      close,
      choose,
      pickLocal,
      onUploadChange,
      onDragOver,
      onDrop,
      formatBytes,
      t,
    };
  },
  template: `
<div class="overlay overlay--center" data-pane-no-activate @click.self="close">
  <div class="modal file-picker" role="dialog" aria-modal="true" :aria-label="t('files.insertTitle')" @keydown.esc.prevent="close">
    <div class="modal__head">
      <div class="modal__head-copy">
        <div class="modal__eyebrow"><AppIcon name="hard-drive" :size="12" /> {{ t('files.insert') }}</div>
        <h2 class="modal__title">{{ t('files.insertTitle') }}</h2>
        <p class="modal__sub">{{ t('files.insertDesc') }}</p>
      </div>
      <button class="icon-btn modal__close" type="button" :disabled="uploading" :aria-label="t('common.close')" @click="close">
        <AppIcon name="x" :size="16" />
      </button>
    </div>

    <div
      class="file-picker__upload"
      :class="{ 'is-dragging': dragActive, 'is-busy': uploading }"
      @dragover="onDragOver"
      @dragleave.prevent="dragActive = false"
      @drop.prevent="onDrop"
    >
      <span class="file-picker__upload-icon"><AppIcon name="upload" :size="16" /></span>
      <span class="file-picker__upload-copy">
        <strong>{{ uploading ? uploadStatus : t('files.uploadTitle') }}</strong>
        <span>{{ t('files.uploadHint') }}</span>
      </span>
      <button class="btn btn--sm" type="button" :disabled="uploading" @click="pickLocal">
        <AppIcon name="upload" :size="12" /> {{ uploading ? t('files.uploading') : t('files.upload') }}
      </button>
      <input ref="uploadInput" type="file" multiple hidden @change="onUploadChange">
    </div>
    <p v-if="uploadError" class="file-picker__error" role="alert">{{ uploadError }}</p>

    <div class="file-picker__search">
      <AppIcon name="search" :size="14" />
      <input
        ref="searchEl"
        v-model="query"
        type="search"
        :placeholder="t('files.search')"
        :aria-label="t('files.search')"
        autocomplete="off"
      >
    </div>

    <div class="file-picker__body">
      <div v-if="loading" class="settings-note">{{ t('settings.common.loading') }}</div>
      <div v-else-if="!files.length" class="settings-note">{{ t('files.insertEmpty') }}</div>
      <div v-else-if="!filtered.length" class="settings-note">{{ t('files.noMatch') }}</div>
      <div v-else class="file-picker__list">
        <button v-for="file in filtered" :key="file.name" class="file-picker__item" type="button" :disabled="uploading" @click="choose(file)">
          <span class="file-picker__thumb">
            <img v-if="isImage(file)" :src="file.url" alt="" loading="lazy" decoding="async">
            <AppIcon v-else :name="isVideo(file) ? 'play' : 'file-text'" :size="18" />
          </span>
          <span class="file-picker__copy">
            <span class="file-picker__name" :title="file.name">{{ file.name }}</span>
            <span class="file-picker__meta">{{ formatBytes(file.size) }}<template v-if="file.notes && file.notes.length"> · {{ t('settings.files.usedBy') }} {{ noteLabel(file.notes[0]) }}</template></span>
          </span>
          <span v-if="!file.used" class="file-picker__badge">{{ t('settings.files.unusedBadge') }}</span>
          <span class="file-picker__action"><AppIcon name="plus" :size="12" /> {{ t('files.insertLabel') }}</span>
        </button>
      </div>
    </div>

    <div class="modal__foot file-picker__foot">
      <span>{{ t('files.insertHint') }}</span>
      <button class="btn btn--sm" type="button" :disabled="uploading" @click="close">{{ t('common.close') }}</button>
    </div>
  </div>
</div>
`,
};
