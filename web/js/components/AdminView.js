import { computed, onMounted, reactive, ref, watch } from "vue";
import AppIcon from "./Icon.js";
import { askConfirm, state, toast } from "../store.js";
import { api } from "../lib/api.js";
import { t } from "../lib/i18n.js";
import { formatRelative, formatShortDate } from "../lib/format.js";
import { copyText } from "../lib/clipboard.js";

export default {
  name: "AdminView",
  components: { AppIcon },
  setup() {
    const tab = ref("overview");
    const loading = ref(true);
    const overview = ref(null);
    const users = ref([]);
    const invites = ref([]);
    const adminPages = ref([]);
    const presets = ref([]);
    const plugins = ref([]);
    const pluginDir = ref("");
    const userQuery = ref("");
    const pageQuery = ref("");
    const publicOnly = ref(false);
    const site = reactive({});
    const smtpPassword = ref("");
    const clearSmtp = ref(false);
    const aiKey = ref("");
    const clearAI = ref(false);
    const inviteLink = ref("");
    const testTo = ref(state.user?.email || "");
    const newUser = reactive({ username: "", email: "", password: "", role: "user" });
    const newInvite = reactive({ email: "", role: "user", days: 7 });

    const stats = computed(() => overview.value?.stats || {});
    const audit = computed(() => overview.value?.audit || []);
    const tabs = computed(() => [
      { id: "overview", label: t("admin.tab.overview"), icon: "bar-chart" },
      { id: "users", label: t("admin.tab.users"), icon: "user" },
      { id: "invites", label: t("admin.tab.invites"), icon: "link" },
      { id: "email", label: t("admin.tab.email"), icon: "message-square" },
      { id: "ai", label: t("admin.tab.ai"), icon: "sparkles" },
      { id: "plugins", label: t("admin.tab.plugins"), icon: "zap" },
      { id: "data", label: t("admin.tab.data"), icon: "database" },
    ]);
    const selectedPreset = computed(() => presets.value.find((p) => p.id === site.defaultAiProvider));

    function bytes(value) {
      const n = Number(value) || 0;
      if (n < 1024) return `${n} B`;
      if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
      if (n < 1024 * 1024 * 1024) return `${(n / 1024 / 1024).toFixed(1)} MB`;
      return `${(n / 1024 / 1024 / 1024).toFixed(2)} GB`;
    }

    async function loadOverview() {
      try {
        overview.value = await api.adminOverview();
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function loadUsers() {
      try {
        const res = await api.adminUsers(userQuery.value);
        users.value = res.users || [];
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function loadInvites() {
      try {
        const res = await api.adminInvites();
        invites.value = res.invites || [];
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function loadSettings() {
      try {
        const res = await api.adminSettings();
        for (const key of Object.keys(site)) delete site[key];
        Object.assign(site, res.settings || {});
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function loadPages() {
      try {
        const params = new URLSearchParams();
        if (pageQuery.value) params.set("q", pageQuery.value);
        if (publicOnly.value) params.set("public", "1");
        const query = params.toString();
        const res = await api.adminPages(query ? `?${query}` : "");
        adminPages.value = res.pages || [];
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function loadPresets() {
      try {
        const res = await api.aiPresets();
        presets.value = res.presets || [];
      } catch (err) {
        /* presets are optional */
      }
    }

    async function loadPlugins() {
      try {
        const res = await api.adminPlugins();
        plugins.value = res.plugins || [];
        pluginDir.value = res.dir || "";
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function togglePlugin(plugin) {
      try {
        const res = await api.adminSetPlugin(plugin.id, !plugin.enabled);
        Object.assign(plugin, res.plugin);
        toast(plugin.enabled ? t("admin.plugins.enabledToast") : t("admin.plugins.disabledToast"));
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function saveSettings(extra, messageKey) {
      try {
        const payload = { ...site, ...extra };
        const res = await api.adminSaveSettings(payload);
        Object.assign(site, res.settings || {});
        smtpPassword.value = "";
        aiKey.value = "";
        clearSmtp.value = false;
        clearAI.value = false;
        toast(t(messageKey));
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    function saveAccess() {
      return saveSettings({}, "admin.users.updated");
    }

    function saveEmail() {
      return saveSettings({
        smtpPassword: smtpPassword.value,
        clearSmtpPassword: clearSmtp.value,
      }, "admin.email.saved");
    }

    function saveAI() {
      return saveSettings({
        defaultAiKey: aiKey.value,
        clearAiKey: clearAI.value,
      }, "admin.ai.saved");
    }

    function onProvider() {
      const preset = selectedPreset.value;
      if (!preset) return;
      if (preset.baseUrl) site.defaultAiBaseUrl = preset.baseUrl;
      if (preset.defaultModel) site.defaultAiModel = preset.defaultModel;
    }

    async function testEmail() {
      try {
        await api.adminTestEmail(testTo.value);
        toast(t("admin.email.testSent"));
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function createUser() {
      try {
        await api.adminCreateUser({ ...newUser });
        newUser.username = "";
        newUser.email = "";
        newUser.password = "";
        newUser.role = "user";
        toast(t("admin.users.created"));
        await loadUsers();
        await loadOverview();
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function saveUser(user) {
      try {
        const res = await api.adminPatchUser(user.id, {
          role: user.role,
          status: user.status,
          aiQuota: Number(user.aiQuota),
        });
        Object.assign(user, res.user);
        toast(t("admin.users.updated"));
        await loadOverview();
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function resetPassword(user) {
      const password = window.prompt(`${t("admin.users.newPassword")} · @${user.username}`);
      if (!password) return;
      try {
        await api.adminSetPassword(user.id, password);
        toast(t("admin.users.passwordSet"));
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    function deleteUser(user) {
      if (user.id === state.user?.id) {
        toast(t("admin.users.delete"), { type: "error" });
        return;
      }
      askConfirm({
        title: t("admin.users.deleteTitle"),
        message: t("admin.users.deleteMessage", { username: user.username }),
        confirmLabel: t("admin.users.delete"),
        onConfirm: async () => {
          try {
            await api.adminDeleteUser(user.id);
            toast(t("admin.users.deleted"));
            await loadUsers();
            await loadOverview();
          } catch (err) {
            toast(err.message, { type: "error" });
          }
        },
      });
    }

    async function createInvite() {
      try {
        const res = await api.adminCreateInvite({ ...newInvite, days: Number(newInvite.days) });
        inviteLink.value = res.url;
        newInvite.email = "";
        toast(t(res.emailError ? "admin.invites.emailFailed" : "admin.invites.created"));
        if (res.emailError) toast(res.emailError, { type: "error" });
        await loadInvites();
      } catch (err) {
        toast(err.message, { type: "error" });
      }
    }

    async function copyInvite(link) {
      const ok = await copyText(link);
      toast(ok ? t("admin.invites.copy") : t("toast.linkCopyFailed"), { type: ok ? "success" : "error" });
    }

    function deleteInvite(invite) {
      askConfirm({
        title: t("admin.invites.delete"),
        message: invite.email || invite.id,
        confirmLabel: t("admin.invites.delete"),
        onConfirm: async () => {
          try {
            await api.adminDeleteInvite(invite.id);
            toast(t("admin.invites.deleted"));
            await loadInvites();
          } catch (err) {
            toast(err.message, { type: "error" });
          }
        },
      });
    }

    function purgeTrash() {
      askConfirm({
        title: t("admin.data.purge"),
        message: t("admin.data.purgeConfirm"),
        confirmLabel: t("admin.data.purge"),
        onConfirm: async () => {
          try {
            const res = await api.adminPurgeTrash();
            toast(`${t("admin.data.purged")} · ${res.deleted}`);
            await loadOverview();
          } catch (err) {
            toast(err.message, { type: "error" });
          }
        },
      });
    }

    function publicURL(row) {
      return `/u/${encodeURIComponent(row.ownerUsername)}/${encodeURIComponent(row.publicSlug)}`;
    }

    function deletePage(row) {
      askConfirm({
        title: t("admin.data.delete"),
        message: t("admin.data.deleteConfirm"),
        confirmLabel: t("admin.data.delete"),
        onConfirm: async () => {
          try {
            await api.adminDeletePage(row.id);
            toast(t("admin.data.deleted"));
            await loadPages();
            await loadOverview();
          } catch (err) {
            toast(err.message, { type: "error" });
          }
        },
      });
    }

    async function refreshTab() {
      if (tab.value === "overview") await loadOverview();
      else if (tab.value === "users") { await loadUsers(); await loadSettings(); }
      else if (tab.value === "invites") await loadInvites();
      else if (tab.value === "email") await loadSettings();
      else if (tab.value === "ai") { await loadSettings(); await loadPresets(); }
      else if (tab.value === "plugins") await loadPlugins();
      else if (tab.value === "data") { await loadOverview(); await loadPages(); }
    }

    watch(tab, refreshTab);
    onMounted(async () => {
      loading.value = true;
      await Promise.all([loadOverview(), loadSettings(), loadPresets()]);
      loading.value = false;
    });

    return {
      state,
      tab,
      loading,
      overview,
      users,
      invites,
      adminPages,
      presets,
      plugins,
      pluginDir,
      userQuery,
      pageQuery,
      publicOnly,
      site,
      smtpPassword,
      clearSmtp,
      aiKey,
      clearAI,
      inviteLink,
      testTo,
      newUser,
      newInvite,
      stats,
      audit,
      tabs,
      selectedPreset,
      bytes,
      formatRelative,
      formatShortDate,
      loadOverview,
      loadUsers,
      loadInvites,
      loadSettings,
      loadPages,
      loadPlugins,
      togglePlugin,
      saveAccess,
      saveEmail,
      saveAI,
      onProvider,
      testEmail,
      createUser,
      saveUser,
      resetPassword,
      deleteUser,
      createInvite,
      copyInvite,
      deleteInvite,
      purgeTrash,
      publicURL,
      deletePage,
      refreshTab,
      t,
    };
  },
  template: `
<div class="view admin-page">
  <div class="admin-page__inner">
    <div class="page-head">
      <div>
        <div class="page-head__eyebrow"><span class="dot dot--accent"></span> {{ t('admin.title') }}</div>
        <h1>{{ t('admin.title') }}</h1>
        <p>{{ t('admin.sub') }}</p>
      </div>
      <button class="btn btn--sm" type="button" @click="refreshTab">
        <AppIcon name="refresh" :size="12" /> {{ t('admin.common.refresh') }}
      </button>
    </div>

    <nav class="admin-tabs" role="tablist">
      <button v-for="item in tabs" :key="item.id" class="admin-tab" :class="{ 'is-active': tab === item.id }" type="button" role="tab" :aria-selected="tab === item.id" @click="tab = item.id">
        <AppIcon :name="item.icon" :size="13" /> {{ item.label }}
      </button>
    </nav>

    <template v-if="tab === 'overview'">
      <div class="admin-grid admin-grid--stats">
        <div class="admin-stat"><span>{{ t('admin.overview.users') }}</span><strong>{{ stats.users || 0 }}</strong></div>
        <div class="admin-stat"><span>{{ t('admin.overview.admins') }}</span><strong>{{ stats.admins || 0 }}</strong></div>
        <div class="admin-stat"><span>{{ t('admin.overview.pages') }}</span><strong>{{ stats.pages || 0 }}</strong></div>
        <div class="admin-stat"><span>{{ t('admin.overview.publicPages') }}</span><strong>{{ stats.publicPages || 0 }}</strong></div>
        <div class="admin-stat"><span>{{ t('admin.overview.blocks') }}</span><strong>{{ stats.blocks || 0 }}</strong></div>
        <div class="admin-stat"><span>{{ t('admin.overview.trash') }}</span><strong>{{ stats.trash || 0 }}</strong></div>
        <div class="admin-stat"><span>{{ t('admin.overview.aiRequests') }}</span><strong>{{ stats.aiRequests || 0 }}</strong></div>
        <div class="admin-stat"><span>{{ t('admin.overview.database') }}</span><strong>{{ bytes(stats.databaseSize) }}</strong></div>
        <div class="admin-stat"><span>{{ t('admin.overview.files') }}</span><strong>{{ bytes(stats.filesSize) }}</strong></div>
      </div>

      <div class="admin-card">
        <div class="admin-card__head">
          <h2>{{ t('admin.overview.recent') }}</h2>
        </div>
        <div v-if="audit.length" class="admin-audit">
          <div v-for="entry in audit" :key="entry.id" class="admin-audit__row">
            <span class="admin-audit__action">{{ entry.action }}</span>
            <span class="admin-audit__actor">{{ entry.actorName || '—' }}</span>
            <span class="admin-audit__target">{{ entry.target }}</span>
            <span class="admin-audit__time">{{ formatRelative(entry.createdAt) }}</span>
          </div>
        </div>
        <p v-else class="admin-empty">{{ t('admin.overview.noActivity') }}</p>
      </div>
    </template>

    <template v-else-if="tab === 'users'">
      <div class="admin-card">
        <div class="admin-card__head">
          <h2>{{ t('admin.users.title') }}</h2>
          <input v-model="userQuery" type="search" class="admin-search" :placeholder="t('admin.users.search')" @input="loadUsers">
        </div>
        <div class="admin-form-row">
          <label class="settings-field"><span>{{ t('admin.users.username') }}</span><input v-model="newUser.username" maxlength="32"></label>
          <label class="settings-field"><span>{{ t('admin.users.email') }}</span><input v-model="newUser.email" type="email" maxlength="254"></label>
          <label class="settings-field"><span>{{ t('admin.users.password') }}</span><input v-model="newUser.password" type="password" minlength="10"></label>
          <label class="settings-field"><span>{{ t('admin.users.role') }}</span>
            <select v-model="newUser.role"><option value="user">{{ t('admin.users.roleUser') }}</option><option value="admin">{{ t('admin.users.roleAdmin') }}</option></select>
          </label>
          <button class="btn btn--primary btn--sm" type="button" @click="createUser"><AppIcon name="plus" :size="12" /> {{ t('admin.users.create') }}</button>
        </div>
        <div class="admin-users">
          <div v-for="user in users" :key="user.id" class="admin-user">
            <div class="admin-user__id">
              <strong>{{ user.username }}</strong>
              <span>{{ user.email }}</span>
              <span class="admin-user__meta">{{ user.pageCount }} pages · {{ user.publicCount }} public</span>
            </div>
            <label class="admin-user__field"><span>{{ t('admin.users.role') }}</span>
              <select v-model="user.role"><option value="user">{{ t('admin.users.roleUser') }}</option><option value="admin">{{ t('admin.users.roleAdmin') }}</option></select>
            </label>
            <label class="admin-user__field"><span>{{ t('admin.users.status') }}</span>
              <select v-model="user.status"><option value="active">{{ t('admin.users.active') }}</option><option value="disabled">{{ t('admin.users.disabled') }}</option></select>
            </label>
            <label class="admin-user__field"><span>{{ t('admin.users.quota') }}</span><input v-model.number="user.aiQuota" type="number" min="-1"></label>
            <div class="admin-user__actions">
              <button class="btn btn--sm" type="button" @click="saveUser(user)">{{ t('admin.users.save') }}</button>
              <button class="btn btn--ghost btn--sm" type="button" @click="resetPassword(user)">{{ t('admin.users.reset') }}</button>
              <button class="btn btn--ghost btn--sm" type="button" :disabled="user.id === state.user?.id" @click="deleteUser(user)">{{ t('admin.users.delete') }}</button>
            </div>
          </div>
        </div>
        <p class="admin-hint">{{ t('admin.users.quotaHint') }}</p>
      </div>

      <div class="admin-card">
        <div class="admin-card__head"><h2>{{ t('admin.access.title') }}</h2></div>
        <div class="admin-form-row">
          <label class="settings-field"><span>{{ t('admin.access.siteName') }}</span>
            <input v-model="site.siteName" maxlength="80">
          </label>
        </div>
        <label class="settings-check"><button class="switch" :class="{ 'is-on': site.registrationEnabled }" type="button" role="switch" :aria-checked="site.registrationEnabled" @click="site.registrationEnabled = !site.registrationEnabled"></button><span><strong>{{ t('admin.access.registration') }}</strong><small>{{ t('admin.access.registrationDesc') }}</small></span></label>
        <label class="settings-check"><button class="switch" :class="{ 'is-on': site.inviteRequired }" type="button" role="switch" :aria-checked="site.inviteRequired" @click="site.inviteRequired = !site.inviteRequired"></button><span><strong>{{ t('admin.access.invite') }}</strong><small>{{ t('admin.access.inviteDesc') }}</small></span></label>
        <label class="settings-check"><button class="switch" :class="{ 'is-on': site.publicPagesEnabled }" type="button" role="switch" :aria-checked="site.publicPagesEnabled" @click="site.publicPagesEnabled = !site.publicPagesEnabled"></button><span><strong>{{ t('admin.access.public') }}</strong><small>{{ t('admin.access.publicDesc') }}</small></span></label>
        <div class="settings-actions"><button class="btn btn--primary btn--sm" type="button" @click="saveAccess"><AppIcon name="check" :size="12" /> {{ t('admin.common.save') }}</button></div>
      </div>
    </template>

    <template v-else-if="tab === 'invites'">
      <div class="admin-card">
        <div class="admin-card__head"><h2>{{ t('admin.invites.title') }}</h2></div>
        <p class="settings-note">{{ t('admin.invites.desc') }}</p>
        <div class="admin-form-row">
          <label class="settings-field"><span>{{ t('admin.invites.email') }}</span><input v-model="newInvite.email" type="email" maxlength="254"></label>
          <label class="settings-field"><span>{{ t('admin.invites.role') }}</span><select v-model="newInvite.role"><option value="user">{{ t('admin.users.roleUser') }}</option><option value="admin">{{ t('admin.users.roleAdmin') }}</option></select></label>
          <label class="settings-field"><span>{{ t('admin.invites.days') }}</span><input v-model.number="newInvite.days" type="number" min="1" max="365"></label>
          <button class="btn btn--primary btn--sm" type="button" @click="createInvite">{{ t('admin.invites.create') }}</button>
        </div>
        <div v-if="inviteLink" class="settings-secret">
          <div class="settings-secret__title">{{ t('admin.invites.link') }}</div>
          <code>{{ inviteLink }}</code>
          <button class="btn btn--sm" type="button" @click="copyInvite(inviteLink)">{{ t('admin.invites.copy') }}</button>
        </div>
        <div v-if="!invites.length" class="admin-empty">{{ t('admin.invites.none') }}</div>
        <div v-else class="admin-keys">
          <div v-for="invite in invites" :key="invite.id" class="admin-key-row">
            <div class="admin-key-row__main">
              <strong>{{ invite.email || invite.id }}</strong>
              <span>{{ invite.role }} · {{ invite.usedAt ? t('admin.invites.used') : t('admin.invites.expires') + ' ' + formatShortDate(invite.expiresAt) }}</span>
            </div>
            <button class="btn btn--ghost btn--sm" type="button" @click="deleteInvite(invite)">{{ t('admin.invites.delete') }}</button>
          </div>
        </div>
      </div>
    </template>

    <template v-else-if="tab === 'email'">
      <div class="admin-card">
        <div class="admin-card__head"><h2>{{ t('admin.email.title') }}</h2></div>
        <p class="settings-note">{{ t('admin.email.desc') }}</p>
        <label class="settings-check"><button class="switch" :class="{ 'is-on': site.smtpEnabled }" type="button" role="switch" :aria-checked="site.smtpEnabled" @click="site.smtpEnabled = !site.smtpEnabled"></button><span><strong>{{ t('admin.email.enabled') }}</strong></span></label>
        <div class="admin-form-row">
          <label class="settings-field"><span>{{ t('admin.email.host') }}</span><input v-model="site.smtpHost" placeholder="smtp.example.com"></label>
          <label class="settings-field"><span>{{ t('admin.email.port') }}</span><input v-model.number="site.smtpPort" type="number" min="1" max="65535"></label>
          <label class="settings-field"><span>{{ t('admin.email.username') }}</span><input v-model="site.smtpUsername" autocomplete="off"></label>
          <label class="settings-field"><span>{{ t('admin.email.password') }}</span><input v-model="smtpPassword" type="password" autocomplete="new-password" :placeholder="site.smtpPasswordSet ? t('admin.email.passwordKeep') : ''"></label>
          <label class="settings-field"><span>{{ t('admin.email.from') }}</span><input v-model="site.smtpFrom" type="email" placeholder="JOTXT <notes@example.com>"></label>
          <label class="settings-field"><span>{{ t('admin.email.tls') }}</span><select v-model="site.smtpTls"><option value="starttls">{{ t('admin.email.starttls') }}</option><option value="ssl">{{ t('admin.email.ssl') }}</option><option value="none">{{ t('admin.email.none') }}</option></select></label>
        </div>
        <label v-if="site.smtpPasswordSet" class="settings-check"><input v-model="clearSmtp" type="checkbox"><span>{{ t('admin.email.passwordClear') }}</span></label>
        <div class="settings-actions">
          <button class="btn btn--primary btn--sm" type="button" @click="saveEmail"><AppIcon name="check" :size="12" /> {{ t('admin.email.save') }}</button>
        </div>
        <div class="admin-form-row admin-form-row--test">
          <label class="settings-field"><span>{{ t('admin.email.testTo') }}</span><input v-model="testTo" type="email"></label>
          <button class="btn btn--sm" type="button" @click="testEmail">{{ t('admin.email.test') }}</button>
        </div>
      </div>
    </template>

    <template v-else-if="tab === 'ai'">
      <div class="admin-card">
        <div class="admin-card__head"><h2>{{ t('admin.ai.title') }}</h2></div>
        <p class="settings-note">{{ t('admin.ai.desc') }}</p>
        <div class="admin-form-row">
          <label class="settings-field"><span>{{ t('admin.ai.provider') }}</span>
            <select v-model="site.defaultAiProvider" @change="onProvider"><option v-for="p in presets" :key="p.id" :value="p.id">{{ p.label }}</option></select>
          </label>
          <label class="settings-field"><span>{{ t('admin.ai.baseUrl') }}</span><input v-model="site.defaultAiBaseUrl" type="url"></label>
          <label class="settings-field"><span>{{ t('admin.ai.model') }}</span><input v-model="site.defaultAiModel"></label>
          <label class="settings-field"><span>{{ t('admin.ai.key') }}</span><input v-model="aiKey" type="password" autocomplete="new-password" :placeholder="site.defaultAiKeySet ? t('admin.ai.keyKeep') : ''"></label>
          <label class="settings-field"><span>{{ t('admin.ai.quota') }}</span><input v-model.number="site.defaultAiQuota" type="number" min="-1"></label>
        </div>
        <label v-if="site.defaultAiKeySet" class="settings-check"><input v-model="clearAI" type="checkbox"><span>{{ t('admin.ai.keyClear') }}</span></label>
        <label class="settings-check"><button class="switch" :class="{ 'is-on': site.aiAllowPrivate }" type="button" role="switch" :aria-checked="site.aiAllowPrivate" @click="site.aiAllowPrivate = !site.aiAllowPrivate"></button><span><strong>{{ t('admin.ai.allowPrivate') }}</strong><small>{{ t('admin.ai.allowPrivateDesc') }}</small></span></label>
        <p class="admin-hint">{{ t('admin.ai.quotaHint') }}</p>
        <div class="settings-actions"><button class="btn btn--primary btn--sm" type="button" @click="saveAI"><AppIcon name="check" :size="12" /> {{ t('admin.ai.save') }}</button></div>
      </div>
    </template>

    <template v-else-if="tab === 'plugins'">
      <div class="admin-card">
        <div class="admin-card__head">
          <h2>{{ t('admin.plugins.title') }}</h2>
          <button class="btn btn--sm" type="button" @click="loadPlugins"><AppIcon name="refresh" :size="12" /> {{ t('admin.common.refresh') }}</button>
        </div>
        <p class="settings-note">{{ t('admin.plugins.desc') }}</p>
        <p class="admin-hint admin-code">{{ pluginDir || t('admin.plugins.noDir') }}</p>
        <div v-if="plugins.length" class="admin-plugin-list">
          <div v-for="plugin in plugins" :key="plugin.id" class="admin-plugin" :class="{ 'is-disabled': !plugin.enabled }">
            <div class="admin-plugin__icon">
              <img v-if="plugin.icon && plugin.error === ''" :src="plugin.baseUrl + plugin.icon" alt="" @error="$event.target.style.display='none'">
              <AppIcon v-else name="zap" :size="16" />
            </div>
            <div class="admin-plugin__copy">
              <div class="admin-plugin__title">
                {{ plugin.name }}
                <span class="admin-plugin__version">v{{ plugin.version }}</span>
                <span v-if="plugin.error" class="admin-plugin__badge admin-plugin__badge--error">{{ t('admin.plugins.invalid') }}</span>
                <span v-else class="admin-plugin__badge" :class="{ 'admin-plugin__badge--off': !plugin.enabled }">{{ plugin.enabled ? t('admin.plugins.on') : t('admin.plugins.off') }}</span>
              </div>
              <p class="admin-plugin__desc">{{ plugin.description || t('admin.plugins.noDescription') }}</p>
              <p v-if="plugin.error" class="admin-plugin__error">{{ plugin.error }}</p>
              <p v-else class="admin-plugin__meta">
                <code>{{ plugin.id }}</code>
                <span v-if="plugin.author">{{ plugin.author }}</span>
                <span v-if="plugin.permissions && plugin.permissions.length">{{ plugin.permissions.join(' · ') }}</span>
              </p>
            </div>
            <button v-if="!plugin.error" class="switch" :class="{ 'is-on': plugin.enabled }" type="button" role="switch" :aria-checked="plugin.enabled" :aria-label="plugin.enabled ? t('admin.plugins.disable') : t('admin.plugins.enable')" @click="togglePlugin(plugin)"></button>
          </div>
        </div>
        <p v-else class="admin-empty">{{ t('admin.plugins.empty') }}</p>
      </div>
      <p class="admin-hint">{{ t('admin.plugins.hint') }}</p>
    </template>

    <template v-else-if="tab === 'data'">
      <div class="admin-card">
        <div class="admin-card__head"><h2>{{ t('admin.data.title') }}</h2></div>
        <p class="settings-note">{{ t('admin.data.desc') }}</p>
        <div class="admin-data-actions">
          <a class="btn btn--sm" :href="'/api/admin/backup'"><AppIcon name="download" :size="12" /> {{ t('admin.data.download') }}</a>
          <button class="btn btn--ghost btn--sm" type="button" @click="purgeTrash"><AppIcon name="trash" :size="12" /> {{ t('admin.data.purge') }}</button>
        </div>
        <p class="admin-hint">{{ t('admin.data.backupDesc') }} · {{ t('admin.data.purgeDesc') }}</p>
      </div>

      <div class="admin-card">
        <div class="admin-card__head">
          <h2>{{ t('admin.data.pages') }}</h2>
          <input v-model="pageQuery" type="search" class="admin-search" :placeholder="t('admin.data.searchPages')" @input="loadPages">
        </div>
        <label class="settings-check"><input v-model="publicOnly" type="checkbox" @change="loadPages"><span>{{ t('admin.data.publicOnly') }}</span></label>
        <div class="admin-table">
          <div v-for="row in adminPages" :key="row.id" class="admin-table__row">
            <span class="admin-table__title">{{ row.title || 'Untitled' }}</span>
            <span class="admin-table__owner">@{{ row.ownerUsername }}</span>
            <span class="admin-table__vis">{{ row.isPublic ? t('admin.data.public') : t('admin.data.private') }}</span>
            <span class="admin-table__time">{{ formatShortDate(row.updatedAt) }}</span>
            <a v-if="row.isPublic" class="btn btn--ghost btn--sm" :href="publicURL(row)" target="_blank" rel="noopener">{{ t('admin.data.open') }}</a>
            <button class="btn btn--ghost btn--sm" type="button" @click="deletePage(row)">{{ t('admin.data.delete') }}</button>
          </div>
        </div>
      </div>
    </template>
  </div>
</div>
`,
};
