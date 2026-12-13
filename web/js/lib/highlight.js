// Lightweight, dependency-free syntax highlighting for code blocks.
//
// The highlighter never executes user code and escapes every source character
// before inserting span markup. Each language gets its own rule set so keywords,
// strings, comments, markup, and data literals are coloured differently instead
// of applying one generic palette to everything.

export const CODE_LANGUAGES = [
  { id: "text", label: "Plain text" },
  { id: "javascript", label: "JavaScript" },
  { id: "typescript", label: "TypeScript" },
  { id: "python", label: "Python" },
  { id: "go", label: "Go" },
  { id: "java", label: "Java" },
  { id: "c", label: "C" },
  { id: "cpp", label: "C++" },
  { id: "csharp", label: "C#" },
  { id: "json", label: "JSON" },
  { id: "yaml", label: "YAML" },
  { id: "html", label: "HTML" },
  { id: "css", label: "CSS" },
  { id: "sql", label: "SQL" },
  { id: "bash", label: "Shell" },
  { id: "markdown", label: "Markdown" },
];

const ALIASES = {
  js: "javascript",
  jsx: "javascript",
  mjs: "javascript",
  cjs: "javascript",
  ts: "typescript",
  tsx: "typescript",
  py: "python",
  python3: "python",
  golang: "go",
  sh: "bash",
  shell: "bash",
  zsh: "bash",
  console: "bash",
  yml: "yaml",
  md: "markdown",
  mdown: "markdown",
  htm: "html",
  xml: "html",
  svg: "html",
  "c++": "cpp",
  cc: "cpp",
  hpp: "cpp",
  cs: "csharp",
  "c#": "csharp",
};

const MAX_HIGHLIGHT = 30000;

function escapeHTML(value) {
  return String(value).replace(/[&<>]/g, (ch) => (ch === "&" ? "&amp;" : ch === "<" ? "&lt;" : "&gt;"));
}

function span(kind, value) {
  return `<span class="tok-${kind}">${escapeHTML(value)}</span>`;
}

function rule(source, kind, flags = "y") {
  return { re: new RegExp(source, flags), kind };
}

function scan(source, rules) {
  let out = "";
  let plain = "";
  let index = 0;
  const flush = () => {
    if (!plain) return;
    out += escapeHTML(plain);
    plain = "";
  };
  while (index < source.length) {
    let matched = false;
    for (const item of rules) {
      item.re.lastIndex = index;
      const match = item.re.exec(source);
      if (!match || !match[0] || match.index !== index) continue;
      flush();
      out += span(item.kind, match[0]);
      index += match[0].length;
      matched = true;
      break;
    }
    if (!matched) {
      plain += source[index];
      index += 1;
    }
  }
  flush();
  return out;
}

function keywordRule(words, flags = "y") {
  return rule(`\\b(?:${words.join("|")})\\b`, "key", flags);
}

function cFamily({ keywords, types = [], literal = "true|false|null" }) {
  const rules = [
    rule("//[^\\n]*", "com"),
    rule("/\\*[\\s\\S]*?\\*/", "com"),
    rule("`(?:\\\\[\\s\\S]|[^\\\\`])*`", "str"),
    rule("\"(?:\\\\[\\s\\S]|[^\\\\\"\\n])*\"", "str"),
    rule("'(?:\\\\[\\s\\S]|[^\\\\'\\n])*'", "str"),
    keywordRule(keywords),
  ];
  if (types.length) rules.push(keywordRule(types, "y"));
  rules.push(
    rule(`\\b(?:${literal})\\b`, "bool"),
    rule("\\b(?:0[xX][\\da-fA-F]+|0[bB][01]+|0[oO][0-7]+|\\d+(?:\\.\\d+)?(?:[eE][+-]?\\d+)?)n?\\b", "num"),
    rule("[A-Za-z_$][\\w$]*(?=\\s*\\()", "fn"),
    rule("[A-Z][\\w$]*", "type"),
    rule("@[A-Za-z_][\\w.]*", "meta"),
    rule("[+\\-*/%=<>!&|^~?:]+", "op"),
    rule("[{}\\[\\]();,.]", "punc")
  );
  return rules;
}

