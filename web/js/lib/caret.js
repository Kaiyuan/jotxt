export function selectionInside(el) {
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0) return false;
  const range = sel.getRangeAt(0);
  return el.contains(range.startContainer) && el.contains(range.endContainer);
}

export function getCaretOffset(el) {
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0 || !selectionInside(el)) return 0;
  const range = sel.getRangeAt(0).cloneRange();
  const pre = document.createRange();
  pre.selectNodeContents(el);
  pre.setEnd(range.startContainer, range.startOffset);
  return pre.toString().length;
}

export function hasSelection(el) {
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0) return false;
  return !sel.isCollapsed && selectionInside(el);
}

export function setCaret(el, position = "end") {
  if (!el) return;
  el.focus({ preventScroll: true });
  const sel = window.getSelection();
  if (!sel) return;
  const range = document.createRange();
  range.selectNodeContents(el);
  if (position === "start") {
    range.collapse(true);
  } else if (position === "end") {
    range.collapse(false);
  } else {
    const text = el.textContent || "";
    const offset = Math.max(0, Math.min(Number(position) || 0, text.length));
    const node = el.firstChild;
    if (node && node.nodeType === Node.TEXT_NODE) {
      range.setStart(node, offset);
      range.collapse(true);
    } else {
      range.collapse(false);
    }
  }
  sel.removeAllRanges();
  sel.addRange(range);
}

export function splitAtCaret(el) {
  const offset = getCaretOffset(el);
  const text = el.textContent || "";
  return {
    before: text.slice(0, offset),
    after: text.slice(offset),
    offset,
  };
}

export function insertTextAtCaret(text) {
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0) return false;
  const range = sel.getRangeAt(0);
  range.deleteContents();
  const node = document.createTextNode(text);
  range.insertNode(node);
  range.setStartAfter(node);
  range.collapse(true);
  sel.removeAllRanges();
  sel.addRange(range);
  return true;
}

export function selectAll(el) {
  const range = document.createRange();
  range.selectNodeContents(el);
  const sel = window.getSelection();
  sel.removeAllRanges();
  sel.addRange(range);
}

export function isAtStart(el) {
  return getCaretOffset(el) === 0 && !hasSelection(el);
}

export function isAtEnd(el) {
  return getCaretOffset(el) === (el.textContent || "").length && !hasSelection(el);
}
