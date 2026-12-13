import { computed, nextTick, onMounted, ref } from "vue";
import AppIcon from "./Icon.js";
import { api } from "../lib/api.js";
import { t } from "../lib/i18n.js";
import { formatBytes } from "../lib/format.js";

const IMAGE_NAME = /\.(png|jpe?g|webp|gif)$/i;
const VIDEO_NAME = /\.(mp4|webm|mov|ogv|ogg)$/i;

export default {
  name: "FileInsertModal",
  components: { AppIcon },
  emits: ["close", "select"],
  setup(props, { emit }) {
    const files = ref([]);
    const loading = ref(true);
    const query = ref("");
    const searchEl = ref(null);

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
      return IMAGE_NAME.test(file.name || "");
    }

    function isVideo(file) {
      return VIDEO_NAME.test(file.name || "");
    }

    function noteLabel(note) {
      return note.title || t("common.untitled");
    }

    function choose(file) {
      emit("select", file);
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
      isImage,
      isVideo,
      noteLabel,
      choose,
      formatBytes,
      t,
    };
  },
  template: `
<div class="overlay overlay--center" @click.self="$emit('close')">
  <div class="modal file-picker" role="dialog" aria-modal="true" :aria-label="t('files.insertTitle')" @keydown.esc.prevent="$emit('close')">
    <div class="modal__head">
      <div class="modal__head-copy">
        <div class="modal__eyebrow"><AppIcon name="hard-drive" :size="12" /> {{ t('files.insert') }}</div>
        <h2 class="modal__title">{{ t('files.insertTitle') }}</h2>
        <p class="modal__sub">{{ t('files.insertDesc') }}</p>
      </div>
      <button class="icon-btn modal__close" type="button" :aria-label="t('common.close')" @click="$emit('close')">
        <AppIcon name="x" :size="16" />
      </button>
    </div>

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
        <button v-for="file in filtered" :key="file.name" class="file-picker__item" type="button" @click="choose(file)">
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
      <button class="btn btn--sm" type="button" @click="$emit('close')">{{ t('common.close') }}</button>
    </div>
  </div>
</div>
`,
};