const PYTHON_RULES = [
  rule("#[^\\n]*", "com"),
  rule("(?:[rRbBuUfF]{0,2})(?:\"\"\"[\\s\\S]*?\"\"\"|'''[\\s\\S]*?''')", "str"),
  rule("(?:[rRbBuUfF]{0,2})(?:\"(?:\\\\[\\s\\S]|[^\\\\\"\\n])*\"|'(?:\\\\[\\s\\S]|[^\\\\'\\n])*')", "str"),
  keywordRule([
    "def", "class", "return", "if", "elif", "else", "for", "while", "break", "continue",
    "import", "from", "as", "pass", "with", "try", "except", "finally", "raise", "lambda",
    "yield", "global", "nonlocal", "assert", "del", "in", "is", "not", "and", "or",
    "async", "await", "match", "case", "self", "cls",
  ]),
  rule("\\b(?:None|True|False)\\b", "bool"),
  rule("\\b(?:0[xX][\\da-fA-F]+|0[bB][01]+|0[oO][0-7]+|\\d+(?:\\.\\d+)?(?:[eE][+-]?\\d+)?j?)\\b", "num"),
  rule("[A-Za-z_][\\w]*(?=\\s*\\()", "fn"),
  rule("[A-Z][\\w]*", "type"),
  rule("@[A-Za-z_][\\w.]*", "meta"),
  rule("[+\\-*/%=<>!&|^~:]+", "op"),
  rule("[{}\\[\\]();,.]", "punc"),
];

const JSON_RULES = [
  rule("\"(?:\\\\[\\s\\S]|[^\\\\\"])*\"(?=\\s*:)", "key"),
  rule("\"(?:\\\\[\\s\\S]|[^\\\\\"])*\"", "str"),
  rule("\\b(?:true|false|null)\\b", "bool"),
  rule("-?\\b\\d+(?:\\.\\d+)?(?:[eE][+-]?\\d+)?\\b", "num"),
  rule("[{}\\[\\],:]", "punc"),
];

const HTML_RULES = [
  rule("<!--[\\s\\S]*?-->", "com"),
  rule("<!DOCTYPE[^>]*>", "meta", "iy"),
  rule("<\\/?[A-Za-z][\\w:-]*", "tag"),
  rule("[A-Za-z_:][\\w:.-]*(?=\\s*=)", "attr"),
  rule("\"[^\"]*\"|'[^']*'", "str"),
  rule("&[#\\w]+;", "num"),
  rule("\\b(?:true|false|null)\\b", "bool", "iy"),
  rule("[<>/=]", "punc"),
];

const CSS_RULES = [
  rule("/\\*[\\s\\S]*?\\*/", "com"),
  rule("\"(?:\\\\.|[^\"\\\\])*\"|'(?:\\\\.|[^'\\\\])*'", "str"),
  rule("@[\\w-]+", "meta"),
  rule("--[\\w-]+", "var"),
  rule("#[\\da-fA-F]{3,8}\\b", "num"),
  rule("[A-Za-z-]+(?=\\s*:)", "key"),
  rule("[A-Za-z-]+(?=\\s*\\()", "fn"),
  rule("!important\\b", "bool"),
  rule("\\b\\d+(?:\\.\\d+)?(?:px|rem|em|%|vh|vw|vmin|vmax|s|ms|deg|fr|ch|ex)?\\b", "num"),
  rule("[.#][\\w-]+", "type"),
  rule("[{}:;,>+~]", "punc"),
];

const SQL_RULES = [
  rule("--[^\\n]*|/\\*[\\s\\S]*?\\*/", "com"),
  rule("'(?:''|[^'])*'", "str"),
  rule("\"(?:\"\"|[^\"])*\"", "str"),
  keywordRule(
    [
      "select", "from", "where", "insert", "into", "values", "update", "set", "delete",
      "create", "table", "alter", "drop", "index", "view", "database", "join", "left",
      "right", "inner", "outer", "full", "cross", "on", "group", "by", "order", "having",
      "limit", "offset", "union", "all", "distinct", "as", "and", "or", "not", "in",
      "like", "between", "is", "case", "when", "then", "else", "end", "primary", "key",
      "foreign", "references", "default", "unique", "check", "constraint", "auto_increment",
      "asc", "desc", "exists", "if", "begin", "commit", "rollback", "transaction",
    ],
    "iy"
  ),
  rule("\\b(?:true|false|null)\\b", "bool", "iy"),
  rule("\\b\\d+(?:\\.\\d+)?\\b", "num"),
  rule("[A-Za-z_][\\w$]*(?=\\s*\\()", "fn"),
  rule("[=<>!+*/%|&^~-]+", "op"),
  rule("[;,()\\[\\].]", "punc"),
];

