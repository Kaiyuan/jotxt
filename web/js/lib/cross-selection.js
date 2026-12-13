// Mouse-drag selection that can span multiple note blocks.
//
// The editor keeps one contenteditable per block so block types, placeholders,
// and inline Markdown stay independent. Native selection cannot cross those
// roots, so this module layers a cross-block selection on top: drag beyond the
// starting block, highlight the selected ranges, and support copy, cut, delete,
// paste, and typing replacement through callbacks into the store.

function surfaceFor(row) {
  return (
    row?.querySelector?.(".block-input") ||
    row?.querySelector?.(".media-caption:not(.webclip-caption)") ||
    null
  );
}

function blockRows(root) {
  return Array.from(root.querySelectorAll(":scope > .block-row"));
}

function textRange(surface, start, end) {
  const range = document.createRange();
  const walker = document.createTreeWalker(surface, NodeFilter.SHOW_TEXT);
  let remaining = start;
  let node = walker.nextNode();
  let started = false;
  while (node) {
    const length = node.nodeValue.length;
    if (!started && remaining <= length) {
      range.setStart(node, remaining);
      started = true;
    }
    if (started && end <= length) {
      range.setEnd(node, end);
      return range;
    }
    if (started) end -= length;
    remaining -= length;
    node = walker.nextNode();
  }
  if (!started) {
    range.selectNodeContents(surface);
    range.collapse(false);
  } else {
    range.selectNodeContents(surface);
    range.collapse(false);
  }
  return range;
}

function offsetAt(surface, node, offset) {
  const range = document.createRange();
  range.selectNodeContents(surface);
  try {
    range.setEnd(node, offset);
  } catch (err) {
    return surface.textContent.length;
  }
  return range.toString().length;
}

function caretRangeFromPoint(x, y) {
  if (document.caretRangeFromPoint) return document.caretRangeFromPoint(x, y);
  if (document.caretPositionFromPoint) {
    const pos = document.caretPositionFromPoint(x, y);
    if (!pos) return null;
    const range = document.createRange();
    range.setStart(pos.offsetNode, pos.offset);
    range.collapse(true);
    return range;
  }
  return null;
}

function pointInfo(root, x, y) {
  const caret = caretRangeFromPoint(x, y);
  if (!caret) return null;
  let node = caret.startContainer;
  if (node.nodeType === Node.TEXT_NODE) node = node.parentElement;
  const row = node?.closest?.(".block-row");
  if (!row || !root.contains(row)) return null;
  const rows = blockRows(root);
  const index = rows.indexOf(row);
  if (index < 0) return null;
  const surface = surfaceFor(row);
  if (!surface) return { index, row, surface: null, offset: 0 };
  return { index, row, surface, offset: offsetAt(surface, caret.startContainer, caret.startOffset) };
}

function selectionDirection(a, b) {
  return a.index < b.index || (a.index === b.index && a.offset <= b.offset);
}

