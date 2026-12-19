import { computed, nextTick, onMounted, ref, watch } from "vue";
import AppIcon from "./Icon.js";
import WebClip from "./WebClip.js";
import { placeholderFor } from "../lib/blocks.js";
import { renderInline, htmlToMarkdown, matchInlineMarkdownAtEnd, renderMarkdownTable } from "../lib/markdown.js";
import { CODE_LANGUAGES, highlightCode } from "../lib/highlight.js";
import { getCaretOffset, insertTextAtCaret, setCaretOffset } from "../lib/caret.js";
import { applyInlineFormat } from "../lib/inline-format.js";
import { copyText } from "../lib/clipboard.js";
import { t } from "../lib/i18n.js";
import { toast } from "../store.js";

export default {
  name: "BlockRow",
  components: { AppIcon, WebClip },
  props: {
    block: { type: Object, required: true },
    index: { type: Number, required: true },
    ordinal: { type: Number, default: 1 },
    menuOpen: { type: Boolean, default: false },
    plainText: { type: Boolean, default: false },
    isDragging: { type: Boolean, default: false },
    isDropTarget: { type: Boolean, default: false },
  },
  emits: [
    "update", "input", "keydown", "toggle", "props", "add-after",
    "menu", "drag-start", "drag-over", "drop", "drag-end", "paste-blocks",
  ],
  setup(props, { emit }) {
    const inputEl = ref(null);
    const titleEl = ref(null);
    const captionEl = ref(null);
    const clipCaptionEl = ref(null);
    const tableInputEl = ref(null);
    const tableEditing = ref(false);
    const tableDraft = ref("");

    const placeholder = computed(() => placeholderFor(props.block.type, props.index));
    const isChecked = computed(() => Boolean(props.block.checked));
    const language = computed(() => props.block.props?.language || "text");
    const langInputEl = ref(null);
    const composingCode = ref(false);
    const languageOptions = computed(() => {
      const list = CODE_LANGUAGES.map((item) =>
        item.id === "text" ? { ...item, label: t("blocks.plainText") } : item
      );
      const current = String(language.value || "").trim();
      if (current && !list.some((item) => item.id === current)) {
        list.push({ id: current, label: current });
      }
      return list;
    });

    function languageLabel(value) {
      const current = String(value || "").trim();
      const found = languageOptions.value.find(
        (item) => item.id.toLowerCase() === current.toLowerCase()
      );
      return found ? found.label : current;
    }

    const langDraft = ref(languageLabel(language.value));

    watch(language, (value) => {
      if (document.activeElement !== langInputEl.value) langDraft.value = languageLabel(value);
    });
    const calloutTitle = computed(() => props.block.props?.title || t("blocks.note"));
    const mediaSrc = computed(() => props.block.props?.src || "");
    const mediaPoster = computed(() => props.block.props?.poster || "");
    const mediaAlt = computed(() => props.block.props?.alt || props.block.text || "");
    const tableHtml = computed(() =>
      props.block.type === "table" ? renderMarkdownTable(props.block.text) : ""
    );
    const dividerStyle = computed(() => props.block.props?.style || "line");

    const rowClass = computed(() => ({
      [`block-row--${props.block.type}`]: true,
      "is-plain-text": props.plainText,
      "is-checked": isChecked.value,
      "is-menu-open": props.menuOpen,
      "is-dragging": props.isDragging,
      "is-drop-target": props.isDropTarget,
    }));

    function applyText() {
      const el = inputEl.value;
      if (!el) return;
      const value = props.block.text || "";
      if (props.block.type === "code") {
        const active = document.activeElement === el;
        const offset = active ? getCaretOffset(el) : null;
        const html = highlightCode(value, language.value);
        if (el.innerHTML !== html) el.innerHTML = html;
        if (active) setCaretOffset(el, Math.min(offset, value.length));
        return;
      }
      if (props.plainText) {
        if (el.textContent !== value) el.textContent = value;
        return;
      }
      const html = renderEditableInline(value);
      if (el.innerHTML !== html) el.innerHTML = html;
    }

    function renderEditableInline(value) {
      let html = renderInline(value);
      if (!html) return "";
      if (/^<(?:strong|em|del|code|a|img)\b/.test(html)) html = "\u200B" + html;
      if (/(?:<\/(?:strong|em|del|code|a)>|<img\b[^>]*>)$/.test(html)) html += "\u200B";
      return html;
    }

    function renderCodeHighlight(text) {
      const el = inputEl.value;
      if (!el) return;
      const offset = getCaretOffset(el);
      el.innerHTML = highlightCode(text, language.value);
      setCaretOffset(el, Math.min(offset, text.length));
    }

    onMounted(() => {
      applyText();
      applyCaption();
      applyClipCaption();
      if (titleEl.value) titleEl.value.textContent = calloutTitle.value;
    });

    function applyCaption() {
      if (!captionEl.value) return;
      const value = props.block.text || "";
      if (captionEl.value.innerText !== value) captionEl.value.textContent = value;
    }

    function applyClipCaption() {
      if (!clipCaptionEl.value) return;
      const value = props.block.props?.caption || "";
      if (clipCaptionEl.value.innerText !== value) clipCaptionEl.value.textContent = value;
    }

    function onCaptionInput() {
      const text = (captionEl.value?.innerText || "").replace(/\u00a0/g, " ").replace(/\n$/, "");
      emit("update", text);
      emit("input", { text, el: captionEl.value });
    }

    function onCaptionKeydown(event) {
      if (event.key === "Enter") {
        event.preventDefault();
        captionEl.value?.blur();
      }
    }

    function onClipCaptionInput() {
      const text = (clipCaptionEl.value?.innerText || "").replace(/\u00a0/g, " ").replace(/\n$/, "");
      emit("props", { caption: text });
    }

    function onClipCaptionKeydown(event) {
      if (event.key === "Enter") {
        event.preventDefault();
        clipCaptionEl.value?.blur();
      }
    }

    function cycleDividerStyle() {
      const order = ["line", "dashed", "dots", "thick"];
      const next = order[(order.indexOf(dividerStyle.value) + 1) % order.length];
      emit("props", { style: next });
    }

    watch(
      () => props.block.text,
      () => {
        if (document.activeElement !== captionEl.value) applyCaption();
      }
    );

    watch(
      () => props.block.props?.caption,
      () => {
        if (document.activeElement !== clipCaptionEl.value) applyClipCaption();
      }
    );

    watch(
      () => props.block.text,
      (value) => {
        const el = inputEl.value;
        if (!el) return;
        if (document.activeElement !== el) {
          applyText();
          return;
        }
        // The editor owns the caret while focused. Only re-render when the
        // stored text diverges, which happens on undo, redo, or a remote save.
        if (props.block.type === "code" || props.plainText) {
          const expected = String(value || "").replace(/\n$/, "");
          if (readText() !== expected) applyText();
        }
      }
    );

    watch(language, async () => {
      await nextTick();
      applyText();
    });

    watch(
      () => props.block.id,
      async () => {
        await nextTick();
        applyText();
      }
    );

    watch(
      () => props.block.type,
      async () => {
        await nextTick();
        applyText();
      }
    );

    watch(
      () => props.plainText,
      async () => {
        await nextTick();
        applyText();
      }
    );

    watch(calloutTitle, (value) => {
      if (titleEl.value && document.activeElement !== titleEl.value) titleEl.value.textContent = value;
    });

    function readText() {
      if (props.block.type === "code") {
        return (inputEl.value?.innerText || "").replace(/\u00a0/g, " ").replace(/\n$/, "");
      }
      if (props.plainText) {
        return (inputEl.value?.innerText || "").replace(/\u00a0/g, " ").replace(/\n$/, "");
      }
      return htmlToMarkdown(inputEl.value);
    }

    function onInput(event) {
      if (!props.plainText && props.block.type !== "code" && !event?.isComposing) autoFormatInline();
      const text = readText();
      emit("update", text);
      emit("input", { text, el: inputEl.value });
      if (props.block.type === "code" && !composingCode.value) {
        renderCodeHighlight(text);
      }
    }

    function onCompositionStart() {
      composingCode.value = true;
    }

    function onCompositionEnd() {
      if (props.block.type !== "code") return;
      composingCode.value = false;
      const text = readText();
      emit("update", text);
      emit("input", { text, el: inputEl.value });
      renderCodeHighlight(text);
    }

    function onBlur() {
      if (props.block.type === "code") return;
      window.setTimeout(() => {
        if (document.activeElement !== inputEl.value) applyText();
      }, 0);
    }

    function onClick(event) {
      if (event.target.closest?.("a")) event.preventDefault();
    }

    function onKeydown(event) {
      if (applyInlineCommand(event)) return;
      if (!props.plainText && maybeInlineRule(event)) return;
      emit("keydown", event, inputEl.value);
    }

    function runInlineFormat(format, href = "") {
      const ok = applyInlineFormat(inputEl.value, format, {
        plain: props.plainText,
        href,
        label: t(`editor.${format === "link" ? "linkText" : format}`),
      });
      if (ok) onInput();
      return ok;
    }

    function applyInlineCommand(event) {
      if (props.block.type === "code") return false;
      if (!(event.metaKey || event.ctrlKey) || event.altKey) return false;
      const key = String(event.key || "").toLowerCase();
      if (key === "b") {
        event.preventDefault();
        runInlineFormat("bold");
        return true;
      }
      if (key === "i") {
        event.preventDefault();
        runInlineFormat("italic");
        return true;
      }
      if (key === "x" && event.shiftKey) {
        event.preventDefault();
        runInlineFormat("strike");
        return true;
      }
      if (key === "e") {
        event.preventDefault();
        runInlineFormat("code");
        return true;
      }
      if (key === "k") {
        event.preventDefault();
        const url = window.prompt(t("editor.linkPrompt"), "https://");
        if (url) runInlineFormat("link", url);
        return true;
      }
      return false;
    }

    function replaceInlinePattern(node, offset, pattern) {
      const start = offset - pattern.length;
      const patternNode = node.splitText(start);
      const remainder = patternNode.splitText(pattern.length);
      const holder = document.createElement("span");
      holder.innerHTML = renderInline(pattern);
      const fragment = document.createDocumentFragment();
      let last = null;
      while (holder.firstChild) {
        last = holder.firstChild;
        fragment.appendChild(last);
      }
      patternNode.parentNode.replaceChild(fragment, patternNode);

      const sel = window.getSelection();
      const caret = document.createRange();
      if (remainder) {
        let offset = 0;
        if (!remainder.nodeValue) {
          remainder.nodeValue = "\u200B";
          offset = 1;
        }
        caret.setStart(remainder, offset);
      } else if (last) {
        caret.setStartAfter(last);
      } else {
        caret.setStart(node, start);
      }
      caret.collapse(true);
      sel.removeAllRanges();
      sel.addRange(caret);
    }

    function patternAtCaret(el) {
      const sel = window.getSelection();
      if (!sel || sel.rangeCount === 0 || !sel.isCollapsed) return null;
      const range = sel.getRangeAt(0);
      if (!el.contains(range.startContainer)) return null;
      const node = range.startContainer;
      if (node.nodeType !== Node.TEXT_NODE) return null;
      if (node.parentElement?.closest("code")) return null;
      const offset = range.startOffset;
      const before = (node.nodeValue || "").slice(0, offset);
      const pattern = matchInlineMarkdownAtEnd(before);
      if (!pattern) return null;
      return { node, offset, pattern };
    }

    function maybeInlineRule(event) {
      if (event.key !== " " || event.shiftKey || event.metaKey || event.ctrlKey || event.altKey) {
        return false;
      }
      if (props.block.type === "code") return false;
      const el = inputEl.value;
      if (!el) return false;
      const found = patternAtCaret(el);
      if (!found) return false;

      event.preventDefault();
      replaceInlinePattern(found.node, found.offset, found.pattern);
      insertTextAtCaret(" ");
      onInput();
      return true;
    }

    function autoFormatInline() {
      if (props.block.type === "code" || props.plainText) return;
      const el = inputEl.value;
      if (!el) return;
      const found = patternAtCaret(el);
      if (!found) return;
      replaceInlinePattern(found.node, found.offset, found.pattern);
    }

    function insertRenderedInline(text) {
      const sel = window.getSelection();
      if (!sel || sel.rangeCount === 0) {
        insertTextAtCaret(text);
        return;
      }
      const range = sel.getRangeAt(0);
      const container = range.startContainer;
      const parent = container.nodeType === Node.ELEMENT_NODE ? container : container.parentElement;
      if (parent?.closest?.("code")) {
        insertTextAtCaret(text);
        return;
      }
      range.deleteContents();
      const holder = document.createElement("span");
      holder.innerHTML = renderInline(text);
      const fragment = document.createDocumentFragment();
      let last = null;
      while (holder.firstChild) {
        last = holder.firstChild;
        fragment.appendChild(last);
      }
      if (!last) {
        range.collapse(true);
        return;
      }
      range.insertNode(fragment);
      const after = document.createRange();
      after.setStartAfter(last);
      after.collapse(true);
      sel.removeAllRanges();
      sel.addRange(after);
    }

    function startTableEdit() {
      tableDraft.value = props.block.text || "";
      tableEditing.value = true;
      nextTick(() => tableInputEl.value?.focus());
    }

    function saveTable() {
      tableEditing.value = false;
      emit("input", { text: tableDraft.value, el: null });
    }

    function cancelTable() {
      tableEditing.value = false;
    }

    function onTableKeydown(event) {
      if ((event.metaKey || event.ctrlKey) && event.key === "Enter") {
        event.preventDefault();
        saveTable();
      } else if (event.key === "Escape") {
        event.preventDefault();
        cancelTable();
      }
    }

    function onPaste(event) {
      event.preventDefault();
      const html = (event.clipboardData?.getData("text/html") || "").slice(0, 2_000_000);
      const text = (event.clipboardData?.getData("text/plain") || "").replace(/\r/g, "");
      if (!text && !html) return;
      if (props.block.type === "code" || props.plainText) {
        if (text) {
          insertTextAtCaret(text);
          onInput();
        }
        return;
      }
      if (text.includes("\n") || (!text && html)) {
        emit("paste-blocks", { html, text });
        return;
      }
      if (text) insertRenderedInline(text);
      onInput();
    }

    function onTitleInput() {
      emit("props", { title: titleEl.value?.innerText || "" });
    }

    function onTitleKeydown(event) {
      if (event.key === "Enter") {
        event.preventDefault();
        inputEl.value?.focus();
      }
    }

    async function copyCode() {
      const ok = await copyText(props.block.text);
      toast(ok ? t("toast.snippetCopied") : t("toast.snippetCopyFailed"), { type: ok ? "success" : "error", timeout: 1600 });
    }

    function changeLanguage() {
      const raw = langDraft.value.trim();
      if (!raw) {
        langDraft.value = languageLabel("text");
        emit("props", { language: "text" });
        return;
      }
      const found = languageOptions.value.find(
        (item) =>
          item.label.toLowerCase() === raw.toLowerCase() ||
          item.id.toLowerCase() === raw.toLowerCase()
      );
      const id = found ? found.id : raw;
      langDraft.value = languageLabel(id);
      if (id !== language.value) emit("props", { language: id });
    }

    function onLanguageInput(event) {
      langDraft.value = event.target.value;
    }

    function onDragStart(event) {
      event.dataTransfer.effectAllowed = "move";
      try {
        event.dataTransfer.setData("text/plain", String(props.index));
      } catch (err) {
        /* ignore */
      }
      emit("drag-start", props.index, event);
    }

    return {
      inputEl,
      titleEl,
      placeholder,
      isChecked,
      language,
      languageOptions,
      langDraft,
      langInputEl,
      changeLanguage,
      onLanguageInput,
      calloutTitle,
      captionEl,
      clipCaptionEl,
      dividerStyle,
      mediaSrc,
      mediaPoster,
      mediaAlt,
      tableHtml,
      tableEditing,
      tableDraft,
      tableInputEl,
      rowClass,
      onInput,
      onCompositionStart,
      onCompositionEnd,
      onKeydown,
      onPaste,
      onBlur,
      onClick,
      startTableEdit,
      saveTable,
      cancelTable,
      onTableKeydown,
      onTitleInput,
      onTitleKeydown,
      onCaptionInput,
      onCaptionKeydown,
      onClipCaptionInput,
      onClipCaptionKeydown,
      cycleDividerStyle,
      copyCode,
      changeLanguage,
      onDragStart,
      emit,
      t,
    };
  },
  template: `
<div
  class="block-row"
  :class="rowClass"
  :data-block-id="block.id"
  @dragover.prevent="emit('drag-over', index)"
  @drop.prevent="emit('drop', index)"
>
  <div class="block-gutter">
    <button class="gutter-btn gutter-btn--add" type="button" :title="t('blocks.addBelow')" @click.stop="emit('add-after')">
      <AppIcon name="plus" :size="14" />
    </button>
    <button
      class="gutter-btn gutter-btn--drag"
      type="button"
      :title="t('blocks.drag')"
      draggable="true"
      @dragstart="onDragStart"
      @dragend="emit('drag-end')"
      @click.stop="emit('menu', $event)"
    >
      <AppIcon name="grip" :size="14" />
    </button>
  </div>

  <div class="block-content">
    <template v-if="block.type === 'bullet'">
      <span class="block-marker block-marker--bullet" aria-hidden="true"></span>
      <div
        ref="inputEl"
        class="block-input"
        contenteditable="true"
        spellcheck="true"
        role="textbox"
        :data-placeholder="placeholder"
        @input="onInput"
        @keydown="onKeydown"
        @paste="onPaste"
        @blur="onBlur"
        @click="onClick"
      ></div>
    </template>

    <template v-else-if="block.type === 'numbered'">
      <span class="block-marker block-marker--num" aria-hidden="true">{{ ordinal }}.</span>
      <div
        ref="inputEl"
        class="block-input"
        contenteditable="true"
        spellcheck="true"
        role="textbox"
        :data-placeholder="placeholder"
        @input="onInput"
        @keydown="onKeydown"
        @paste="onPaste"
        @blur="onBlur"
        @click="onClick"
      ></div>
    </template>

    <template v-else-if="block.type === 'todo'">
      <button class="todo-check" type="button" :aria-pressed="isChecked" :aria-label="isChecked ? t('blocks.markNotDone') : t('blocks.markDone')" @click="emit('toggle')">
        <AppIcon name="check" :size="11" :stroke-width="2.4" />
      </button>
      <div
        ref="inputEl"
        class="block-input"
        contenteditable="true"
        spellcheck="true"
        role="textbox"
        :data-placeholder="placeholder"
        @input="onInput"
        @keydown="onKeydown"
        @paste="onPaste"
        @blur="onBlur"
        @click="onClick"
      ></div>
    </template>

    <template v-else-if="block.type === 'quote'">
      <div
        ref="inputEl"
        class="block-input"
        contenteditable="true"
        spellcheck="true"
        role="textbox"
        :data-placeholder="placeholder"
        @input="onInput"
        @keydown="onKeydown"
        @paste="onPaste"
        @blur="onBlur"
        @click="onClick"
      ></div>
    </template>

    <template v-else-if="block.type === 'callout'">
      <div class="callout">
        <span class="callout__icon" aria-hidden="true">{{ block.props.icon || '✳' }}</span>
        <div class="callout__body">
          <div
            ref="titleEl"
            class="callout__title"
            contenteditable="true"
            spellcheck="false"
            role="textbox"
            :aria-label="t('blocks.calloutTitle')"
            @input="onTitleInput"
            @keydown="onTitleKeydown"
          ></div>
          <div
            ref="inputEl"
            class="block-input callout__text"
            contenteditable="true"
            spellcheck="true"
            role="textbox"
            :data-placeholder="placeholder"
            @input="onInput"
            @keydown="onKeydown"
            @paste="onPaste"
            @blur="onBlur"
            @click="onClick"
          ></div>
        </div>
      </div>
    </template>

    <template v-else-if="block.type === 'code'">
      <div class="code-card">
        <div class="code-card__head">
          <span class="code-card__dots" aria-hidden="true"><i></i><i></i><i></i></span>
          <label class="code-card__lang-picker">
            <input
              ref="langInputEl"
              class="code-card__lang"
              :value="langDraft"
              :list="'code-langs-' + block.id"
              :aria-label="t('blocks.codeLanguage')"
              :placeholder="t('blocks.codeLanguage')"
              maxlength="32"
              autocomplete="off"
              spellcheck="false"
              @input="onLanguageInput"
              @keydown.enter.prevent="$event.target.blur()"
              @blur="changeLanguage"
            >
            <datalist :id="'code-langs-' + block.id">
              <option v-for="item in languageOptions" :key="item.id" :value="item.label"></option>
            </datalist>
            <AppIcon name="chevron-down" :size="10" />
          </label>
          <button class="code-card__copy" type="button" @click="copyCode">
            <AppIcon name="copy" :size="11" /> {{ t('blocks.copy') }}
          </button>
        </div>
        <pre><div
          ref="inputEl"
          class="block-input code-input"
          contenteditable="true"
          spellcheck="false"
          role="textbox"
          :aria-label="t('blocks.codeAria')"
          @input="onInput"
          @compositionstart="onCompositionStart"
          @compositionend="onCompositionEnd"
          @keydown="onKeydown"
          @paste="onPaste"
          @blur="onBlur"
          @click="onClick"
        ></div></pre>
      </div>
    </template>

    <template v-else-if="block.type === 'divider'">
      <div class="block-content divider-block" style="flex:1">
        <div class="divider-line" :class="'divider-line--' + dividerStyle" aria-hidden="true"></div>
        <button class="divider-style-btn" type="button" :title="t('blocks.changeDivider')" @click.stop="cycleDividerStyle">
          <AppIcon name="edit-3" :size="11" />
        </button>
      </div>
    </template>

    <template v-else-if="block.type === 'table'">
      <div class="md-table-block">
        <div v-if="tableEditing" class="md-table-editor">
          <textarea
            ref="tableInputEl"
            v-model="tableDraft"
            class="md-table-source"
            spellcheck="false"
            :aria-label="t('blocks.editTable')"
            @keydown="onTableKeydown"
          ></textarea>
          <div class="md-table-actions">
            <button class="btn btn--sm" type="button" @click="saveTable">{{ t('blocks.saveTable') }}</button>
            <button class="btn btn--ghost btn--sm" type="button" @click="cancelTable">{{ t('blocks.cancelTable') }}</button>
          </div>
        </div>
        <div v-else class="md-table-view">
          <div v-if="tableHtml" class="md-table-wrap" v-html="tableHtml"></div>
          <pre v-else class="md-table-fallback">{{ block.text }}</pre>
          <button class="md-table-edit" type="button" @click.stop="startTableEdit">
            <AppIcon name="edit-3" :size="11" /> {{ t('blocks.editTable') }}
          </button>
        </div>
      </div>
    </template>

    <template v-else-if="block.type === 'webclip'">
      <div class="webclip-block">
        <WebClip :block="block" />
        <div
          ref="clipCaptionEl"
          class="media-caption webclip-caption"
          contenteditable="true"
          spellcheck="true"
          role="textbox"
          :data-placeholder="t('blocks.addCaption')"
          :aria-label="t('blocks.addCaption')"
          @input="onClipCaptionInput"
          @keydown="onClipCaptionKeydown"
        ></div>
      </div>
    </template>

    <template v-else-if="block.type === 'image'">
      <figure v-if="mediaSrc" class="media-block">
        <img :src="mediaSrc" :alt="mediaAlt" loading="lazy" decoding="async">
        <div
          ref="captionEl"
          class="media-caption"
          contenteditable="true"
          spellcheck="true"
          role="textbox"
          :data-placeholder="t('blocks.addCaption')"
          :aria-label="t('blocks.addCaption')"
          @input="onCaptionInput"
          @keydown="onCaptionKeydown"
        ></div>
      </figure>
    </template>

    <template v-else-if="block.type === 'video'">
      <figure v-if="mediaSrc" class="media-block">
        <video :src="mediaSrc" :poster="mediaPoster || undefined" controls preload="metadata"></video>
        <div
          ref="captionEl"
          class="media-caption"
          contenteditable="true"
          spellcheck="true"
          role="textbox"
          :data-placeholder="t('blocks.addCaption')"
          :aria-label="t('blocks.addCaption')"
          @input="onCaptionInput"
          @keydown="onCaptionKeydown"
        ></div>
      </figure>
    </template>

    <template v-else>
      <div
        ref="inputEl"
        class="block-input"
        :class="{ 'block-input--h1': block.type === 'heading1', 'block-input--h2': block.type === 'heading2', 'block-input--h3': block.type === 'heading3' }"
        contenteditable="true"
        spellcheck="true"
        role="textbox"
        :data-placeholder="placeholder"
        @input="onInput"
        @keydown="onKeydown"
        @paste="onPaste"
        @blur="onBlur"
        @click="onClick"
      ></div>
    </template>
  </div>
</div>
`,
};