const BASH_RULES = [
  rule("#[^\\n]*", "com"),
  rule("'(?:[^'\\\\]|\\\\.)*'", "str"),
  rule("\"(?:[^\"\\\\]|\\\\.)*\"", "str"),
  keywordRule([
    "if", "then", "else", "elif", "fi", "for", "while", "until", "do", "done", "case",
    "esac", "function", "in", "select", "return", "local", "export", "readonly", "declare",
    "unset", "shift", "source", "alias", "true", "false",
  ]),
  rule("\\$\\{[^}]*\\}|\\$[A-Za-z_][\\w]*|\\$[0-9@#?*!$-]", "var"),
  rule("--?[A-Za-z][\\w-]*", "attr"),
  rule("\\b\\d+\\b", "num"),
  rule("[|&;<>()\\[\\]{}]", "punc"),
];

const YAML_RULES = [
  rule("#[^\\n]*", "com"),
  rule("\"(?:\\\\.|[^\"\\\\])*\"|'(?:[^'\\\\]|\\\\.)*'", "str"),
  rule("^(?:\\s*-\\s)", "punc", "my"),
  rule("[A-Za-z_][\\w.-]*(?=\\s*:)", "key"),
  rule("\\b(?:true|false|null|yes|no|on|off)\\b", "bool", "iy"),
  rule("\\b\\d+(?:\\.\\d+)?\\b", "num"),
  rule("[&*][A-Za-z_][\\w.-]*", "meta"),
  rule("!![\\w:]+|[|>][-+]?", "meta"),
  rule("[:\\[\\]{},]", "punc"),
];

const RULES = {
  javascript: cFamily({
    keywords: [
      "const", "let", "var", "function", "return", "if", "else", "for", "while", "do",
      "switch", "case", "default", "break", "continue", "new", "class", "extends", "super",
      "import", "export", "from", "as", "async", "await", "try", "catch", "finally",
      "throw", "typeof", "instanceof", "in", "of", "delete", "void", "yield", "static",
      "get", "set", "this",
    ],
    types: ["Array", "Object", "String", "Number", "Boolean", "Promise", "Map", "Set", "Date", "RegExp", "Error", "JSON", "Math", "console"],
    literal: "true|false|null|undefined",
  }),
  typescript: cFamily({
    keywords: [
      "const", "let", "var", "function", "return", "if", "else", "for", "while", "do",
      "switch", "case", "default", "break", "continue", "new", "class", "extends", "super",
      "import", "export", "from", "as", "async", "await", "try", "catch", "finally",
      "throw", "typeof", "instanceof", "in", "of", "delete", "void", "yield", "static",
      "get", "set", "this", "interface", "type", "enum", "implements", "namespace",
      "declare", "readonly", "public", "private", "protected", "abstract", "satisfies",
      "keyof", "infer", "is", "override", "module",
    ],
    types: [
      "any", "unknown", "never", "string", "number", "boolean", "object", "symbol", "bigint",
      "Array", "Object", "String", "Number", "Boolean", "Promise", "Map", "Set", "Date",
      "RegExp", "Error", "JSON", "Math", "console", "Record", "Partial", "Pick", "Omit",
    ],
    literal: "true|false|null|undefined",
  }),
  python: PYTHON_RULES,
  go: cFamily({
    keywords: [
      "package", "import", "func", "var", "const", "type", "struct", "interface", "map",
      "chan", "go", "defer", "return", "if", "else", "for", "range", "switch", "case",
      "default", "break", "continue", "fallthrough", "select", "goto",
    ],
    types: [
      "string", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16",
      "uint32", "uint64", "uintptr", "byte", "rune", "float32", "float64", "complex64",
      "complex128", "bool", "error", "any",
    ],
    literal: "true|false|nil|iota",
  }),
  java: cFamily({
    keywords: [
      "public", "private", "protected", "class", "interface", "enum", "extends", "implements",
      "import", "package", "static", "final", "void", "new", "return", "if", "else", "for",
      "while", "do", "switch", "case", "default", "break", "continue", "try", "catch",
      "finally", "throw", "throws", "this", "super", "instanceof", "synchronized",
      "volatile", "transient", "native", "abstract", "record", "sealed", "permits",
    ],
    types: ["String", "Integer", "Long", "Double", "Float", "Boolean", "Character", "Object", "List", "Map", "Set", "Optional", "Stream"],
    literal: "true|false|null",
  }),
  c: cFamily({
    keywords: [
      "auto", "break", "case", "char", "const", "continue", "default", "do", "double",
      "else", "enum", "extern", "float", "for", "goto", "if", "inline", "int", "long",
      "register", "restrict", "return", "short", "signed", "sizeof", "static", "struct",
      "switch", "typedef", "union", "unsigned", "void", "volatile", "while",
    ],
    types: ["size_t", "ssize_t", "int8_t", "int16_t", "int32_t", "int64_t", "uint8_t", "uint16_t", "uint32_t", "uint64_t", "FILE"],
    literal: "NULL|true|false",
  }),
  cpp: cFamily({
    keywords: [
      "auto", "break", "case", "char", "const", "constexpr", "continue", "default", "delete",
      "do", "double", "else", "enum", "explicit", "extern", "float", "for", "friend", "goto",
      "if", "inline", "int", "long", "namespace", "new", "operator", "override", "private",
      "protected", "public", "register", "return", "short", "signed", "sizeof", "static",
      "struct", "switch", "template", "this", "throw", "try", "catch", "typedef", "typename",
      "union", "unsigned", "using", "virtual", "void", "volatile", "while",
    ],
    types: ["std", "string", "vector", "map", "set", "unique_ptr", "shared_ptr", "size_t", "int8_t", "int16_t", "int32_t", "int64_t", "uint8_t", "uint16_t", "uint32_t", "uint64_t"],
    literal: "nullptr|true|false|NULL",
  }),
  csharp: cFamily({
    keywords: [
      "using", "namespace", "class", "struct", "interface", "enum", "public", "private",
      "protected", "internal", "static", "readonly", "const", "void", "int", "string",
      "bool", "var", "new", "return", "if", "else", "for", "foreach", "while", "do",
      "switch", "case", "default", "break", "continue", "try", "catch", "finally", "throw",
      "async", "await", "record", "sealed", "virtual", "override", "abstract", "partial",
      "get", "set", "this", "base", "is", "as", "in", "out", "ref", "params",
    ],
    types: ["String", "Int32", "Int64", "Double", "Boolean", "Object", "List", "Dictionary", "IEnumerable", "Task"],
    literal: "true|false|null",
  }),
  json: JSON_RULES,
  yaml: YAML_RULES,
  html: HTML_RULES,
  css: CSS_RULES,
  sql: SQL_RULES,
  bash: BASH_RULES,
};

