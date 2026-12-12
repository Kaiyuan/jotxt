import { t } from "./i18n.js";

export const SLASH_COMMANDS = [
  {
    type: "text",
    nameKey: "blocks.text",
    descKey: "blocks.textDesc",
    icon: "text",
    sectionKey: "blocks.section.basic",
    aliases: "paragraph p plain text 文本 文字 正文 텍스트 テキスト",
    key: "/text",
  },
  {
    type: "heading1",
    nameKey: "blocks.h1",
    descKey: "blocks.h1Desc",
    icon: "heading-1",
    sectionKey: "blocks.section.basic",
    aliases: "h1 title big heading 标题 標題 見出し 제목",
    key: "/h1",
  },
  {
    type: "heading2",
    nameKey: "blocks.h2",
    descKey: "blocks.h2Desc",
    icon: "heading-2",
    sectionKey: "blocks.section.basic",
    aliases: "h2 subtitle heading 标题 標題 見出し 제목",
    key: "/h2",
  },
  {
    type: "heading3",
    nameKey: "blocks.h3",
    descKey: "blocks.h3Desc",
    icon: "heading-3",
    sectionKey: "blocks.section.basic",
    aliases: "h3 heading 标题 標題 見出し 제목",
    key: "/h3",
  },
  {
    type: "todo",
    nameKey: "blocks.todo",
    descKey: "blocks.todoDesc",
    icon: "todo",
    sectionKey: "blocks.section.basic",
    aliases: "checkbox task check todo 待办 待辦 任务 任務 チェック 할일",
    key: "/todo",
  },
  {
    type: "bullet",
    nameKey: "blocks.bullet",
    descKey: "blocks.bulletDesc",
    icon: "list",
    sectionKey: "blocks.section.basic",
    aliases: "ul bullet point list 无序 無序 项目 項目 箇条書き 글머리",
    key: "/bullet",
  },
  {
    type: "numbered",
    nameKey: "blocks.numbered",
    descKey: "blocks.numberedDesc",
    icon: "list-ordered",
    sectionKey: "blocks.section.basic",
    aliases: "ol number ordered list 有序 编号 編號 番号 번호",
    key: "/number",
  },
  {
    type: "quote",
    nameKey: "blocks.quote",
    descKey: "blocks.quoteDesc",
    icon: "quote",
    sectionKey: "blocks.section.basic",
    aliases: "blockquote citation quote 引用 引用 見出し 인용",
    key: "/quote",
  },
  {
    type: "callout",
    nameKey: "blocks.callout",
    descKey: "blocks.calloutDesc",
    icon: "message-square",
    sectionKey: "blocks.section.advanced",
    aliases: "note info highlight callout 提示 标注 標註 コールアウト 콜아웃",
    key: "/callout",
  },
  {
    type: "code",
    nameKey: "blocks.code",
    descKey: "blocks.codeDesc",
    icon: "code",
    sectionKey: "blocks.section.advanced",
    aliases: "snippet pre monospace code 代码 程式碼 コード 코드",
    key: "/code",
  },
  {
    type: "divider",
    nameKey: "blocks.divider",
    descKey: "blocks.dividerDesc",
    icon: "minus",
    sectionKey: "blocks.section.advanced",
    aliases: "line hr horizontal rule divider 分割线 分隔線 区切り 구분선",
    key: "/divider",
  },
  {
    type: "table",
    nameKey: "blocks.table",
    descKey: "blocks.tableDesc",
    icon: "table",
    sectionKey: "blocks.section.advanced",
    aliases: "table grid 表格 表格 表 테이블 テーブル",
    key: "/table",
  },
];

export const MARKDOWN_PREFIXES = {
  "#": "heading1",
  "##": "heading2",
  "###": "heading3",
  "-": "bullet",
  "*": "bullet",
  "1.": "numbered",
  "[]": "todo",
  "[ ]": "todo",
  ">": "quote",
  "```": "code",
};

export function filterCommands(query) {
  const q = (query || "").trim().toLowerCase();
  const localized = SLASH_COMMANDS.map((cmd) => ({
    ...cmd,
    name: t(cmd.nameKey),
    desc: t(cmd.descKey),
    section: t(cmd.sectionKey),
  }));
  if (!q) return localized;
  return localized.filter((cmd) => {
    const haystack = `${cmd.name} ${cmd.desc} ${cmd.aliases} ${cmd.type} ${cmd.key}`.toLowerCase();
    return haystack.includes(q);
  });
}

export const BLOCK_LABEL_KEYS = {
  text: "blocks.text",
  heading1: "blocks.h1",
  heading2: "blocks.h2",
  heading3: "blocks.h3",
  todo: "blocks.todo",
  bullet: "blocks.bullet",
  numbered: "blocks.numbered",
  quote: "blocks.quote",
  callout: "blocks.callout",
  code: "blocks.code",
  divider: "blocks.divider",
  table: "blocks.table",
  webclip: "clip.badge",
};

export const BLOCK_ICONS = {
  text: "text",
  heading1: "heading-1",
  heading2: "heading-2",
  heading3: "heading-3",
  todo: "todo",
  bullet: "list",
  numbered: "list-ordered",
  quote: "quote",
  callout: "message-square",
  code: "code",
  divider: "minus",
  table: "table",
  webclip: "link",
};

export function placeholderFor(type, index) {
  switch (type) {
    case "heading1":
      return t("blocks.h1");
    case "heading2":
      return t("blocks.h2");
    case "heading3":
      return t("blocks.h3");
    case "todo":
      return t("blocks.todo");
    case "bullet":
    case "numbered":
      return t("blocks.listItem");
    case "quote":
      return t("blocks.quote");
    case "callout":
      return t("blocks.calloutPlaceholder");
    case "code":
      return t("blocks.codePlaceholder");
    default:
      return index === 0 ? t("blocks.emptyFirst") : t("blocks.empty");
  }
}

export const EMOJI_CHOICES = [
  "📅", "📖", "💡", "◈", "🗒", "📚", "◇", "◻", "🌱", "☕", "✳", "⚡",
  "🎯", "🧭", "🪶", "📝", "🗂", "🔖", "🧩", "🌙", "🌤", "🔥", "💭", "🫧",
  "📌", "🗺", "🧠", "🛠", "🎧", "🏡", "✈️", "🎨",
];
