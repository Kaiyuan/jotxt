import { computed, ref } from "vue";
import AppIcon from "./Icon.js";
import { state, toast, logout } from "../store.js";
import { api } from "../lib/api.js";
import { t } from "../lib/i18n.js";
import { copyText } from "../lib/clipboard.js";

export default {
  name: "SettingsAccount",
  components: { AppIcon },
  setup() {
    const email = ref(state.user?.email || "");
    const current = ref("");
    const next = ref("");
    const confirm = ref("");
    const savingEmail = ref(false);
    const savingPassword = ref(false);
    const profileURL = computed(() => `${location.origin}/u/${encodeURIComponent(state.user?.username || "")}`);

    async function saveEmail() {
      if (savingEmail.value) return;
      savingEmail.value = true;
      try {
        const res = await api.updateMe({ email: email.value });
        state.user = { ...state.user, ...res.user };
        toast(t("settings.account.saved"));
      } catch (err) {
        toast(err.message, { type: "error" });
      } finally {
        savingEmail.value = false;
      }
    }

    async function changePassword() {
      if (savingPassword.value) return;
      if (next.value !== confirm.value) {
        toast(t("settings.account.mismatch"), { type: "error" });
        return;
      }
      if (next.value.length < 10) {
        toast(t("settings.account.weak"), { type: "error" });
        return;
      }
      savingPassword.value = true;
      try {
        await api.changePassword({ currentPassword: current.value, newPassword: next.value });
        current.value = "";
        next.value = "";
        confirm.value = "";
        toast(t("settings.account.passwordChanged"));
      } catch (err) {
        toast(err.message, { type: "error" });
      } finally {
        savingPassword.value = false;
      }
    }

    async function copyProfile() {
      const ok = await copyText(profileURL.value);
      toast(ok ? t("settings.account.linkCopied") : t("toast.linkCopyFailed"), { type: ok ? "success" : "error" });
    }

    return {
      state,
      email,
      current,
      next,
      confirm,
      savingEmail,
      savingPassword,
      profileURL,
      saveEmail,
      changePassword,
      copyProfile,
      logout,
      t,
    };
  },
  template: `
<div>
  <div class="settings-group">
    <div class="settings-group__title">{{ t('settings.account.profile') }}</div>
    <div class="setting-row">
      <div class="setting-row__copy">
        <div class="setting-row__title">{{ t('settings.account.username') }}</div>
        <div class="setting-row__desc">@{{ state.user?.username }}</div>
      </div>
      <span class="chip">{{ state.user?.role === 'admin' ? t('settings.account.roleAdmin') : t('settings.account.roleMember') }}</span>
    </div>
    <form class="settings-form" @submit.prevent="saveEmail">
      <label class="settings-field">
        <span>{{ t('settings.account.email') }}</span>
        <input v-model="email" type="email" autocomplete="email" maxlength="254" required>
        <small>{{ t('settings.account.emailDesc') }}</small>
      </label>
      <div class="settings-actions">
        <button class="btn btn--sm" type="submit" :disabled="savingEmail">
          <AppIcon name="check" :size="12" /> {{ t('settings.account.saveEmail') }}
        </button>
      </div>
    </form>
    <div class="setting-row">
      <div class="setting-row__copy">
        <div class="setting-row__title">{{ t('settings.account.publicProfile') }}</div>
        <div class="setting-row__desc">{{ t('settings.account.publicProfileDesc') }} <code>{{ profileURL }}</code></div>
      </div>
      <button class="btn btn--sm" type="button" @click="copyProfile">
        <AppIcon name="link" :size="12" /> {{ t('settings.account.copyLink') }}
      </button>
    </div>
  </div>

  <div class="settings-group">
    <div class="settings-group__title">{{ t('settings.account.password') }}</div>
    <form class="settings-form" @submit.prevent="changePassword">
      <label class="settings-field">
        <span>{{ t('settings.account.currentPassword') }}</span>
        <input v-model="current" type="password" autocomplete="current-password" required>
      </label>
      <label class="settings-field">
        <span>{{ t('settings.account.newPassword') }}</span>
        <input v-model="next" type="password" autocomplete="new-password" minlength="10" required>
      </label>
      <label class="settings-field">
        <span>{{ t('settings.account.confirmPassword') }}</span>
        <input v-model="confirm" type="password" autocomplete="new-password" minlength="10" required>
      </label>
      <div class="settings-actions">
        <button class="btn btn--primary btn--sm" type="submit" :disabled="savingPassword">
          <AppIcon name="keyboard" :size="12" /> {{ t('settings.account.changePassword') }}
        </button>
      </div>
    </form>
  </div>

  <div class="settings-group">
    <div class="settings-group__title">{{ t('settings.account.session') }}</div>
    <div class="setting-row">
      <div class="setting-row__copy">
        <div class="setting-row__title">{{ t('settings.account.logout') }}</div>
        <div class="setting-row__desc">{{ t('settings.account.logoutDesc') }}</div>
      </div>
      <button class="btn btn--sm" type="button" @click="logout">
        <AppIcon name="log-out" :size="12" /> {{ t('settings.account.logout') }}
      </button>
    </div>
  </div>
</div>
`,
};
