import AppIcon from "./Icon.js";
import { state, resolveConfirm } from "../store.js";
import { t } from "../lib/i18n.js";

export default {
  name: "ConfirmModal",
  components: { AppIcon },
  setup() {
    return { state, resolveConfirm, t };
  },
  template: `
<div v-if="state.confirm" class="overlay overlay--center" @click.self="resolveConfirm(false)">
  <div class="modal confirm" role="alertdialog" aria-modal="true" :aria-label="state.confirm.title">
    <div class="modal__head">
      <div class="modal__head-copy">
        <div class="modal__eyebrow"><AppIcon name="alert" :size="12" /> {{ t('confirm.eyebrow') }}</div>
        <h2 class="modal__title">{{ state.confirm.title }}</h2>
      </div>
      <button class="icon-btn modal__close" type="button" :aria-label="t('common.close')" @click="resolveConfirm(false)">
        <AppIcon name="x" :size="16" />
      </button>
    </div>
    <div class="confirm__body">{{ state.confirm.message }}</div>
    <label v-if="state.confirm.checkbox" class="confirm__option">
      <input v-model="state.confirm.checkbox.checked" type="checkbox">
      <span>{{ state.confirm.checkbox.label }}</span>
    </label>
    <div class="confirm__actions">
      <button class="btn btn--sm" type="button" @click="resolveConfirm(false)">{{ t('confirm.cancel') }}</button>
      <button class="btn btn--sm" :class="state.confirm.danger ? 'btn--danger' : 'btn--primary'" type="button" @click="resolveConfirm(true)">
        {{ state.confirm.confirmLabel || t('confirm.confirm') }}
      </button>
    </div>
  </div>
</div>
`,
};
