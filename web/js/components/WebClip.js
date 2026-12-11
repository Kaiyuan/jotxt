import { computed, ref } from "vue";
import AppIcon from "./Icon.js";
import { formatRelative } from "../lib/format.js";
import { t } from "../lib/i18n.js";

export default {
  name: "WebClip",
  components: { AppIcon },
  props: {
    block: { type: Object, required: true },
  },
  setup(props) {
    const expanded = ref(false);
    const html = computed(() => props.block.props?.html || "");
    const sourceUrl = computed(() => props.block.props?.sourceUrl || "");
    const sourceTitle = computed(() => props.block.props?.sourceTitle || "");
    const sourceLabel = computed(() => {
      if (sourceTitle.value) return sourceTitle.value;
      try {
        return new URL(sourceUrl.value).hostname.replace(/^www\./, "");
      } catch (err) {
        return "";
      }
    });
    const capturedLabel = computed(() => {
      const at = props.block.props?.capturedAt;
      return at ? t("clip.captured", { time: formatRelative(at) }) : "";
    });
    const bodyStyle = computed(() => {
      const style = {};
      if (props.block.props?.background) style.background = props.block.props.background;
      if (props.block.props?.color) style.color = props.block.props.color;
      return style;
    });

    return { expanded, html, sourceUrl, sourceTitle, sourceLabel, capturedLabel, bodyStyle, t };
  },
  template: `
<figure class="webclip" :class="{ 'is-expanded': expanded }">
  <div class="webclip__head">
    <span class="webclip__badge"><AppIcon name="link" :size="11" /> {{ t('clip.badge') }}</span>
    <a
      v-if="sourceUrl"
      class="webclip__source"
      :href="sourceUrl"
      target="_blank"
      rel="noopener noreferrer nofollow"
      :title="sourceTitle || sourceUrl"
    >{{ sourceLabel || t('clip.source') }}</a>
    <span v-else class="webclip__source">{{ t('clip.source') }}</span>
    <span v-if="capturedLabel" class="webclip__time">{{ capturedLabel }}</span>
    <button v-if="html" class="webclip__toggle" type="button" @click.stop="expanded = !expanded">
      {{ expanded ? t('clip.collapse') : t('clip.expand') }}
    </button>
  </div>
  <div v-if="html" class="webclip__frame" :class="{ 'is-expanded': expanded }">
    <div class="webclip__body" :style="bodyStyle" v-html="html"></div>
  </div>
  <p v-else class="webclip__fallback">{{ block.text }}</p>
  <figcaption v-if="sourceUrl" class="webclip__foot">
    <a :href="sourceUrl" target="_blank" rel="noopener noreferrer nofollow">{{ t('clip.openSource') }}</a>
  </figcaption>
</figure>
`,
};
