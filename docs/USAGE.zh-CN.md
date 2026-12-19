# JOTXT 使用文档

**在线版本（五种语言）：** <https://kaiyuan.github.io/jotxt/usage.html>

[English](USAGE.md) · **简体中文**

本文介绍 JOTXT 的日常用法：笔记编写与整理、浏览器扩展抓取网页、通过 API 把自己的工具接入 JOTXT，以及在 iPhone / iPad 上用“快捷指令”一键把网页保存到笔记。

![JOTXT 工作区首页](screenshots/usage-workspace.png)

## 目录

- [1. 工作区基础](#1-工作区基础)
- [2. 浏览器扩展（JOTXT Web Clipper）](#2-浏览器扩展jotxt-web-clipper)
- [3. API 密钥与 API 应用](#3-api-密钥与-api-应用)
- [4. iOS 快捷抓取（快捷指令）](#4-ios-快捷抓取快捷指令)
- [5. 键盘快捷键](#5-键盘快捷键)
- [6. 安全、备份与更多文档](#6-安全备份与更多文档)

## 1. 工作区基础

### 首次使用与账号

- 打开你的 JOTXT 地址（例如 `http://localhost:58680` 或 `https://notes.example.com`）。全新安装时，第一位访问者创建管理员账号。
- 管理员开启注册或发出邀请后，其他成员可以在同一登录页登录或注册。
- 主题、配色、界面语言、页面宽度、文字大小、编辑模式、减少动态效果和侧边栏状态都保存在账号的 **Settings** 中，换设备会自动同步。

### 写笔记

点击 **New page**（或 `⌘N` / `Ctrl+N`）选择模板或新建空白笔记。块编辑器支持正文、标题、待办、无序/有序列表、引用、提示框、代码、分割线、图片、视频、网页剪藏和表格。

- 使用块列表上方的格式工具栏可以切换当前块的样式（正文、标题、列表、待办、引用、提示框、代码、表格、分割线），也可以给选中的文字设置粗体、斜体、删除线、行内代码或链接。
- 输入 `/` 打开斜杠菜单；也可以在块首输入 Markdown 快捷语法，例如 `# `、`## `、`- `、`1. `、`[] `、`> ` 和 ```` ``` ````。
- 行内 Markdown 即时生效：`**粗体**`、`*斜体*`、`~~删除线~~`、`` `行内代码` ``、`[链接](https://example.com)`。
- 可在格式工具栏或 **Settings → Appearance** 中切换 **富文本** 与 **纯文本** 模式。纯文本模式直接显示并编辑 Markdown 源文本，不渲染行内格式，也不自动转换；工具栏和快捷键会插入 Markdown 标记。所选模式会保存到账号并同步。
- 代码块提供 **可编辑的语言选择器**：既可以选预设语言，也可以输入任意自定义语言名。预设语言会实时语法高亮，未知语言会保留名称并按纯文本显示。
- 拖动块左侧的把手可以调整顺序；跨块选择文字后可以复制、剪切、删除或直接输入替换。
- 粘贴 Markdown 文档或完整 HTML 文章时，JOTXT 会自动拆分为标题、段落、列表、引用、代码、表格和媒体等原生块。

![JOTXT 编辑器：标签、封面、代码块与待办](screenshots/usage-editor.png)

### 标签、文件夹、搜索与回收站

- 在笔记标题下方添加标签；标签会汇总到首页和公开主页的筛选中。
- 文件夹显示在侧边栏。点击文件夹按钮新建，在菜单中重命名或删除，把笔记拖到文件夹上即可归档。单击展开/收起，双击打开文件夹视图。
- 侧边栏顶部或 `⌘K` / `Ctrl+K` 打开命令面板并搜索，范围包括笔记标题和块正文。
- 移到回收站不会删除笔记使用的文件；可从 **Trash** 恢复，或清空回收站永久删除。清空时会自动清理不再被任何笔记引用的文件。

### 文件与附件

侧边栏的 **Files** 是账号存储管理器，可在缩略图 **Grid** 与 **List** 两种视图间切换，选择会按浏览器记住。每个文件都会显示被哪些笔记使用；没有任何笔记使用的文件会标记为 **Unused**，可在确认后一键删除。

- 点击编辑器工具栏的 **Insert file**，可从账号已有文件中选择，也可以从本机上传文件（支持多选或拖到上传区域，每个文件最大 32 MB）。图片和视频会插入为媒体块，其他文件会插入为 Markdown 链接。
- 每篇笔记底部会显示 **Attachments** 附件列表。点击卡片可快速预览图片、视频、音频、PDF 和文本文件；HTML、SVG 以及其他可执行或二进制文件只提供下载，不会在页面中运行。
- 永久删除笔记时可选择同时删除仅被该笔记使用的文件；共享文件始终保留。
- 移到回收站不会删除文件。

![文件视图：缩略图网格与未使用标记](screenshots/usage-files.png)

### 统计

侧边栏的 **Statistics** 页面用安静的方式展示工作区概况：笔记数、字数、块数、连续写作天数、字数柱状图、标签分布、带每日议程的月历，以及十六周活跃度热力图。点击日历中的某一天可以查看并打开当天更新的笔记。

![统计页面：指标、图表、月历与热力图](screenshots/usage-stats.png)

### 公开笔记、模板、AI 与导入导出

- **公开笔记**：打开页面菜单（⋯）选择 **Make public**，笔记会发布到 `/u/{username}/{slug}`，并出现在 `/u/{username}` 公开主页。公开页面会跟随访客的浅色/深色偏好，并提供五种界面语言。
- **模板**：在 **Templates** 中浏览内置模板和私人模板。可在页面菜单把任意笔记转为模板，也可以导出/导入可移植的 JSON 模板文件。
- **AI**：在 **Settings → AI** 中选择服务商预设或任意 OpenAI 兼容接口，填入密钥并保存。编辑器工具栏的 **AI assist** 可以总结、润色或续写当前笔记。
- **导入导出**：**Settings → Account** 可将全部笔记导出为 Markdown ZIP、`attachments/` 附件目录和 `jotxt.notes` 清单；在另一台 JOTXT 导入后能无损恢复块、封面、文件夹、标签和图标。也支持导入其他笔记软件的 Markdown ZIP 或单个 Markdown 文件。
- **安装为应用**：JOTXT 是可安装的 PWA。在 iOS 或 Android 浏览器中选择“添加到主屏幕”即可获得独立应用体验；移动端深色模式使用纯黑 OLED 配色。

## 2. 浏览器扩展（JOTXT Web Clipper）

JOTXT Web Clipper 是面向 Chrome、Edge（以及同类 Chromium 浏览器）和 Firefox 的 Manifest V3 扩展，可以把正在阅读的网页或选中的一段文字保存为 JOTXT 原生笔记块。

### 安装

推荐直接从浏览器扩展商店安装：

1. Chrome / Edge：打开 [Chrome 扩展商店中的 JOTXT Web Clipper](https://chromewebstore.google.com/detail/jotxt-web-clipper/fjhfodkpakmldpbccfeilnophklciifa)，点击 **Add to Chrome（添加至 Chrome）**（Edge 也支持安装 Chrome 扩展）。
2. Firefox：打开 [Firefox 扩展商店中的 JOTXT Web Clipper](https://addons.mozilla.org/zh-CN/firefox/addon/jotxt-web-clipper/)，点击 **Add to Firefox（添加至 Firefox）**。
3. 将 **JOTXT Web Clipper** 固定到工具栏。

开发调试安装（可选）：

1. 克隆或下载 [`Kaiyuan/jotxt-extension`](https://github.com/Kaiyuan/jotxt-extension)。
2. Chrome / Edge：打开 `chrome://extensions`（或 `edge://extensions`），开启 **开发者模式 / Developer mode**，点击 **加载已解压的扩展程序 / Load unpacked**，选择 `jotxt-extension/` 文件夹。
3. Firefox：打开 `about:debugging#/runtime/this-firefox`，点击 **临时载入附加组件 / Load Temporary Add-on**，选择 `jotxt-extension/` 文件夹中的 `manifest.json`。临时附加组件会在 Firefox 重启后移除；在扩展仓库运行 `tools/sign-extension.sh --zip-only` 可生成 `dist/jotxt-extension-0.0.4-firefox.zip` 用于 Firefox Add-ons 签名。

### 在 JOTXT 中创建 API 密钥

1. 打开 JOTXT，进入 **Settings → API**。
2. 给密钥起个名字（例如 `web-clipper`），点击 **Generate key**，并立即复制——完整密钥只显示一次。
3. 建议为每台设备或每个用途各建一个密钥；设备丢失时只需吊销对应密钥。

![设置中的 API 密钥列表](screenshots/usage-settings-api.png)

### 配置扩展

打开扩展的设置页（弹窗中的齿轮图标，或“详情 → 扩展程序选项”）。

![JOTXT Web Clipper 设置页](screenshots/usage-extension-options.png)

| 字段 | 说明 |
| --- | --- |
| **Service URL** | JOTXT 服务地址，例如 `https://notes.example.com` 或 `http://localhost:58680`，末尾斜杠会自动去掉。 |
| **Username (optional)** | 仅作为本地显示标签，不会发送到服务器。 |
| **API key** | 在 **Settings → API** 创建的密钥，以 `Authorization: Bearer <key>` 发送。 |
| **Color palette** | 暖色（纸张与沙色）、冷色（石板灰与雾蓝）或灰度（石墨与灰烬色）。应用于扩展弹窗和设置页，并跟随浏览器的浅色/深色模式。 |
| **Language** | English / 简体中文 / 繁體中文 / 日本語 / 한국어，保存在本地。 |

点击 **Save settings** 保存，再点 **Test connection**，它会请求 `GET /api/extension/v1/me` 验证地址和密钥。

### 抓取网页

点击工具栏图标打开弹窗。标题会自动填入当前标签页标题，正文预填网页主要内容（上限 20,000 字符）。

| 正文模式 | 选区模式 |
| --- | --- |
| <img src="screenshots/usage-extension-popup.png" width="330" alt="扩展弹窗：正文模式"> | <img src="screenshots/usage-extension-selection.png" width="330" alt="扩展弹窗：选区模式"> |

1. 在内容区顶部的分段按钮中切换 **Main content（正文）** 和 **Selection（选区）**。页面没有选中文字时，选区模式不可用。
2. 保持 **Convert to note blocks** 开启（默认）：标题、段落、列表、引用、代码、分割线、表格、图片和视频会转换为可编辑的 JOTXT 块。扩展会下载能访问到的图片、视频和封面并上传到 JOTXT 的 `data/files`，避免源页面变化后内容失效；无法下载的远程文件（防盗链或超过 24 MB）保留为链接。
3. 按需修改标题、正文或逗号分隔的 **Tags**（默认 `web-clip`）。编辑正文会自动关闭块转换，改为保存纯文本，避免编辑后的文字与旧块混在一起。
4. 可选择 **Folder（文件夹）**，上次选择会被记住。
5. 点击 **Save to JOTXT**，或按 `Ctrl`/`Cmd` + `Enter`。弹窗会提示成功，笔记末尾会自动附加 `Source:` 来源链接。

也可以直接在网页或选区上右键，选择 **Save main content to JOTXT** / **Save selection to JOTXT**，后台脚本会执行同样的抓取并弹出系统通知。

### 隐私与权限

扩展只会连接你配置的 Service URL，不含分析统计、远程代码、CDN 资源或 Cookie，设置保存在 `chrome.storage.local`。API 密钥保存在浏览器配置文件中，请像保护其他登录凭据一样保护浏览器配置，并及时吊销不再使用的密钥。扩展申请页面访问权限是为了读取当前标签页和下载你明确抓取的页面媒体；剪藏内容只会发送到你自己的 JOTXT 服务器。

### 扩展常见问题

- **“Could not read this page”**：浏览器内部页面（`chrome://`、扩展商店、其他扩展页面）无法注入脚本，请使用普通 `http(s)` 网页。
- **连接失败 / HTTP 401**：检查 API key 和 Service URL，然后点击 **Test connection**。
- **网络错误**：确认服务在运行且浏览器可以访问；如果使用反向代理，请转发 `Authorization` 请求头，并保留 CORS 响应头。
- **JavaScript 应用抓不到内容**：等待页面渲染完成，或手动选中文字后使用 **Selection**。
- **只保存了来源链接没有正文**：提取器没有识别到正文，请选中文字后改用选区模式。

## 3. API 密钥与 API 应用

个人 API 密钥用于自动化脚本和抓取客户端：只显示一次，服务端只存哈希，可随时吊销，且权限严格限制在 `/api/extension/v1/*`，不能调用账号的其他 API（页面、设置、管理等）。浏览器端的其余 API 使用登录会话 Cookie 加 `X-CSRF-Token`。

### 认证方式

以下两种请求头都可以携带密钥：

```bash
# 浏览器扩展使用的标准写法
Authorization: Bearer jotxt_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx

# 同样支持（快捷指令和简单脚本更方便）
X-API-Key: jotxt_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

为后续示例设置环境变量：

```bash
export JOTXT_URL="https://notes.example.com"
export JOTXT_KEY="jotxt_your_key_here"
```

### 接口列表

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| `GET` | `/api/extension/v1/me` | 验证密钥并返回账号用户名/邮箱 |
| `GET` | `/api/extension/v1/folders` | 列出文件夹，供客户端选择 `folderId` |
| `POST` | `/api/extension/v1/capture` | 从网页、选区、纯文本或结构化块创建笔记 |
| `POST` | `/api/extension/v1/media` | 上传图片或视频（multipart 字段 `file`），返回 `/media/…` 地址 |

`/api/extension/*` 已开启 CORS 和 `OPTIONS` 预检，浏览器端应用可以直接用 API 密钥调用。除本地开发外请始终使用 HTTPS。

### 验证密钥

```bash
curl -sS "$JOTXT_URL/api/extension/v1/me" \
  -H "Authorization: Bearer $JOTXT_KEY"
```

```json
{"user":{"username":"alice","email":"alice@example.com"}}
```

### 列出文件夹

```bash
curl -sS "$JOTXT_URL/api/extension/v1/folders" \
  -H "X-API-Key: $JOTXT_KEY"
```

```json
{
  "folders": [
    {
      "id": "fold_abc123",
      "ownerId": "usr_abc123",
      "name": "Work",
      "position": 1,
      "pageCount": 3,
      "createdAt": "2026-12-14T10:00:00Z",
      "updatedAt": "2026-12-14T10:00:00Z"
    }
  ]
}
```

### 抓取网页

至少提供 `url` 和/或 `title` 以及正文文本。服务器会用 🔖 图标创建笔记，自动添加 `web-clip` 标签，并在末尾附加 `Source: <url>` 块。`text` 会按段落拆分为块；如果提供 `selection`，优先使用选区内容并保存为引用块。

```bash
curl -sS -X POST "$JOTXT_URL/api/extension/v1/capture" \
  -H "Authorization: Bearer $JOTXT_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/essays/quiet-notes",
    "title": "The quiet craft of taking notes",
    "text": "The quiet craft of taking notes is a practice, not a performance.\n\nAttention is a practice, not a personality trait.",
    "tags": ["reading", "web-clip"],
    "folderId": "fold_abc123"
  }'
```

成功返回 `201 Created`：

```json
{
  "page": {
    "id": "pg_abc123",
    "title": "The quiet craft of taking notes",
    "publicSlug": ""
  },
  "url": "https://notes.example.com/p/pg_abc123"
}
```

可接受字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `url` | string | 必须是 `http(s)` URL，用于来源链接和默认标题。 |
| `title` | string | 最多 200 字符，默认取 URL 主机名或 “Web clip”。 |
| `text` | string | 纯文本内容，最多 50,000 字符。 |
| `selection` | string | 选中的文字；存在时保存为引用块。 |
| `html` | string | 兼容旧版的已净化网页剪藏 HTML，仅在 `blocks` 为空时使用。 |
| `blocks` | array | 原生块数组（见下文），最多 400 块，每块文本最多 8,000 字符。 |
| `tags` | string array | 最多 20 个标签，每个不超过 30 字符；始终会附加 `web-clip`。 |
| `folderId` | string | 可选，来自 `/api/extension/v1/folders`；未知文件夹会落到未分类。 |
| `mode` | string | `page` 或 `selection`（配合 `html` 使用）。 |
| `background`、`color` | string | 旧版 HTML 剪藏的可选样式。 |

允许的块类型：`text`、`heading1`、`heading2`、`heading3`、`bullet`、`numbered`、`todo`、`quote`、`callout`、`code`、`divider`、`webclip`、`image`、`video`、`table`。图片和视频块需要 `props.src`。

### 抓取结构化块

使用 `blocks` 可以一次请求创建丰富笔记，`props` 可携带代码语言、提示框标题或媒体信息：

```bash
curl -sS -X POST "$JOTXT_URL/api/extension/v1/capture" \
  -H "X-API-Key: $JOTXT_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://example.com/guide",
    "title": "Release checklist",
    "tags": ["work"],
    "blocks": [
      {"type": "heading2", "text": "Before shipping"},
      {"type": "bullet", "text": "Run the test suite"},
      {"type": "todo", "text": "Post the changelog", "checked": false},
      {"type": "code", "text": "go test ./...", "props": {"language": "bash"}},
      {"type": "quote", "text": "A good release is quiet."}
    ]
  }'
```

### 上传剪藏媒体

先上传图片或常见视频（最大 32 MB），再把返回的 `/media/…` 路径放进图片或视频块：

```bash
curl -sS -X POST "$JOTXT_URL/api/extension/v1/media" \
  -H "Authorization: Bearer $JOTXT_KEY" \
  -F "file=@cover.png"
```

```json
{
  "url": "/media/usr_abc123/abc123def456.png",
  "name": "abc123def456.png",
  "size": 48213,
  "contentType": "image/png"
}
```

随后在 `blocks` 中加入：

```json
{"type": "image", "text": "Diagram caption", "props": {"src": "/media/usr_abc123/abc123def456.png"}}
```

### 限制与错误

- JSON 请求体上限 8 MB；媒体上传上限 32 MB。
- 抓取流量有独立限流。返回 `429` 时会带 `Retry-After`，请等待后重试，避免突发请求。
- 错误统一为 JSON：`{"error":"..."}`。常见状态码：`400` JSON 无效、请求体过大或 URL 非 http(s)；`401` 密钥缺失/无效；`403` 密钥越权访问；`405` 方法错误；`415` 媒体类型不支持；`429` 触发限流。
- 被吊销的密钥会立即返回 `401`。

### API 应用思路

抓取只是一个带认证的 `POST`，很多工具都能接入 JOTXT：

- **Shell 脚本与定时任务**：用 `curl` 归档链接、日志或每日摘要。
- **RSS / 邮件通讯自动化**：写个小脚本把文章转为笔记，并用 `blocks` 保留结构。
- **桌面启动器**：Raycast、Alfred、Keyboard Maestro 或 Stream Deck 按钮可读取剪贴板 URL 后调用接口。
- **移动自动化**：iOS 快捷指令（见下文）、Android 的 HTTP Shortcuts / Tasker。
- **内部工具**：浏览器客户端可直接调用已开启 CORS 的扩展 API，密钥应保存在服务端或用户自己的设备上。

不要把 API 密钥嵌入公开网页。建议为每个集成单独建密钥，不用时在 **Settings → API** 中吊销。

## 4. iOS 快捷抓取（快捷指令）

iPhone 和 iPad 上的 Safari 不支持桌面版 Chrome 扩展，最快的网页抓取方式是系统自带的 **快捷指令（Shortcuts）**。快捷指令可以出现在 Safari 分享菜单、快捷指令小组件、控制中心（iOS 18+）、操作按钮（支持的 iPhone 机型）、轻点背面，或通过 Siri 触发。

![iOS 快捷指令流程：分享菜单 → 快捷指令 → JOTXT 笔记](screenshots/usage-ios-shortcut.svg)

### 准备工作

1. iPhone / iPad 必须能访问你的 JOTXT 服务器。建议使用 HTTPS 地址（例如 `https://notes.example.com`），或通过 Tailscale 等 VPN 访问。
2. 在 **Settings → API** 创建一个 API 密钥，命名为 `iOS Shortcut`。
3. 可选：调用 `/api/extension/v1/folders` 记下目标文件夹 ID；留空则保存到未分类。

### 创建“Save to JOTXT”快捷指令

1. 打开 **快捷指令** App，点 **+** 新建快捷指令，命名为 **Save to JOTXT**。
2. 点信息按钮（ⓘ）或 **详细信息**，开启 **在分享表单中显示 / Show in Share Sheet**，并允许输入类型 **Safari 网页 / Safari web pages**、**URL** 和 **文本 / Text**，然后点完成。
3. 按顺序添加以下操作（在快捷指令中点击参数即可插入上一步结果作为变量）：
   1. **获取输入中的 URL / Get URLs from Input**：输入选 *快捷指令输入 / Shortcut Input*，结果记为 `URL`。
   2. **获取 Safari 网页的详细信息 / Get Details of Safari Web Pages**：输入选 *快捷指令输入*，属性选 **标题 / Title**，结果记为 `Title`。如果分享的不是 Safari 网页可跳过，JOTXT 会用 URL 主机名作为标题。
   3. **获取输入中的文本 / Get Text from Input**：输入选 *快捷指令输入*。（如果你的 iOS 版本提供 **从输入中获取文章 / Get Article from Input**，可以先加这一步，再把文章传给“获取文本”以获得更干净的正文。）结果记为 `Article text`，此项可选。
   4. **获取 URL 内容 / Get Contents of URL**：
      - **URL**：`https://notes.example.com/api/extension/v1/capture`
      - 点 **显示更多 / Show More**，将 **方法 / Method** 改为 `POST`。
      - **请求头 / Headers**：添加 `X-API-Key`，值为你的 API 密钥；也可添加 `Content-Type: application/json`。
      - **请求体 / Request Body**：选择 `JSON`，添加以下字段：

        | 键 | 值 | 是否必需 |
        | --- | --- | --- |
        | `url` | 上面得到的 `URL` 变量 | 建议 |
        | `title` | `Title` 变量 | 可选 |
        | `text` | `Article text` 变量 | 可选 |
        | `selection` | 选中的文字（制作选区快捷指令时用） | 可选 |
        | `folderId` | 文件夹 ID，如 `fold_abc123` | 可选 |

        除非你的 iOS 版本支持在 JSON 中直接创建数组值，否则不要添加 `tags`；JOTXT 会自动加上 `web-clip` 标签。
   5. 可选确认：添加 **从输入中获取字典 / Get Dictionary from Input**（输入为上一步结果），再添加 **获取键的值 / Get Value for Key**（键填 `url`），最后添加 **显示通知 / Show Notification** 或 **显示结果 / Show Result** 显示新笔记链接。
4. 点 **完成** 保存。还可以把它添加到主屏幕，或在 **设置 → 辅助功能 → 触控 → 轻点背面** 中绑定。

### 在 Safari 中使用

1. 在 Safari 打开任意文章。
2. 点 **分享**，再点 **Save to JOTXT**。第一次使用时允许快捷指令连接你的服务器。
3. 打开 JOTXT（或已安装的 PWA），新笔记会出现在最上方，带有 `web-clip` 标签和 `Source:` 链接。手机上的效果如下：

<img src="screenshots/usage-mobile-clip.png" width="320" alt="手机上的网页剪藏笔记：来源链接与标签">

### 只抓取选中文字

新建第二个快捷指令 **Save selection to JOTXT**，使用同样的 **获取 URL 内容** 操作，但：

- 在分享表单设置中只启用 **文本**（也可同时启用 Safari 网页 / URL）。
- 把选中的文字放到 `selection` 字段而不是 `text`，JOTXT 会保存为引用块（提供 `url` 时仍会附加来源链接）。
- 如果分享文本时没有带上网页 URL，可以省略 `url`，或在可用时添加 **获取输入中的 URL**；笔记仍能正常保存。

### 不打开 Safari 也能用

- **剪贴板**：制作一个不接受分享输入、开头添加 **获取剪贴板 / Get Clipboard** 的版本，把剪贴板内容传给 **获取输入中的 URL** 并发送 `url`。可以放到主屏幕、轻点背面、操作按钮，或对 Siri 说“嘿 Siri，保存到 JOTXT”。
- **Siri**：给快捷指令起个清楚的名字，然后说“嘿 Siri，Save to JOTXT”，再把网页分享给它；也可以配合剪贴板版本直接运行。
- **主屏幕 / 控制中心**：把快捷指令添加到主屏幕，或添加为控制中心控件，在任意 App 复制链接后一键保存。

### iOS 快捷指令常见问题

| 现象 | 解决办法 |
| --- | --- |
| `401` / 密钥无效 | 检查 **获取 URL 内容** 中 `X-API-Key` 请求头的值；密钥被吊销时请重新生成。 |
| `400` `url must be an http(s) URL` | 传入真正的 URL（来自 **获取输入中的 URL**），不要传整个 Safari 网页对象。 |
| “无法连接到服务器” | 确认手机在蜂窝网络/Wi-Fi 下都能访问，并使用证书有效的 HTTPS；先用同一台设备的 Safari 打开服务地址测试。 |
| 每次都弹出权限提示 | 在快捷指令详情中允许该服务器地址，并完整运行一次以接受网络授权。 |
| `429` / “Too many requests” | 抓取接口有限流，等待 `Retry-After` 指定的时间后再试。 |
| 笔记只有标题和来源链接 | 文本提取操作没有返回内容。添加 **获取输入中的文本** / **从输入中获取文章**，或稍后手动补充正文。 |
| 文件夹或标签不对 | 用 `/api/extension/v1/folders` 核对 `folderId`；自定义标签必须是 JSON 数组，不确定就先省略，保存后在 JOTXT 里补标签。 |

## 5. 键盘快捷键

| 快捷键 | 功能 |
| --- | --- |
| `⌘K` / `Ctrl+K` | 命令面板与搜索 |
| `⌘N` / `Ctrl+N` | 从模板新建笔记 |
| `⌘J` / `Ctrl+J` | 快速记录浮层 |
| `⌘S` / `Ctrl+S` | 立即保存 |
| `⌘Z` / `Ctrl+Z` | 撤销 |
| `⌘⇧Z` / `Ctrl+Shift+Z` | 重做 |
| `Enter` | 在光标处拆分块 |
| 块首 `Backspace` | 与上一个块合并 |
| `⌘Enter` / `Ctrl+Enter` | 切换当前待办；在扩展弹窗中保存剪藏 |
| `Escape` | 关闭菜单与浮层 |

## 6. 安全、备份与更多文档

- 非本地部署请使用 HTTPS。API 密钥是 bearer 凭据，建议保存在密码管理器或设备钥匙串中，按设备分密钥，不用时在 **Settings → API** 吊销。
- 定期备份 `data/` 目录（`jotxt.db`、`secret.key`、上传文件和插件）。管理员还可以在 `/admin` 下载 SQLite 快照并修改站点设置。
- 部署方式、Docker Compose、systemd、反向代理 TLS、备份恢复与多架构构建见 [DEPLOYMENT.md](DEPLOYMENT.md)（英文）。
- 模板导入导出见 [TEMPLATES.md](TEMPLATES.md)，插件开发见 [PLUGINS.md](PLUGINS.md)。
- 完整 HTTP API 表与架构说明见 [README](../README.md#api)。
