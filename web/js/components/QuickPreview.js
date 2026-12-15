import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import AppIcon from "./Icon.js";
import { t } from "../lib/i18n.js";
import { formatBytes } from "../lib/format.js";

const TEXT_PREVIEW_LIMIT = 200_000;

export default {
  name: "QuickPreview",
  components: { AppIcon },
  props: {
    item: { type: Object, required: true },
  },
  emits: ["close"],
  setup(props, { emit }) {
    const closeBtn = ref(null);
    const text = ref("");
    const textState = ref("idle");
    const truncated = ref(false);

    const icon = computed(() => {
      switch (props.item.kind) {
        case "video":
          return "play";
        case "audio":
          return "music";
        case "pdf":
        case "text":
          return "file-text";
        case "image":
          return "eye";
        default:
          return "paperclip";
      }
    });

    const meta = computed(() => {
      const parts = [];
      parts.push(props.item.ext ? props.item.ext.toUpperCase() : t("attachments.file"));
      if (Number(props.item.size) > 0) parts.push(formatBytes(props.item.size));
      return parts.join(" · ");
    });

    function close() {
      emit("close");
    }

    function onKeydown(event) {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        close();
      }
    }

    async function loadText() {
      if (props.item.kind !== "text") return;
      text.value = "";
      truncated.value = false;
      textState.value = "loading";
      try {
        const res = await fetch(props.item.url, { credentials: "same-origin" });
        if (!res.ok) throw new Error(`Request failed (${res.status})`);
        const body = await res.text();
        truncated.value = body.length > TEXT_PREVIEW_LIMIT;
        text.value = truncated.value ? body.slice(0, TEXT_PREVIEW_LIMIT) : body;
        textState.value = "ready";
      } catch (err) {
        textState.value = "error";
      }
    }

    watch(
      () => [props.item.url, props.item.kind],
      loadText,
      { immediate: true }
    );

    onMounted(async () => {
      window.addEventListener("keydown", onKeydown, true);
      await nextTick();
      closeBtn.value?.focus();
    });

    onBeforeUnmount(() => {
      window.removeEventListener("keydown", onKeydown, true);
    });

    return {
      closeBtn,
      text,
      textState,
      truncated,
      icon,
      meta,
      close,
      t,
      formatBytes,
    };
  },
  template: `
<div class="overlay overlay--center preview-overlay" data-pane-no-activate @click.self="close">
  <div
    class="modal quick-preview"
    role="dialog"
    aria-modal="true"
    :aria-label="t('attachments.previewAria', { name: item.name })"
  >
    <div class="quick-preview__head">
      <div class="quick-preview__copy">
        <div class="modal__eyebrow">
          <AppIcon :name="icon" :size="12" /> {{ t('attachments.preview') }}
        </div>
        <h2 class="quick-preview__title" :title="item.name">{{ item.name }}</h2>
        <div class="quick-preview__meta">{{ meta }}</div>
      </div>
      <div class="quick-preview__actions">
        <a class="btn btn--ghost btn--sm" :href="item.url" :download="item.name">
          <AppIcon name="download" :size="12" /> {{ t('attachments.download') }}
        </a>
        <button
          ref="closeBtn"
          class="icon-btn"
          type="button"
          :aria-label="t('common.close')"
          :title="t('common.close')"
          @click="close"
        >
          <AppIcon name="x" :size="16" />
        </button>
      </div>
    </div>

    <div class="quick-preview__body" :class="'quick-preview__body--' + item.kind">
      <template v-if="item.kind === 'image'">
        <img class="quick-preview__image" :src="item.url" :alt="item.name" decoding="async">
      </template>

      <template v-else-if="item.kind === 'video'">
        <video class="quick-preview__video" :src="item.url" controls playsinline preload="metadata"></video>
      </template>

      <template v-else-if="item.kind === 'audio'">
        <div class="quick-preview__audio">
          <span class="quick-preview__audio-icon"><AppIcon name="music" :size="32" /></span>
          <audio class="quick-preview__audio-player" :src="item.url" controls preload="metadata"></audio>
        </div>
      </template>

      <template v-else-if="item.kind === 'pdf'">
        <iframe class="quick-preview__frame" :src="item.url" :title="item.name"></iframe>
      </template>

      <template v-else-if="item.kind === 'text'">
        <div v-if="textState === 'loading'" class="quick-preview__status">
          <AppIcon name="loader" :size="18" /> {{ t('attachments.loadingText') }}
        </div>
        <div v-else-if="textState === 'error'" class="quick-preview__status">
          <AppIcon name="alert" :size="18" /> {{ t('attachments.textFailed') }}
        </div>
        <pre v-else class="quick-preview__text">{{ text }}</pre>
        <p v-if="textState === 'ready' && truncated" class="quick-preview__note">
          {{ t('attachments.textTruncated') }}
        </p>
      </template>

      <template v-else>
        <div class="quick-preview__fallback">
          <span class="quick-preview__fallback-icon"><AppIcon name="paperclip" :size="28" /></span>
          <strong :title="item.name">{{ item.name }}</strong>
          <p>{{ t('attachments.noPreview') }}</p>
          <a class="btn btn--primary btn--sm" :href="item.url" :download="item.name">
            <AppIcon name="download" :size="12" /> {{ t('attachments.download') }}
          </a>
        </div>
      </template>
    </div>
  </div>
</div>
`,
};
