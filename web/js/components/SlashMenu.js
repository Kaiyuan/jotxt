import { computed } from "vue";
import AppIcon from "./Icon.js";
import { t } from "../lib/i18n.js";

export default {
  name: "SlashMenu",
  components: { AppIcon },
  props: {
    commands: { type: Array, default: () => [] },
    activeIndex: { type: Number, default: 0 },
    position: { type: Object, default: () => ({ top: 0, left: 0 }) },
  },
  emits: ["select", "hover"],
  setup(props, { emit }) {
    const groups = computed(() => {
      const out = [];
      let flat = 0;
      for (const cmd of props.commands) {
        let group = out.find((g) => g.name === cmd.section);
        if (!group) {
          group = { name: cmd.section, items: [] };
          out.push(group);
        }
        group.items.push({ ...cmd, index: flat++ });
      }
      return out;
    });

    const style = computed(() => ({
      top: `${props.position.top}px`,
      left: `${props.position.left}px`,
    }));

    return { groups, style, emit, t };
  },
  template: `
<div class="slash-menu" :style="style" role="listbox" :aria-label="t('slash.label')">
  <div class="slash-menu__head">
    <span>{{ t('slash.label') }}</span>
    <kbd>esc</kbd>
  </div>
  <div class="slash-menu__list" v-if="groups.length">
    <template v-for="group in groups" :key="group.name">
      <div class="slash-menu__section">{{ group.name }}</div>
      <button
        v-for="cmd in group.items"
        :key="cmd.type"
        class="slash-item"
        :class="{ 'is-active': cmd.index === activeIndex }"
        type="button"
        role="option"
        :aria-selected="cmd.index === activeIndex"
        @mouseenter="emit('hover', cmd.index)"
        @click="emit('select', cmd)"
      >
        <span class="slash-item__icon"><AppIcon :name="cmd.icon" :size="15" /></span>
        <span class="slash-item__copy">
          <span class="slash-item__name">{{ cmd.name }}</span>
          <span class="slash-item__desc">{{ cmd.desc }}</span>
        </span>
        <span class="slash-item__key">{{ cmd.key }}</span>
      </button>
    </template>
  </div>
  <div v-else class="slash-menu__empty">
    {{ t('slash.empty') }}
  </div>
  <div class="slash-menu__foot">
    <span><kbd>↑</kbd><kbd>↓</kbd> {{ t('slash.navigate') }}</span>
    <span><kbd>↵</kbd> {{ t('slash.insert') }}</span>
    <span style="margin-left:auto">{{ t('slash.close') }} <kbd>esc</kbd></span>
  </div>
</div>
`,
};
