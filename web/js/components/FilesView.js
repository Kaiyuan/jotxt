import AppIcon from "./Icon.js";
import FileManager from "./FileManager.js";
import { t } from "../lib/i18n.js";

export default {
  name: "FilesView",
  components: { AppIcon, FileManager },
  setup() {
    return { t };
  },
  template: `
<div class="view files-view">
  <div class="files-view__inner">
    <div class="folder-view__eyebrow"><AppIcon name="hard-drive" :size="12" /> {{ t('files.eyebrow') }}</div>
    <div class="folder-view__title-row">
      <h1>{{ t('settings.files.title') }}</h1>
    </div>
    <p class="files-view__desc">{{ t('settings.files.desc') }}</p>
    <FileManager />
  </div>
</div>
`,
};
