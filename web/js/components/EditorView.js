import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
  watch,
} from "vue";
import AppIcon from "./Icon.js";
import BlockRow from "./BlockRow.js";
import SlashMenu from "./SlashMenu.js";
import FileInsertModal from "./FileInsertModal.js";
import QuickPreview from "./QuickPreview.js";
import { navigate } from "../lib/router.js";
import { formatBytes, formatLongDate, formatRelative, countWords, plural } from "../lib/format.js";
import { filterCommands, MARKDOWN_PREFIXES, EMOJI_CHOICES, BLOCK_LABEL_KEYS } from "../lib/blocks.js";
import { splitMarkdownAtCaret, TABLE_SKELETON } from "../lib/markdown.js";
import { applyInlineFormat } from "../lib/inline-format.js";
import { parseClipboardBlocks } from "../lib/paste.js";
import { createCrossSelection } from "../lib/cross-selection.js";
import { t } from "../lib/i18n.js";
import {
  state,
  ui,
  quickJot,
  openQuickJot,
  setPreference,
  toast,
} from "../store.js";
import {
  getCaretOffset,
  hasSelection,
  insertTextAtCaret,
  isAtEnd,
  isAtStart,
  setCaret,
  splitAtCaret,
} from "../lib/caret.js";
import { copyText } from "../lib/clipboard.js";
import { api } from "../lib/api.js";
import { attachmentExtension, attachmentKind, collectNoteAttachments } from "../lib/attachments.js";

const COVERS = [
  "/assets/covers/cover-dawn.svg",
  "/assets/covers/cover-sand.svg",
  "/assets/covers/cover-graphite.svg",
];