function highlightMarkdown(source) {
  return source
    .split("\n")
    .map((line) => {
      if (/^```/.test(line)) return span("meta", line);
      if (/^#{1,6}\s/.test(line)) return span("key", line);
      const quote = line.match(/^(\s*>+\s?)(.*)$/);
      if (quote) return span("punc", quote[1]) + inlineMarkdown(quote[2]);
      const list = line.match(/^(\s*(?:[-*+]|\d+\.)\s)(.*)$/);
      if (list) return span("num", list[1]) + inlineMarkdown(list[2]);
      if (/^\s*([-*_])\1{2,}\s*$/.test(line)) return span("punc", line);
      return inlineMarkdown(line);
    })
    .join("\n");
}

const MARKDOWN_INLINE = [
  rule("`[^`\\n]+`", "str"),
  rule("\\*\\*[^*\\n]+\\*\\*", "key"),
  rule("__[^_\\n]+__", "key"),
  rule("!\\[([^\\]\\n]*)\\]\\(([^)\\n]+)\\)", "fn"),
  rule("\\[([^\\]\\n]+)\\]\\(([^)\\n]+)\\)", "fn"),
  rule("\\*[^*\\n]+\\*", "type"),
  rule("_[^_\\n]+_", "type"),
];

function inlineMarkdown(value) {
  return scan(value, MARKDOWN_INLINE);
}

export function normalizeCodeLanguage(value) {
  const key = String(value || "").trim().toLowerCase();
  if (!key) return "text";
  const id = ALIASES[key] || key;
  return id === "text" || id === "markdown" || RULES[id] ? id : "text";
}

export function highlightCode(source, language) {
  const text = String(source ?? "");
  if (!text) return "";
  if (text.length > MAX_HIGHLIGHT) return escapeHTML(text);
  const id = normalizeCodeLanguage(language);
  try {
    if (id === "text") return escapeHTML(text);
    if (id === "markdown") return highlightMarkdown(text);
    return scan(text, RULES[id] || []);
  } catch (err) {
    return escapeHTML(text);
  }
}
