import AppIcon from "./Icon.js";
import { state, dismissToast } from "../store.js";

export default {
  name: "ToastStack",
  components: { AppIcon },
  setup() {
    function act(toast) {
      const action = toast.action;
      dismissToast();
      action?.run?.();
    }
    return { state, dismissToast, act };
  },
  template: `
<div class="toasts" aria-live="polite" aria-atomic="true">
  <div v-if="state.toast" :key="state.toast.id" class="toast" :class="{ 'toast--error': state.toast.type === 'error' }">
    <AppIcon :name="state.toast.type === 'error' ? 'alert' : 'check-circle'" :size="14" />
    <span>{{ state.toast.message }}</span>
    <button v-if="state.toast.action" class="toast__action" type="button" @click="act(state.toast)">
      {{ state.toast.action.label }}
    </button>
  </div>
</div>
`,
};