export default {
  name: "EditorView",
  components: { AppIcon, BlockRow, SlashMenu, FileInsertModal, QuickPreview },
  props: {
    session: { type: Object, required: true },
    active: { type: Boolean, default: true },
  },
  setup(props) {
    const session = props.session;
    const editorRoot = ref(null);
    const titleEl = ref(null);
    const blockListEl = ref(null);
    const tagInputEl = ref(null);
    const blockMenuEl = ref(null);
    const addingTag = ref(false);
    const tagDraft = ref("");
    const emojiDraft = ref("");
    const dragIndex = ref(null);
    const dragOver = ref(null);
    const uploadingCover = ref(false);
    const filePickerOpen = ref(false);
    const activeBlockIndex = ref(-1);
    const fileMeta = ref({});
    const previewItem = ref(null);

    const slash = reactive({ open: false, index: 0, query: "", top: 0, left: 0, blockIndex: -1 });
    const blockMenu = reactive({ open: false, index: 0, top: 0, left: 0 });
    const iconPicker = reactive({ open: false, top: 0, left: 0 });
    const coverPicker = reactive({ open: false, top: 0, left: 0 });

    let crossSelection = null;

    const page = computed(() => session.page);
    const blocks = computed(() => session.blocks);
    const editorMode = computed(() => (state.preferences.editorMode === "plain" ? "plain" : "rich"));
    const plainText = computed(() => editorMode.value === "plain");
    const wordCount = computed(() => countWords(session.blocks.map((b) => b.text)));
    const showSkeleton = computed(() => session.loading && !session.page);
    const missing = computed(() => !session.loading && !session.page && Boolean(session.error));
    const headings = computed(() =>
      session.blocks
        .filter((b) => ["heading1", "heading2", "heading3"].includes(b.type) && b.text.trim())
        .map((b) => ({ id: b.id, type: b.type, text: b.text.trim() }))
    );

    // Cover choices come from media already stored in the page. External images
    // inside a Web Clip cannot become covers because the server only accepts
    // files it manages.
    const pageImages = ref([]);

    function collectPageImages() {
      const out = [];
      const add = (value) => {
        const url = typeof value === "string" ? value.trim() : "";
        if (!url || out.includes(url)) return;
        if (!url.startsWith("/media/") && !url.startsWith("/assets/")) return;
        out.push(url);
      };
      for (const block of session.blocks) {
        if (block.type === "image") {
          add(block.props?.src);
        } else if (block.type === "video") {
          add(block.props?.poster);
        } else if (block.type === "webclip" && block.props?.html) {
          try {
            const doc = new DOMParser().parseFromString(block.props.html, "text/html");
            doc.querySelectorAll("img").forEach((img) => add(img.getAttribute("src")));
            doc.querySelectorAll("video[poster]").forEach((video) => add(video.getAttribute("poster")));
          } catch (err) {
            /* ignore malformed clips */
          }
        }
      }
      return out.slice(0, 12);
    }
    const attachments = computed(() =>
      collectNoteAttachments({
        cover: session.page?.cover || "",
        blocks: session.blocks,
        fileMeta: fileMeta.value,
        coverLabel: t("attachments.cover"),
      })
    );
    const filteredCommands = computed(() => filterCommands(slash.query));
    const turnIntoCommands = computed(() => filterCommands(""));
    const targetIndex = computed(() => {
      const index = activeBlockIndex.value;
      return index >= 0 && index < blocks.value.length ? index : 0;
    });
    const formatBarOpen = ref(false);
    const activeBlock = computed(() => blocks.value[targetIndex.value] || null);
    const activeBlockType = computed(() => activeBlock.value?.type || "text");
    const blockFormatable = computed(() => (
      Boolean(activeBlock.value) &&
      turnIntoCommands.value.some((cmd) => cmd.type === activeBlockType.value)
    ));
    const inlineDisabled = computed(() => (
      !activeBlock.value ||
      !["text", "heading1", "heading2", "heading3", "bullet", "numbered", "todo", "quote", "callout"].includes(activeBlockType.value)
    ));

    function ordinalFor(index) {
      let n = 1;
      for (let i = index - 1; i >= 0; i--) {
        if (session.blocks[i].type === "numbered") n += 1;
        else break;
      }
      return n;
    }

    async function focusBlock(id, position = "end") {
      await nextTick();
      const el = editorRoot.value?.querySelector(`[data-block-id="${id}"] .block-input, [data-block-id="${id}"] .media-caption`);
      if (el) {
        el.focus({ preventScroll: false });
        setCaret(el, position);
      }
    }

    function syncActiveBlockText(index, text) {
      const block = session.blocks[index];
      if (!block) return;
      const el = editorRoot.value?.querySelector(`[data-block-id="${block.id}"] .block-input`);
      if (el && document.activeElement === el && el.textContent !== text) {
        el.textContent = text;
      }
    }

    function setTitleText() {
      if (!titleEl.value) return;
      const value = session.page?.title || "";
      if (titleEl.value.textContent !== value) titleEl.value.textContent = value;
    }

    async function maybeFocusTitle() {
      if (!props.active || !ui.focusTitle || !session.page) return;
      ui.focusTitle = false;
      await nextTick();
      if (titleEl.value && !session.page?.title) {
        titleEl.value.focus();
        setCaret(titleEl.value, "end");
      }
    }

    watch(
      () => session.page?.id,
      async () => {
        await nextTick();
        setTitleText();
        maybeFocusTitle();
      },
      { immediate: true }
    );

    watch(
      blockListEl,
      (el) => {
        crossSelection?.destroy();
        crossSelection = null;
        if (!el) return;
        crossSelection = createCrossSelection({
          root: el,
          getBlocks: () => session.blocks,
          onReplace: onCrossReplace,
        });
      },
      { flush: "post" }
    );

    watch(
      () => session.page?.title,
      () => {
        if (titleEl.value && document.activeElement !== titleEl.value) setTitleText();
      }
    );

    watch(
      () => session.page?.id,
      () => {
        slash.open = false;
        blockMenu.open = false;
        iconPicker.open = false;
        coverPicker.open = false;
        addingTag.value = false;
        filePickerOpen.value = false;
        activeBlockIndex.value = -1;
        formatBarOpen.value = false;
        previewItem.value = null;
        crossSelection?.clear();
      }
    );

    watch(
      () => filteredCommands.value.length,
      () => {
        if (slash.index >= filteredCommands.value.length) slash.index = 0;
      }
    );

    function onTitleInput() {
      if (!titleEl.value) return;
      const text = (titleEl.value.innerText || "").replace(/\n+/g, " ").replace(/\u00a0/g, " ");
      session.updateTitle(text);
    }

    function onTitleKeydown(event) {
      if (event.key === "Enter") {
        event.preventDefault();
        const first = session.blocks[0];
        if (first) focusBlock(first.id, "start");
      } else if (event.key === "Escape") {
        titleEl.value?.blur();
      }
    }

    function onTitlePaste(event) {
      event.preventDefault();
      const text = (event.clipboardData?.getData("text/plain") || "").replace(/\n+/g, " ");
      insertTextAtCaret(text);
      onTitleInput();
    }

    /* ---------------------------------------------------------------- formatting */
    function currentBlockInput() {
      const sel = window.getSelection();
      if (sel && sel.rangeCount) {
        const node = sel.anchorNode;
        const element = node && node.nodeType === Node.ELEMENT_NODE ? node : node?.parentElement;
        const el = element?.closest?.(".block-input");
        if (el && editorRoot.value?.contains(el)) return el;
      }
      const block = blocks.value[targetIndex.value];
      if (!block) return null;
      return editorRoot.value?.querySelector(`[data-block-id="${block.id}"] .block-input`) || null;
    }

    function setFormatBarOpen(open) {
      formatBarOpen.value = Boolean(open);
    }

    function setEditorMode(mode) {
      const next = mode === "plain" ? "plain" : "rich";
      setPreference("editorMode", next);
      nextTick(() => {
        const block = blocks.value[targetIndex.value];
        if (block && editorRoot.value) focusBlock(block.id, "end");
      });
    }

    function applyBlockStyle(type) {
      const index = targetIndex.value;
      const block = blocks.value[index];
      if (!block || !type || block.type === type) return;
      activeBlockIndex.value = index;
      session.setBlockType(index, type);
      if (type === "table" && !block.text.trim()) {
        session.updateBlockText(index, TABLE_SKELETON);
      }
      if (type === "divider") {
        const id = session.addBlock(index + 1, { type: "text" });
        focusBlock(id, "start");
        return;
      }
      focusBlock(block.id, "end");
    }

    function formatInline(format) {
      const el = currentBlockInput();
      const row = el?.closest?.(".block-row");
      const index = row
        ? blocks.value.findIndex((block) => block.id === row.dataset.blockId)
        : targetIndex.value;
      const block = blocks.value[index];
      if (!el || !block) return;
      if (!["text", "heading1", "heading2", "heading3", "bullet", "numbered", "todo", "quote", "callout"].includes(block.type)) {
        return;
      }
      const sel = window.getSelection();
      if (!sel || !sel.rangeCount || !el.contains(sel.anchorNode)) {
        activeBlockIndex.value = index;
        el.focus({ preventScroll: true });
        setCaret(el, "end");
      }
      let href = "";
      if (format === "link") {
        href = window.prompt(t("editor.linkPrompt"), "https://") || "";
        if (!href) return;
      }
      const labelKey = format === "link" ? "editor.linkText" : `editor.${format}`;
      const ok = applyInlineFormat(el, format, {
        plain: plainText.value,
        href,
        label: t(labelKey),
      });
      if (!ok) return;
      el.dispatchEvent(new InputEvent("input", { bubbles: true, inputType: "format" }));
      el.focus({ preventScroll: true });
    }

    /* ---------------------------------------------------------------- blocks */
    function onBlockInput(index, payload) {
      const text = payload.text;
      session.updateBlockText(index, text);
      const block = session.blocks[index];
      if (!block) return;
      if (block.type === "image" || block.type === "video") return;
      if (text.startsWith("/") && !text.includes("\n")) {
        slash.open = true;
        slash.blockIndex = index;
        slash.query = text.slice(1);
        slash.index = 0;
        nextTick(() => positionSlash(payload.el));
      } else if (slash.open && slash.blockIndex === index) {
        slash.open = false;
      }
    }

    function positionSlash(el) {
      const row = el?.closest(".block-row");
      if (!row) return;
      const rect = row.getBoundingClientRect();
      const width = 320;
      let left = rect.left;
      if (window.innerWidth <= 700) left = 12;
      left = Math.max(12, Math.min(left, window.innerWidth - width - 16));
      let top = rect.bottom + 8;
      if (top + 360 > window.innerHeight) top = Math.max(12, rect.top - 356);
      slash.left = left;
      slash.top = top;
    }

    function handleSlashKey(event) {
      const list = filteredCommands.value;
      const count = list.length;
      if (event.key === "Escape") {
        event.preventDefault();
        const block = session.blocks[slash.blockIndex];
        slash.open = false;
        if (block) {
          if (block.text.startsWith("/")) session.updateBlockText(slash.blockIndex, "");
          syncActiveBlockText(slash.blockIndex, "");
          focusBlock(block.id, "start");
        }
        return true;
      }
      if (event.key === "ArrowDown") {
        event.preventDefault();
        if (count) slash.index = (slash.index + 1) % count;
        return true;
      }
      if (event.key === "ArrowUp") {
        event.preventDefault();
        if (count) slash.index = (slash.index - 1 + count) % count;
        return true;
      }
      if (event.key === "Enter" || event.key === "Tab") {
        event.preventDefault();
        if (count) chooseCommand(list[slash.index]);
        else slash.open = false;
        return true;
      }
      return false;
    }

    async function chooseCommand(cmd) {
      const index = slash.blockIndex;
      const block = session.blocks[index];
      if (!block || !cmd) return;
      slash.open = false;
      session.updateBlockText(index, "");
      syncActiveBlockText(index, "");
      session.setBlockType(index, cmd.type);
      if (cmd.type === "table") {
        session.updateBlockText(index, TABLE_SKELETON);
      }
      if (cmd.type === "divider") {
        const id = session.addBlock(index + 1, { type: "text" });
        focusBlock(id, "start");
      } else {
        focusBlock(block.id, "start");
      }
    }

    function applyMarkdownShortcut(event, el, index) {
      if (event.key !== " " || event.shiftKey || event.metaKey || event.ctrlKey || event.altKey) return false;
      const block = session.blocks[index];
      if (!block) return false;
      const offset = getCaretOffset(el);
      const text = (el.textContent || "").replace(/\u200B/g, "");
      if (offset !== text.length || text !== block.text) return false;
      const type = MARKDOWN_PREFIXES[text];
      if (!type) return false;
      event.preventDefault();
      session.updateBlockText(index, "");
      syncActiveBlockText(index, "");
      session.setBlockType(index, type);
      focusBlock(block.id, "start");
      return true;
    }

    function onBlockKeydown(event, el, index) {
      if (event.isComposing) return;
      if (slash.open && slash.blockIndex === index) {
        if (handleSlashKey(event)) return;
      }
      if (!plainText.value && applyMarkdownShortcut(event, el, index)) return;

      const block = session.blocks[index];
      if (!block) return;

      if (event.key === "Enter" && (event.metaKey || event.ctrlKey) && block.type === "todo") {
        event.preventDefault();
        session.toggleBlockChecked(index);
        return;
      }

      if (event.key === "Enter" && !event.shiftKey && block.type !== "code") {
        event.preventDefault();
        insertAfterCaret(index, el);
        return;
      }

      if (event.key === "Backspace" && !hasSelection(el) && isAtStart(el)) {
        if (index === 0) return;
        const previous = session.blocks[index - 1];
        if (!previous) return;
        event.preventDefault();
        const current = session.blocks[index];
        if (!current.text && previous.type !== "divider") {
          session.removeBlock(index);
          focusBlock(previous.id, "end");
          return;
        }
        if (previous.type === "divider") return;
        const before = previous.text;
        const merged = before + current.text;
        session.updateBlockText(index - 1, merged);
        session.removeBlock(index);
        focusBlock(previous.id, "end");
        return;
      }

      if (event.key === "ArrowUp" && isAtStart(el) && index > 0) {
        event.preventDefault();
        focusBlock(session.blocks[index - 1].id, "end");
        return;
      }

      if (event.key === "ArrowDown" && isAtEnd(el) && index < session.blocks.length - 1) {
        event.preventDefault();
        focusBlock(session.blocks[index + 1].id, "start");
        return;
      }

      if (event.key === "Escape") {
        blockMenu.open = false;
        iconPicker.open = false;
        coverPicker.open = false;
      }
    }

    function splitPlainAtCaret(el) {
      const sel = window.getSelection();
      if (!sel || sel.rangeCount === 0) return { before: "", after: "" };
      const range = sel.getRangeAt(0);
      if (!range.collapsed) range.deleteContents();
      const start = range.startContainer;
      const startOffset = range.startOffset;
      const beforeRange = document.createRange();
      beforeRange.selectNodeContents(el);
      beforeRange.setEnd(start, startOffset);
      const afterRange = document.createRange();
      afterRange.selectNodeContents(el);
      afterRange.setStart(start, startOffset);
      return {
        before: beforeRange.cloneContents().textContent || "",
        after: afterRange.cloneContents().textContent || "",
      };
    }

    function insertAfterCaret(index, el) {
      const block = session.blocks[index];
      const isEmptyList = !block.text.trim() && ["bullet", "numbered", "todo", "quote"].includes(block.type);
      if (isEmptyList) {
        session.setBlockType(index, "text");
        focusBlock(block.id, "start");
        return;
      }
      const { before, after } = block.type === "code"
        ? splitAtCaret(el)
        : plainText.value
          ? splitPlainAtCaret(el)
          : splitMarkdownAtCaret(el);
      if (before !== block.text) session.updateBlockText(index, before);
      let nextType = "text";
      if (["bullet", "numbered", "todo"].includes(block.type)) nextType = block.type;
      const id = session.addBlock(index + 1, { type: nextType, text: after });
      focusBlock(id, "start");
    }

    function addBlockAtEnd() {
      const last = session.blocks[session.blocks.length - 1];
      const id = session.addBlock(session.blocks.length, { type: "text" });
      focusBlock(id, "start");
      if (last && last.type === "divider") focusBlock(id, "start");
    }

    function addBlockAfter(index) {
      const block = session.blocks[index];
      const id = session.addBlock(index + 1, { type: "text" });
      focusBlock(id, "start");
      if (block?.type === "callout" && !block.text) {
        /* keep the callout intact */
      }
    }

    function onBlockToggle(index) {
      session.toggleBlockChecked(index);
    }

    function onBlockPaste(index, payload) {
      const source = typeof payload === "string" ? { text: payload } : (payload || {});
      const parsed = parseClipboardBlocks(source);
      if (!parsed.length) return;
      const current = session.blocks[index];
      const replaceCurrent = Boolean(
        current && !current.text && !["divider", "image", "video", "webclip"].includes(current.type)
      );
      let insertAt = replaceCurrent ? index : index + 1;
      for (const item of parsed) {
        session.addBlock(insertAt, { type: item.type, text: item.text });
        if (item.props && Object.keys(item.props).length) session.updateBlockProps(insertAt, item.props);
        if (item.checked) session.toggleBlockChecked(insertAt);
        insertAt += 1;
      }
      // The empty placeholder row is replaced by the pasted blocks. Removing it
      // after insertion keeps every pasted block mounted with its real content.
      if (replaceCurrent) session.removeBlock(insertAt);
      const target = session.blocks[insertAt - 1];
      if (target) focusBlock(target.id, "end");
    }

    /* ---------------------------------------------------------------- menus */
    function openBlockMenu(event, index) {
      const rect = event.currentTarget.getBoundingClientRect();
      blockMenu.open = true;
      blockMenu.index = index;
      blockMenu.left = Math.max(8, Math.min(rect.right + 4, window.innerWidth - 244));
      blockMenu.top = Math.max(8, Math.min(rect.top, window.innerHeight - 240));
      nextTick(() => {
        const menu = blockMenuEl.value;
        if (!menu) return;
        const width = menu.offsetWidth || 232;
        const height = menu.offsetHeight || 240;
        blockMenu.left = Math.max(8, Math.min(rect.right + 4, window.innerWidth - width - 8));
        blockMenu.top = Math.max(8, Math.min(rect.top, window.innerHeight - height - 8));
      });
    }

    function convertCurrentBlock(type) {
      const index = blockMenu.index;
      const block = session.blocks[index];
      blockMenu.open = false;
      if (!block || block.type === type) return;
      session.setBlockType(index, type);
      if (type === "table" && !block.text.trim()) {
        session.updateBlockText(index, TABLE_SKELETON);
      }
      if (type === "divider") return;
      focusBlock(block.id, "end");
    }

    async function copyBlock() {
      const block = session.blocks[blockMenu.index];
      blockMenu.open = false;
      if (!block) return;
      const ok = await copyText(block.text || "");
      toast(ok ? t("toast.blockCopied") : t("toast.nothingToCopy"), { timeout: 1500 });
    }

    function duplicateCurrentBlock() {
      const id = session.duplicateBlock(blockMenu.index);
      blockMenu.open = false;
      if (id) focusBlock(id, "end");
    }

    function deleteCurrentBlock() {
      const index = blockMenu.index;
      blockMenu.open = false;
      session.removeBlock(index);
      const at = session.blocks[Math.min(index, session.blocks.length - 1)];
      if (at) focusBlock(at.id, "end");
    }

    function convertCurrentClip() {
      const index = blockMenu.index;
      const block = session.blocks[index];
      blockMenu.open = false;
      if (!block || block.type !== "webclip") return;
      const parsed = parseClipboardBlocks({
        html: block.props?.html || "",
        text: block.text || "",
      });
      if (block.props?.caption) {
        parsed.push({ type: "text", text: block.props.caption, props: {} });
      }
      if (!parsed.length) {
        toast(t("toast.nothingToCopy"), { type: "error" });
        return;
      }
      const id = session.replaceBlockWith(index, parsed);
      if (id) focusBlock(id, "start");
      toast(t("toast.clipConverted"));
    }

    function moveCurrent(direction) {
      const to = blockMenu.index + direction;
      if (to < 0 || to >= session.blocks.length) return;
      const id = session.blocks[blockMenu.index].id;
      session.moveBlock(blockMenu.index, to);
      blockMenu.open = false;
      focusBlock(id, "end");
    }

    /* ---------------------------------------------------------------- drag + drop */
    function onDragStart(index) {
      dragIndex.value = index;
      dragOver.value = index;
    }

    function onDragOver(index) {
      if (dragIndex.value === null) return;
      dragOver.value = index;
    }

    function onDrop(index) {
      if (dragIndex.value === null) return;
      const from = dragIndex.value;
      const to = index > from ? index - 1 : index;
      if (from !== to) session.moveBlock(from, to);
      dragIndex.value = null;
      dragOver.value = null;
    }

    function onDragEnd() {
      dragIndex.value = null;
      dragOver.value = null;
    }

    /* ---------------------------------------------------------------- pickers */
    function openIconPicker(event) {
      const rect = event.currentTarget.getBoundingClientRect();
      iconPicker.open = !iconPicker.open;
      iconPicker.left = Math.max(8, Math.min(rect.left, window.innerWidth - 280));
      iconPicker.top = Math.max(8, Math.min(rect.bottom + 6, window.innerHeight - 300));
    }

    function chooseEmoji(emoji) {
      session.updatePageMeta({ icon: emoji });
      iconPicker.open = false;
      emojiDraft.value = "";
    }

    function openCoverPicker(event) {
      const rect = event.currentTarget.getBoundingClientRect();
      pageImages.value = collectPageImages();
      coverPicker.open = !coverPicker.open;
      coverPicker.left = Math.max(8, Math.min(rect.left - 120, window.innerWidth - 300));
      coverPicker.top = Math.max(8, Math.min(rect.bottom + 6, window.innerHeight - 340));
    }

    function chooseCover(cover) {
      session.updatePageMeta({ cover });
      coverPicker.open = false;
    }

    async function uploadCover(event) {
      const file = event.target.files?.[0];
      if (!file) return;
      uploadingCover.value = true;
      try {
        const res = await api.upload(file);
        chooseCover(res.url);
        toast(t("editor.coverUploaded"));
      } catch (err) {
        toast(err.message || t("editor.coverUploadFailed"), { type: "error" });
      } finally {
        uploadingCover.value = false;
        event.target.value = "";
      }
    }

    /* ---------------------------------------------------------------- tags */
    async function startTag() {
      addingTag.value = true;
      await nextTick();
      tagInputEl.value?.focus();
    }

    async function commitTag(keepOpen = false) {
      const raw = tagDraft.value.trim().replace(/^#/, "").replace(/\s+/g, "-");
      if (raw && page.value && !(page.value.tags || []).includes(raw)) {
        session.updatePageMeta({ tags: [...(page.value.tags || []), raw] });
      }
      tagDraft.value = "";
      if (keepOpen) {
        addingTag.value = true;
        await nextTick();
        tagInputEl.value?.focus();
      } else {
        addingTag.value = false;
      }
    }

    function cancelTag() {
      tagDraft.value = "";
      addingTag.value = false;
    }

    function removeTag(tag) {
      if (!page.value) return;
      session.updatePageMeta({ tags: (page.value.tags || []).filter((t) => t !== tag) });
    }

    /* ---------------------------------------------------------------- misc */
    function scrollToBlock(id) {
      const row = editorRoot.value?.querySelector(`[data-block-id="${id}"]`);
      row?.scrollIntoView({ behavior: "smooth", block: "center" });
    }

    function goHome() {
      navigate("/");
    }

    function onDocumentPointer(event) {
      const target = event.target;
      if (!(target instanceof Element)) return;
      if (blockMenu.open && !target.closest(".block-menu") && !target.closest(".gutter-btn--drag")) {
        blockMenu.open = false;
      }
      if (iconPicker.open && !target.closest(".icon-pop") && !target.closest(".page-icon-btn") && !target.closest(".tool-icon")) {
        iconPicker.open = false;
      }
      if (coverPicker.open && !target.closest(".cover-pop") && !target.closest(".cover-trigger")) {
        coverPicker.open = false;
      }
      if (slash.open) {
        const row = target.closest(".block-row");
        const slashBlockId = session.blocks[slash.blockIndex]?.id;
        if (!target.closest(".slash-menu") && (!row || row.dataset.blockId !== slashBlockId)) {
          slash.open = false;
        }
      }
    }

    const KEEP_TYPES = new Set([
      "text", "heading1", "heading2", "heading3", "bullet", "numbered",
      "todo", "quote", "callout", "code", "image", "video",
    ]);

    function rememberBlockFocus(event) {
      const row = event.target?.closest?.(".block-row");
      if (!row) return;
      const index = session.blocks.findIndex((block) => block.id === row.dataset.blockId);
      if (index >= 0) activeBlockIndex.value = index;
    }

    function rememberFileMeta(file) {
      if (!file?.url) return;
      const previous = fileMeta.value[file.url] || {};
      const nextSize = Number(file.size);
      fileMeta.value = {
        ...fileMeta.value,
        [file.url]: {
          url: file.url,
          name: previous.name || file.filename || file.name || "",
          size: Number.isFinite(nextSize) ? Math.max(0, nextSize) : (previous.size || 0),
          contentType: file.contentType || previous.contentType || "",
        },
      };
    }

    async function loadAttachmentFiles() {
      try {
        const data = await api.files();
        const next = { ...fileMeta.value };
        for (const file of data.files || []) {
          if (!file?.url) continue;
          const previous = next[file.url] || {};
          next[file.url] = {
            url: file.url,
            name: previous.name || file.name || "",
            size: Number(file.size) || previous.size || 0,
            contentType: file.contentType || previous.contentType || "",
          };
        }
        fileMeta.value = next;
      } catch (err) {
        /* Attachment labels from note content still work without the index. */
      }
    }

    function attachmentIcon(kind) {
      if (kind === "video") return "play";
      if (kind === "audio") return "music";
      if (kind === "pdf" || kind === "text") return "file-text";
      return "paperclip";
    }

    function attachmentMeta(item) {
      const parts = [];
      if (item?.ext) parts.push(String(item.ext).toUpperCase());
      if (Number(item?.size) > 0) parts.push(formatBytes(item.size));
      return parts.join(" · ") || t("attachments.file");
    }

    function openPreview(item) {
      if (item?.url) previewItem.value = item;
    }

    function closePreview() {
      previewItem.value = null;
    }

    function openFilePicker() {
      filePickerOpen.value = true;
    }

    function markdownLinkLabel(value) {
      const clean = String(value || "")
        .replace(/[\[\]\\]/g, "")
        .replace(/\s+/g, " ")
        .trim();
      return clean || t("attachments.file");
    }

    function insertFiles(files) {
      const list = Array.from(files || []).filter((file) => file?.url);
      if (!list.length) return;
      let index = activeBlockIndex.value >= 0
        ? Math.min(activeBlockIndex.value + 1, session.blocks.length)
        : session.blocks.length;
      let lastId = "";
      for (const file of list) {
        rememberFileMeta(file);
        const displayName = String(file.filename || file.name || "").trim() || t("attachments.file");
        const ext = attachmentExtension(displayName, file.url);
        const kind = attachmentKind(ext, file.contentType || "");
        let id = "";
        if (kind === "image") {
          id = session.addBlock(index, { type: "image", text: "", focus: false });
          session.updateBlockProps(index, { src: file.url, alt: displayName, name: displayName });
        } else if (kind === "video") {
          id = session.addBlock(index, { type: "video", text: "", focus: false });
          session.updateBlockProps(index, { src: file.url, name: displayName, alt: displayName });
        } else {
          id = session.addBlock(index, {
            type: "text",
            text: `[${markdownLinkLabel(displayName)}](${file.url})`,
            focus: false,
          });
        }
        if (id) lastId = id;
        index += 1;
      }
      activeBlockIndex.value = Math.max(0, index - 1);
      filePickerOpen.value = false;
      nextTick(() => {
        if (lastId) focusBlock(lastId, "end");
      });
      toast(t("files.inserted"));
    }

    function insertFile(file) {
      insertFiles([file]);
    }

    function onCrossReplace({ startIndex, endIndex, startType, before, after, inserted }) {
      const id = session.replaceBlockRange(
        startIndex,
        endIndex,
        `${before || ""}${inserted || ""}${after || ""}`,
        { asText: !KEEP_TYPES.has(startType) }
      );
      if (id) focusBlock(id, (before || "").length + (inserted || "").length);
    }

    onMounted(async () => {
      document.addEventListener("pointerdown", onDocumentPointer);
      if (!session.loaded && !session.loading) session.load();
      loadAttachmentFiles();
      await nextTick();
      maybeFocusTitle();
    });
    onBeforeUnmount(() => {
      document.removeEventListener("pointerdown", onDocumentPointer);
      crossSelection?.destroy();
      crossSelection = null;
    });

    return {
      state,
      ui,
      session,
      editorRoot,
      page,
      blocks,
      wordCount,
      editorMode,
      plainText,
      showSkeleton,
      missing,
      headings,
      titleEl,
      blockListEl,
      activeBlockIndex,
      filePickerOpen,
      previewItem,
      attachments,
      tagInputEl,
      blockMenuEl,
      addingTag,
      tagDraft,
      emojiDraft,
      dragIndex,
      dragOver,
      uploadingCover,
      slash,
      blockMenu,
      iconPicker,
      coverPicker,
      filteredCommands,
      turnIntoCommands,
      formatBarOpen,
      activeBlock,
      activeBlockType,
      blockFormatable,
      inlineDisabled,
      COVERS,
      pageImages,
      EMOJI_CHOICES,
      BLOCK_LABEL_KEYS,
      ordinalFor,
      focusBlock,
      rememberBlockFocus,
      openFilePicker,
      insertFile,
      insertFiles,
      attachmentIcon,
      attachmentMeta,
      openPreview,
      closePreview,
      onTitleInput,
      onTitleKeydown,
      onTitlePaste,
      setFormatBarOpen,
      setEditorMode,
      applyBlockStyle,
      formatInline,
      onBlockInput,
      onBlockKeydown,
      handleSlashKey,
      chooseCommand,
      convertCurrentBlock,
      addBlockAtEnd,
      addBlockAfter,
      onBlockToggle,
      onBlockPaste,
      openBlockMenu,
      copyBlock,
      duplicateCurrentBlock,
      deleteCurrentBlock,
      convertCurrentClip,
      moveCurrent,
      onDragStart,
      onDragOver,
      onDrop,
      onDragEnd,
      openIconPicker,
      chooseEmoji,
      openCoverPicker,
      chooseCover,
      uploadCover,
      startTag,
      commitTag,
      cancelTag,
      removeTag,
      scrollToBlock,
      goHome,
      quickJot,
      openQuickJot,
      toast,
      navigate,
      formatLongDate,
      formatRelative,
      plural,
      setCaret,
      t,
    };
  },
  template: `
<div class="editor" :class="{ 'is-plain': plainText }" ref="editorRoot" v-if="page && !showSkeleton">
  <div class="cover" v-if="page.cover">
    <img :src="page.cover" alt="">
    <div class="cover__actions">
      <button class="cover__btn cover-trigger" type="button" @click.stop="openCoverPicker">
        <AppIcon name="palette" :size="12" /> {{ t('editor.changeCover') }}
      </button>
      <button class="cover__btn" type="button" @click="chooseCover('')">
        <AppIcon name="x" :size="12" /> {{ t('common.remove') }}
      </button>
    </div>
  </div>

  <div class="editor__inner">
    <div class="editor__header">
      <div class="editor__meta-line">
        <span>{{ formatLongDate(page.createdAt) }}</span>
        <span class="dot"></span>
        <span>{{ t('editor.edited', { time: formatRelative(page.updatedAt) }) }}</span>
        <div class="tags">
          <button v-for="tag in (page.tags || [])" :key="tag" class="tag tag--removable" type="button" :title="t('editor.removeTag', { tag })" @click="removeTag(tag)">
            #{{ tag }}
            <AppIcon name="x" :size="9" />
          </button>
          <input
            v-if="addingTag"
            ref="tagInputEl"
            v-model="tagDraft"
            class="tag tag-input"
            :placeholder="t('editor.tagPlaceholder')"
            :aria-label="t('editor.addTag')"
            @keydown.enter.prevent="commitTag(true)"
            @keydown.esc.prevent="cancelTag"
            @blur="commitTag(false)"
          >
          <button v-else class="tag tag--add" type="button" @click="startTag">+ {{ t('editor.addTag') }}</button>
        </div>
      </div>

      <div class="editor__title-row">
        <button class="page-icon-btn" :class="{ 'page-icon-btn--empty': !page.icon }" type="button" :title="t('editor.changeIcon')" @click.stop="openIconPicker">
          <template v-if="page.icon">{{ page.icon }}</template>
          <AppIcon v-else name="plus" :size="14" />
        </button>
        <h1
          ref="titleEl"
          class="page-title"
          contenteditable="true"
          spellcheck="false"
          role="textbox"
          :aria-label="t('editor.pageTitle')"
          @input="onTitleInput"
          @keydown="onTitleKeydown"
          @paste="onTitlePaste"
        ></h1>
      </div>

      <div class="editor__byline">
        <span>{{ plural(wordCount, 'word') }}</span>
        <span class="sep"></span>
        <span>{{ plural(blocks.length, 'block') }}</span>
        <span class="sep"></span>
        <span>{{ page.updatedAt ? t('editor.updated', { time: formatRelative(page.updatedAt) }) : t('editor.createdNow') }}</span>
      </div>

      <div class="editor__toolbar" :class="{ 'is-visible': !page.cover }">
        <button class="tool-btn cover-trigger" type="button" @click.stop="openCoverPicker">
          <AppIcon name="palette" :size="13" /> {{ page.cover ? t('editor.changeCover') : t('editor.addCover') }}
        </button>
        <button v-if="!page.icon" class="tool-btn tool-icon" type="button" @click.stop="openIconPicker">
          <AppIcon name="sparkles" :size="13" /> {{ t('editor.addIcon') }}
        </button>
        <button class="tool-btn" type="button" @click="startTag">
          <AppIcon name="tag" :size="13" /> {{ t('editor.addTag') }}
        </button>
        <button class="tool-btn" type="button" @click="openFilePicker">
          <AppIcon name="hard-drive" :size="13" /> {{ t('files.insert') }}
        </button>
        <button class="tool-btn" type="button" @click="openQuickJot()">
          <AppIcon name="zap" :size="13" /> {{ t('editor.quickJot') }}
        </button>
        <button class="tool-btn" type="button" @click="ui.aiOpen = true">
          <AppIcon name="sparkles" :size="13" /> {{ t('editor.aiAssist') }}
        </button>
      </div>

      <div class="format-bar" :class="{ 'is-plain': plainText, 'is-collapsed': !formatBarOpen }" role="toolbar" :aria-label="t('editor.formatting')">
        <button
          v-if="!formatBarOpen"
          class="format-bar__toggle"
          type="button"
          :aria-label="t('editor.expandFormatting')"
          :title="t('editor.expandFormatting')"
          aria-expanded="false"
          @mousedown.prevent
          @click="setFormatBarOpen(true)"
        >
          <AppIcon name="edit-3" :size="14" />
          <span>{{ t('editor.formatting') }}</span>
          <AppIcon name="chevron-down" :size="13" />
        </button>
        <template v-else>
          <div class="format-bar__group format-bar__group--blocks" role="group" :aria-label="t('editor.blockStyle')">
            <button
              v-for="cmd in turnIntoCommands"
              :key="cmd.type"
              class="format-btn format-btn--block"
              :class="{ 'is-active': activeBlockType === cmd.type }"
              type="button"
              :disabled="!blockFormatable"
              :aria-label="cmd.name"
              :aria-pressed="activeBlockType === cmd.type"
              :title="cmd.name"
              @mousedown.prevent
              @click="applyBlockStyle(cmd.type)"
            >
              <AppIcon :name="cmd.icon" :size="15" />
            </button>
          </div>
          <div class="format-bar__actions">
            <div class="format-bar__group format-bar__group--inline" role="group" :aria-label="t('editor.formatting')">
              <button class="format-btn" type="button" :disabled="inlineDisabled" :aria-label="t('editor.bold')" :title="t('editor.bold') + ' (⌘B)'" @mousedown.prevent @click="formatInline('bold')">
                <AppIcon name="bold" :size="14" />
              </button>
              <button class="format-btn" type="button" :disabled="inlineDisabled" :aria-label="t('editor.italic')" :title="t('editor.italic') + ' (⌘I)'" @mousedown.prevent @click="formatInline('italic')">
                <AppIcon name="italic" :size="14" />
              </button>
              <button class="format-btn" type="button" :disabled="inlineDisabled" :aria-label="t('editor.strike')" :title="t('editor.strike') + ' (⇧⌘X)'" @mousedown.prevent @click="formatInline('strike')">
                <AppIcon name="strikethrough" :size="14" />
              </button>
              <button class="format-btn" type="button" :disabled="inlineDisabled" :aria-label="t('editor.inlineCode')" :title="t('editor.inlineCode') + ' (⌘E)'" @mousedown.prevent @click="formatInline('code')">
                <AppIcon name="code" :size="14" />
              </button>
              <button class="format-btn" type="button" :disabled="inlineDisabled" :aria-label="t('editor.link')" :title="t('editor.link') + ' (⌘K)'" @mousedown.prevent @click="formatInline('link')">
                <AppIcon name="link" :size="14" />
              </button>
            </div>
            <span class="format-bar__sep format-bar__sep--actions" aria-hidden="true"></span>
            <div class="format-bar__tail">
              <div class="format-modes" role="group" :aria-label="t('editor.editMode')">
                <button
                  class="format-mode"
                  :class="{ 'is-active': !plainText }"
                  type="button"
                  :aria-pressed="!plainText"
                  :title="t('editor.richText')"
                  @click="setEditorMode('rich')"
                >
                  <AppIcon name="edit-3" :size="12" /> {{ t('editor.richText') }}
                </button>
                <button
                  class="format-mode"
                  :class="{ 'is-active': plainText }"
                  type="button"
                  :aria-pressed="plainText"
                  :title="t('editor.plainModeHint')"
                  @click="setEditorMode('plain')"
                >
                  <AppIcon name="text" :size="12" /> {{ t('editor.plainText') }}
                </button>
              </div>
              <button
                class="format-bar__collapse"
                type="button"
                :aria-label="t('editor.collapseFormatting')"
                :title="t('editor.collapseFormatting')"
                aria-expanded="true"
                @mousedown.prevent
                @click="setFormatBarOpen(false)"
              >
                <AppIcon name="chevron-up" :size="14" />
              </button>
            </div>
          </div>
        </template>
      </div>

      <div ref="blockListEl" class="block-list" :data-block-count="blocks.length" @focusin="rememberBlockFocus">
        <BlockRow
          v-for="(block, index) in blocks"
          :key="block.id"
          :block="block"
          :index="index"
          :ordinal="ordinalFor(index)"
          :menu-open="blockMenu.open && blockMenu.index === index"
          :plain-text="plainText"
          :is-dragging="dragIndex === index"
          :is-drop-target="dragOver === index && dragIndex !== null && dragIndex !== index"
          @input="onBlockInput(index, $event)"
          @keydown="onBlockKeydown($event, $event.target, index)"
          @paste-blocks="onBlockPaste(index, $event)"
          @props="session.updateBlockProps(index, $event)"
          @toggle="onBlockToggle(index)"
          @add-after="addBlockAfter(index)"
          @menu="openBlockMenu($event, index)"
          @drag-start="onDragStart(index)"
          @drag-over="onDragOver(index)"
          @drop="onDrop(index)"
          @drag-end="onDragEnd"
        />
        <button class="editor__add" type="button" @click="addBlockAtEnd">
          <AppIcon name="plus" :size="14" /> {{ t('editor.addBlock') }}
        </button>
      </div>

      <section v-if="attachments.length" class="attachments" :aria-label="t('attachments.title')">
        <div class="attachments__head">
          <span class="attachments__title"><AppIcon name="paperclip" :size="13" /> {{ t('attachments.title') }}</span>
          <span class="attachments__count">{{ attachments.length }}</span>
        </div>
        <div class="attachments__list">
          <button
            v-for="item in attachments"
            :key="item.url"
            class="attachment-card"
            type="button"
            :title="item.name"
            @click="openPreview(item)"
          >
            <span class="attachment-card__thumb" :class="'attachment-card__thumb--' + item.kind">
              <img v-if="item.kind === 'image'" :src="item.url" alt="" loading="lazy" decoding="async">
              <AppIcon v-else :name="attachmentIcon(item.kind)" :size="18" />
            </span>
            <span class="attachment-card__copy">
              <span class="attachment-card__name">{{ item.name }}</span>
              <span class="attachment-card__meta">{{ attachmentMeta(item) }}</span>
            </span>
            <span class="attachment-card__eye" aria-hidden="true"><AppIcon name="eye" :size="13" /></span>
          </button>
        </div>
      </section>

      <div class="editor__footer">
        <div class="foot-left">
          <span class="save-hint"><AppIcon name="check-circle" :size="12" /> {{ t('editor.autosave') }}</span>
          <span class="dot"></span>
          <span>{{ t('editor.exportReady') }}</span>
        </div>
        <div class="foot-right">
          <span>{{ page.tags?.length ? '#' + page.tags.join(' #') : t('common.noTags') }}</span>
          <span class="dot"></span>
          <span>JOTXT v{{ state.meta.version }}</span>
        </div>
      </div>
    </div>
  </div>

  <SlashMenu
    v-if="slash.open"
    :commands="filteredCommands"
    :active-index="slash.index"
    :position="{ top: slash.top, left: slash.left }"
    @select="chooseCommand"
    @hover="slash.index = $event"
  />

  <div v-if="blockMenu.open" ref="blockMenuEl" class="block-menu" :style="{ top: blockMenu.top + 'px', left: blockMenu.left + 'px' }">
    <div class="block-menu__label">{{ blocks[blockMenu.index]?.type && BLOCK_LABEL_KEYS[blocks[blockMenu.index].type] ? t(BLOCK_LABEL_KEYS[blocks[blockMenu.index].type]) : t('editor.blockMenu') }}</div>
    <div class="block-menu__label block-menu__label--sub">{{ t('editor.turnInto') }}</div>
    <div class="block-menu__types" role="group" :aria-label="t('editor.turnInto')">
      <button
        v-for="cmd in turnIntoCommands"
        :key="cmd.type"
        class="block-type-btn"
        :class="{ 'is-active': blocks[blockMenu.index]?.type === cmd.type }"
        type="button"
        :title="cmd.name"
        :aria-pressed="blocks[blockMenu.index]?.type === cmd.type ? 'true' : 'false'"
        @click="convertCurrentBlock(cmd.type)"
      >
        <AppIcon :name="cmd.icon" :size="13" />
        <span>{{ cmd.name }}</span>
      </button>
    </div>
    <div class="menu-divider"></div>
    <button class="block-menu__item" type="button" @click="duplicateCurrentBlock">
      <AppIcon name="files" :size="13" /> {{ t('editor.duplicate') }}
    </button>
    <button class="block-menu__item" type="button" @click="copyBlock">
      <AppIcon name="copy" :size="13" /> {{ t('editor.copyText') }}
    </button>
    <button class="block-menu__item" type="button" @click="moveCurrent(-1)">
      <AppIcon name="arrow-up" :size="13" /> {{ t('editor.moveUp') }}
    </button>
    <button class="block-menu__item" type="button" @click="moveCurrent(1)">
      <AppIcon name="arrow-down" :size="13" /> {{ t('editor.moveDown') }}
    </button>
    <div class="menu-divider"></div>
    <button
      v-if="blocks[blockMenu.index]?.type === 'webclip'"
      class="block-menu__item"
      type="button"
      @click="convertCurrentClip"
    >
      <AppIcon name="file-text" :size="13" /> {{ t('blocks.convertClip') }}
    </button>
    <button class="block-menu__item block-menu__item--danger" type="button" @click="deleteCurrentBlock">
      <AppIcon name="trash" :size="13" /> {{ t('editor.deleteBlock') }}
    </button>
  </div>

  <div v-if="iconPicker.open" class="icon-pop" :style="{ top: iconPicker.top + 'px', left: iconPicker.left + 'px' }">
    <div class="icon-pop__head"><span>{{ t('editor.pageIcon') }}</span><button type="button" class="icon-btn" style="width:1.4rem;height:1.4rem" @click="iconPicker.open = false"><AppIcon name="x" :size="12" /></button></div>
    <div class="icon-grid">
      <button v-for="emoji in EMOJI_CHOICES" :key="emoji" class="icon-cell" type="button" @click="chooseEmoji(emoji)">{{ emoji }}</button>
    </div>
    <div class="icon-pop__custom">
      <input v-model="emojiDraft" maxlength="4" :placeholder="t('editor.emojiPlaceholder')" :aria-label="t('editor.customIcon')">
      <button class="btn btn--sm" type="button" @click="chooseEmoji(emojiDraft || '◻')">{{ t('editor.use') }}</button>
    </div>
  </div>

  <div v-if="coverPicker.open" class="cover-pop" :style="{ top: coverPicker.top + 'px', left: coverPicker.left + 'px' }">
    <div class="icon-pop__head"><span>{{ t('editor.cover') }}</span><button type="button" class="icon-btn" style="width:1.4rem;height:1.4rem" @click="coverPicker.open = false"><AppIcon name="x" :size="12" /></button></div>
    <div class="cover-pop__grid">
      <button v-for="cover in COVERS" :key="cover" class="cover-pop__item" type="button" @click="chooseCover(cover)">
        <img :src="cover" alt="">
      </button>
    </div>
    <div class="cover-pop__label">{{ t('editor.coverFromPage') }}</div>
    <div v-if="pageImages.length" class="cover-pop__grid cover-pop__grid--page">
      <button v-for="image in pageImages" :key="image" class="cover-pop__item" type="button" @click="chooseCover(image)">
        <img :src="image" alt="">
      </button>
    </div>
    <p v-else class="cover-pop__empty">{{ t('editor.coverNoImages') }}</p>
    <button class="cover-pop__none" type="button" @click="chooseCover('')">
      <AppIcon name="x" :size="12" /> {{ t('editor.noCover') }}
    </button>
    <label class="cover-pop__upload">
      <AppIcon name="plus" :size="12" /> {{ uploadingCover ? t('editor.uploadingCover') : t('editor.uploadCover') }}
      <input type="file" accept="image/png,image/jpeg,image/webp,image/gif" hidden @change="uploadCover">
    </label>
  </div>

  <FileInsertModal v-if="filePickerOpen" @close="filePickerOpen = false" @select="insertFile" @select-many="insertFiles" />

  <QuickPreview v-if="previewItem" :item="previewItem" @close="closePreview" />

  <aside v-if="headings.length > 2" class="outline" :aria-label="t('editor.outline')">
    <div class="outline__label">{{ t('editor.outline') }}</div>
    <button
      v-for="heading in headings"
      :key="heading.id"
      class="outline__link"
      :class="{ 'outline__link--h2': heading.type === 'heading2', 'outline__link--h3': heading.type === 'heading3' }"
      type="button"
      @click="scrollToBlock(heading.id)"
    >{{ heading.text }}</button>
  </aside>
</div>

<div v-else-if="showSkeleton" class="editor editor--loading">
  <div class="editor__inner">
    <div style="padding-top:2.4rem">
      <div class="skeleton" style="height:10px;width:180px;margin-bottom:1.6rem"></div>
      <div class="skeleton" style="height:42px;width:62%;margin-bottom:.8rem"></div>
      <div class="skeleton" style="height:14px;width:240px;margin-bottom:2.4rem"></div>
      <div class="skeleton" style="height:16px;width:90%;margin-bottom:.7rem"></div>
      <div class="skeleton" style="height:16px;width:78%;margin-bottom:.7rem"></div>
      <div class="skeleton" style="height:16px;width:84%;margin-bottom:2rem"></div>
      <div class="skeleton" style="height:15px;width:40%;margin-bottom:.7rem"></div>
      <div class="skeleton" style="height:15px;width:60%;margin-bottom:.7rem"></div>
    </div>
  </div>
</div>

<div v-else-if="missing" class="editor-missing">
  <div class="empty-state" style="height:100%;min-height:60vh">
    <img src="/assets/illustrations/not-found.svg" alt="">
    <h2>{{ t('editor.missingTitle') }}</h2>
    <p>{{ session.error || t('editor.missingBody') }}</p>
    <button class="btn" type="button" @click="goHome">
      <AppIcon name="arrow-left" :size="13" /> {{ t('editor.back') }}
    </button>
  </div>
</div>
`,
};