export function createCrossSelection({ root, getBlocks, onReplace, onClear }) {
  let dragging = false;
  let start = null;
  let end = null;
  let active = false;
  let layer = null;
  let raf = 0;

  function ensureLayer() {
    if (layer) return layer;
    layer = document.createElement("div");
    layer.className = "cross-selection-layer";
    layer.setAttribute("aria-hidden", "true");
    document.body.appendChild(layer);
    return layer;
  }

  function ordered() {
    if (!start || !end) return null;
    return selectionDirection(start, end) ? [start, end] : [end, start];
  }

  function selectedText() {
    const range = ordered();
    if (!range) return "";
    const [first, last] = range;
    const blocks = getBlocks();
    const parts = [];
    for (let i = first.index; i <= last.index; i += 1) {
      const row = blockRows(root)[i];
      const surface = surfaceFor(row);
      if (surface) {
        const from = i === first.index ? first.offset : 0;
        const to = i === last.index ? last.offset : surface.textContent.length;
        parts.push(textRange(surface, Math.min(from, surface.textContent.length), Math.min(to, surface.textContent.length)).toString());
      } else if (blocks[i]?.text) {
        parts.push(blocks[i].text);
      }
    }
    return parts.filter((part) => part !== "").join("\n\n");
  }

  function beforeText(first) {
    if (!first?.surface) return "";
    return textRange(first.surface, 0, Math.min(first.offset, first.surface.textContent.length)).toString();
  }

  function afterText(last) {
    if (!last?.surface) return "";
    const length = last.surface.textContent.length;
    return textRange(last.surface, Math.min(last.offset, length), length).toString();
  }

  function render() {
    if (raf) return;
    raf = requestAnimationFrame(() => {
      raf = 0;
      const range = ordered();
      if (!active || !range) {
        if (layer) layer.textContent = "";
        return;
      }
      const [first, last] = range;
      const target = ensureLayer();
      target.textContent = "";
      for (let i = first.index; i <= last.index; i += 1) {
        const row = blockRows(root)[i];
        if (!row) continue;
        const surface = surfaceFor(row);
        if (!surface) {
          const content = row.querySelector(".block-content") || row;
          const rect = content.getBoundingClientRect();
          addRect(target, rect);
          continue;
        }
        const from = i === first.index ? first.offset : 0;
        const to = i === last.index ? last.offset : surface.textContent.length;
        const text = textRange(surface, Math.min(from, surface.textContent.length), Math.min(to, surface.textContent.length));
        for (const rect of text.getClientRects()) addRect(target, rect);
      }
    });
  }

  function addRect(target, rect) {
    if (rect.width <= 0 || rect.height <= 0) return;
    const el = document.createElement("div");
    el.className = "cross-selection-rect";
    el.style.left = `${rect.left}px`;
    el.style.top = `${rect.top}px`;
    el.style.width = `${rect.width}px`;
    el.style.height = `${rect.height}px`;
    target.appendChild(el);
  }

  function clear({ notify = true } = {}) {
    const was = active;
    active = false;
    dragging = false;
    start = null;
    end = null;
    if (layer) layer.textContent = "";
    if (was && notify) onClear?.();
  }

  function activate() {
    if (active) return;
    active = true;
    onClear?.();
    ensureLayer();
    window.getSelection()?.removeAllRanges();
  }

  function replaceSelection(inserted) {
    const range = ordered();
    if (!range) return;
    const [first, last] = range;
    const blocks = getBlocks();
    const startBlock = blocks[first.index];
    const endBlock = blocks[last.index];
    if (!startBlock || !endBlock) {
      clear();
      return;
    }
    const before = beforeText(first);
    const after = afterText(last);
    clear();
    onReplace?.({
      startIndex: first.index,
      endIndex: last.index,
      startType: startBlock.type,
      endType: endBlock.type,
      before,
      after,
      inserted,
    });
  }

  function isEditableTarget(target) {
    return Boolean(target?.closest?.(".block-input, .media-caption:not(.webclip-caption)"));
  }

  function onPointerDown(event) {
    if (event.button !== 0 || event.pointerType === "touch") return;
    if (active) {
      clear();
      return;
    }
    if (!isEditableTarget(event.target)) return;
    const info = pointInfo(root, event.clientX, event.clientY);
    if (!info) return;
    dragging = true;
    start = info;
    end = null;
  }

  function onPointerMove(event) {
    if (!dragging || !start || !(event.buttons & 1)) return;
    const info = pointInfo(root, event.clientX, event.clientY);
    if (!info) return;
    if (!active && info.index !== start.index) activate();
    if (!active) return;
    end = info;
    window.getSelection()?.removeAllRanges();
    render();
    event.preventDefault();
  }

  function onPointerUp() {
    dragging = false;
    if (active && start) {
      if (!end) end = start;
      render();
    } else {
      start = null;
      end = null;
    }
  }

  function onDocumentPointerDown(event) {
    if (active && !root.contains(event.target)) clear();
  }

  function onSelectStart(event) {
    if (active) event.preventDefault();
  }

  function onCopy(event) {
    if (!active) return;
    event.preventDefault();
    const text = selectedText();
    event.clipboardData?.setData("text/plain", text);
  }

  function onCut(event) {
    if (!active) return;
    event.preventDefault();
    const text = selectedText();
    event.clipboardData?.setData("text/plain", text);
    replaceSelection("");
  }

  function onPaste(event) {
    if (!active) return;
    event.preventDefault();
    event.stopPropagation();
    replaceSelection(event.clipboardData?.getData("text/plain") || "");
  }

  function onKeyDown(event) {
    if (!active) return;
    if (event.key === "Escape") {
      event.preventDefault();
      clear();
      return;
    }
    if ((event.metaKey || event.ctrlKey) && !event.altKey) {
      if (event.key.toLowerCase() === "c" || event.key.toLowerCase() === "x") return;
      if (event.key.toLowerCase() === "a") {
        event.preventDefault();
        return;
      }
    }
    if (event.key === "Backspace" || event.key === "Delete") {
      event.preventDefault();
      event.stopPropagation();
      replaceSelection("");
      return;
    }
    if (event.key === "Enter") {
      event.preventDefault();
      event.stopPropagation();
      replaceSelection("\n");
      return;
    }
    if (!event.metaKey && !event.ctrlKey && !event.altKey && event.key.length === 1) {
      event.preventDefault();
      event.stopPropagation();
      replaceSelection(event.key);
    }
  }

  function onScrollOrResize() {
    if (active) render();
  }

  function onSelectionChange() {
    if (!active) return;
    const selection = window.getSelection();
    if (selection && selection.rangeCount > 0 && !selection.isCollapsed) {
      // An external selection (for example keyboard selection) replaces the
      // custom one so the user can keep using native editing.
      const anchor = selection.anchorNode;
      const focus = selection.focusNode;
      if (anchor && focus) clear();
    }
  }

  root.addEventListener("pointerdown", onPointerDown, true);
  document.addEventListener("pointermove", onPointerMove, true);
  document.addEventListener("pointerup", onPointerUp, true);
  document.addEventListener("pointerdown", onDocumentPointerDown, true);
  document.addEventListener("selectstart", onSelectStart, true);
  document.addEventListener("copy", onCopy, true);
  document.addEventListener("cut", onCut, true);
  document.addEventListener("paste", onPaste, true);
  document.addEventListener("keydown", onKeyDown, true);
  document.addEventListener("selectionchange", onSelectionChange);
  window.addEventListener("scroll", onScrollOrResize, true);
  window.addEventListener("resize", onScrollOrResize);

  return {
    clear,
    isActive: () => active,
    selectedText,
    destroy() {
      root.removeEventListener("pointerdown", onPointerDown, true);
      document.removeEventListener("pointermove", onPointerMove, true);
      document.removeEventListener("pointerup", onPointerUp, true);
      document.removeEventListener("pointerdown", onDocumentPointerDown, true);
      document.removeEventListener("selectstart", onSelectStart, true);
      document.removeEventListener("copy", onCopy, true);
      document.removeEventListener("cut", onCut, true);
      document.removeEventListener("paste", onPaste, true);
      document.removeEventListener("keydown", onKeyDown, true);
      document.removeEventListener("selectionchange", onSelectionChange);
      window.removeEventListener("scroll", onScrollOrResize, true);
      window.removeEventListener("resize", onScrollOrResize);
      clear({ notify: false });
      layer?.remove();
      layer = null;
    },
  };
}
