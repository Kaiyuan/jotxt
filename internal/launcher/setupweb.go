package launcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"jotxt/internal/platform"
)

var setupCopy = map[string]map[string]string{
	LangEN: {
		"title":           "JOTXT setup",
		"tagline":         "Just jot it down.",
		"languageTitle":   "Choose your language",
		"languageDesc":    "JOTXT uses this language for setup, the app and the desktop tray menu.",
		"setupTitle":      "Set up JOTXT",
		"setupDesc":       "Choose where your notes live and which local port the service uses.",
		"dataDirLabel":    "Data folder",
		"dataDirHelp":     "The database, uploaded files and plugins are kept here.",
		"portLabel":       "Local port",
		"portHelp":        "Open JOTXT in your browser at this port.",
		"regionLabel":     "Detected region",
		"regionCN":        "China (CN)",
		"regionGlobal":    "Outside China (GLOBAL)",
		"regionNote":      "Detected automatically. Set JOTXT_REGION=CN or GLOBAL to override.",
		"accelerateLabel": "Enable China acceleration",
		"accelerateHelp":  "Uses goproxy.cn for builds and a GitHub release mirror for updates.",
		"submit":          "Save and continue",
		"submitting":      "Saving…",
		"doneTitle":       "JOTXT is ready",
		"doneDesc":        "Your settings have been saved.",
		"doneOpen":        "Open JOTXT",
		"doneClose":       "You can close this tab.",
		"configLabel":     "Configuration file",
		"shortcutLabel":   "Desktop shortcut",
		"back":            "Language",
		"errorPort":       "Enter a port between 1 and 65535.",
		"errorDataDir":    "Enter a data folder.",
		"errorGeneric":    "Could not save the configuration. Check folder permissions and try again.",
		"saveErrorTitle":  "Setup could not be saved",
	},
	LangZhCN: {
		"title":           "JOTXT 初始化设置",
		"tagline":         "随手记下。",
		"languageTitle":   "选择你的语言",
		"languageDesc":    "设置引导、应用界面和桌面托盘菜单都会使用该语言。",
		"setupTitle":      "设置 JOTXT",
		"setupDesc":       "选择笔记数据的保存位置，以及本地服务使用的端口。",
		"dataDirLabel":    "数据保存目录",
		"dataDirHelp":     "数据库、上传文件和插件都保存在这里。",
		"portLabel":       "本地端口",
		"portHelp":        "在浏览器中通过该端口访问 JOTXT。",
		"regionLabel":     "自动检测地区",
		"regionCN":        "中国（CN）",
		"regionGlobal":    "中国以外（GLOBAL）",
		"regionNote":      "系统会自动检测；可通过 JOTXT_REGION=CN 或 GLOBAL 覆盖。",
		"accelerateLabel": "开启中国区加速",
		"accelerateHelp":  "安装构建使用 goproxy.cn，更新时优先使用 GitHub 发布包镜像下载。",
		"submit":          "保存并继续",
		"submitting":      "正在保存…",
		"doneTitle":       "JOTXT 已准备好",
		"doneDesc":        "配置已成功保存。",
		"doneOpen":        "打开 JOTXT",
		"doneClose":       "现在可以关闭此页面。",
		"configLabel":     "配置文件",
		"shortcutLabel":   "桌面快捷方式",
		"back":            "语言",
		"errorPort":       "请输入 1 到 65535 之间的端口。",
		"errorDataDir":    "请输入数据保存目录。",
		"errorGeneric":    "无法保存配置，请检查目录权限后重试。",
		"saveErrorTitle":  "设置保存失败",
	},
	LangZhTW: {
		"title":           "JOTXT 初始化設定",
		"tagline":         "隨手記下。",
		"languageTitle":   "選擇你的語言",
		"languageDesc":    "設定引導、應用程式介面與桌面系統匣選單都會使用此語言。",
		"setupTitle":      "設定 JOTXT",
		"setupDesc":       "選擇筆記資料的儲存位置，以及本機服務使用的連接埠。",
		"dataDirLabel":    "資料儲存資料夾",
		"dataDirHelp":     "資料庫、上傳檔案與外掛都儲存在這裡。",
		"portLabel":       "本機連接埠",
		"portHelp":        "在瀏覽器中透過此連接埠開啟 JOTXT。",
		"regionLabel":     "自動偵測區域",
		"regionCN":        "中國（CN）",
		"regionGlobal":    "中國以外（GLOBAL）",
		"regionNote":      "系統會自動偵測；可使用 JOTXT_REGION=CN 或 GLOBAL 覆寫。",
		"accelerateLabel": "開啟中國區加速",
		"accelerateHelp":  "建置時使用 goproxy.cn，更新時優先使用 GitHub 發佈包鏡像下載。",
		"submit":          "儲存並繼續",
		"submitting":      "正在儲存…",
		"doneTitle":       "JOTXT 已準備完成",
		"doneDesc":        "設定已成功儲存。",
		"doneOpen":        "開啟 JOTXT",
		"doneClose":       "現在可以關閉此頁面。",
		"configLabel":     "設定檔",
		"shortcutLabel":   "桌面捷徑",
		"back":            "語言",
		"errorPort":       "請輸入 1 到 65535 之間的連接埠。",
		"errorDataDir":    "請輸入資料儲存資料夾。",
		"errorGeneric":    "無法儲存設定，請檢查資料夾權限後重試。",
		"saveErrorTitle":  "設定儲存失敗",
	},
	LangJa: {
		"title":           "JOTXT セットアップ",
		"tagline":         "Just jot it down.",
		"languageTitle":   "言語を選択してください",
		"languageDesc":    "セットアップ、アプリ、デスクトップのトレイメニューでこの言語を使用します。",
		"setupTitle":      "JOTXT をセットアップ",
		"setupDesc":       "ノートの保存場所と、ローカルサービスのポートを選択してください。",
		"dataDirLabel":    "データフォルダー",
		"dataDirHelp":     "データベース、アップロードファイル、プラグインはここに保存されます。",
		"portLabel":       "ローカルポート",
		"portHelp":        "ブラウザーからこのポートで JOTXT を開きます。",
		"regionLabel":     "検出した地域",
		"regionCN":        "中国（CN）",
		"regionGlobal":    "中国以外（GLOBAL）",
		"regionNote":      "自動検出されます。JOTXT_REGION=CN または GLOBAL で上書きできます。",
		"accelerateLabel": "中国向け高速化を有効にする",
		"accelerateHelp":  "ビルドには goproxy.cn、更新時は GitHub リリースのミラーを優先利用します。",
		"submit":          "保存して続ける",
		"submitting":      "保存中…",
		"doneTitle":       "JOTXT の準備ができました",
		"doneDesc":        "設定を保存しました。",
		"doneOpen":        "JOTXT を開く",
		"doneClose":       "このタブを閉じてかまいません。",
		"configLabel":     "設定ファイル",
		"shortcutLabel":   "デスクトップショートカット",
		"back":            "言語",
		"errorPort":       "1〜65535 のポートを入力してください。",
		"errorDataDir":    "データフォルダーを入力してください。",
		"errorGeneric":    "設定を保存できませんでした。フォルダーの権限を確認してください。",
		"saveErrorTitle":  "設定を保存できません",
	},
	LangKo: {
		"title":           "JOTXT 설정",
		"tagline":         "Just jot it down.",
		"languageTitle":   "언어를 선택하세요",
		"languageDesc":    "설정 안내, 앱, 데스크톱 트레이 메뉴에 이 언어가 사용됩니다.",
		"setupTitle":      "JOTXT 설정",
		"setupDesc":       "노트 데이터 저장 위치와 로컬 서비스 포트를 선택하세요.",
		"dataDirLabel":    "데이터 폴더",
		"dataDirHelp":     "데이터베이스, 업로드 파일, 플러그인이 여기에 저장됩니다.",
		"portLabel":       "로컬 포트",
		"portHelp":        "브라우저에서 이 포트로 JOTXT를 엽니다.",
		"regionLabel":     "감지된 지역",
		"regionCN":        "중국(CN)",
		"regionGlobal":    "중국 외(GLOBAL)",
		"regionNote":      "자동으로 감지됩니다. JOTXT_REGION=CN 또는 GLOBAL로 재정의할 수 있습니다.",
		"accelerateLabel": "중국 지역 가속 사용",
		"accelerateHelp":  "빌드에는 goproxy.cn을 사용하고 업데이트 시 GitHub 릴리스 미러를 우선 사용합니다.",
		"submit":          "저장하고 계속",
		"submitting":      "저장 중…",
		"doneTitle":       "JOTXT 준비 완료",
		"doneDesc":        "설정이 저장되었습니다.",
		"doneOpen":        "JOTXT 열기",
		"doneClose":       "이 탭을 닫아도 됩니다.",
		"configLabel":     "설정 파일",
		"shortcutLabel":   "바탕 화면 바로 가기",
		"back":            "언어",
		"errorPort":       "1에서 65535 사이의 포트를 입력하세요.",
		"errorDataDir":    "데이터 폴더를 입력하세요.",
		"errorGeneric":    "설정을 저장하지 못했습니다. 폴더 권한을 확인한 뒤 다시 시도하세요.",
		"saveErrorTitle":  "설정을 저장할 수 없음",
	},
}

const setupHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>JOTXT setup</title>
<style>
  :root {
    color-scheme: light dark;
    --bg: #f4f1e9;
    --card: #fffdf8;
    --ink: #1d1c1a;
    --muted: #6f6a60;
    --line: #ddd6c8;
    --accent: #2f5d50;
    --accent-ink: #ffffff;
    --accent-soft: #e3eee8;
    --danger: #a33a2b;
    --danger-bg: #fbe9e5;
    --shadow: 0 24px 70px rgba(37, 33, 24, .14);
  }
  @media (prefers-color-scheme: dark) {
    :root {
      --bg: #111211;
      --card: #1a1c1a;
      --ink: #f2efe7;
      --muted: #a39f95;
      --line: #2d302d;
      --accent: #8fc9b3;
      --accent-ink: #10211b;
      --accent-soft: #21342c;
      --danger: #ff9d8d;
      --danger-bg: #3a1d18;
      --shadow: 0 24px 70px rgba(0, 0, 0, .45);
    }
  }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    min-height: 100vh;
    display: grid;
    place-items: center;
    padding: 28px 18px;
    background:
      radial-gradient(circle at 18% 12%, rgba(153, 179, 159, .2), transparent 34%),
      radial-gradient(circle at 85% 88%, rgba(208, 177, 128, .18), transparent 32%),
      var(--bg);
    color: var(--ink);
    font-family: Inter, ui-sans-serif, system-ui, -apple-system, "Segoe UI", "PingFang SC", "Microsoft YaHei", sans-serif;
    line-height: 1.55;
  }
  .shell { width: min(720px, 100%); }
  .card {
    background: var(--card);
    border: 1px solid var(--line);
    border-radius: 22px;
    box-shadow: var(--shadow);
    padding: clamp(24px, 5vw, 42px);
  }
  .topbar { display: flex; align-items: center; justify-content: space-between; gap: 16px; margin-bottom: 26px; }
  .brand { display: flex; align-items: center; gap: 12px; }
  .mark {
    width: 38px; height: 38px; border-radius: 11px;
    display: grid; place-items: center;
    background: var(--ink); color: var(--card);
    font-weight: 800; font-size: 19px; letter-spacing: -.04em;
  }
  .brand strong { display: block; font-size: 17px; letter-spacing: .08em; }
  .brand span { display: block; color: var(--muted); font-size: 12px; }
  .back {
    border: 1px solid var(--line); background: transparent; color: var(--muted);
    border-radius: 999px; padding: 7px 13px; font: inherit; font-size: 13px; cursor: pointer;
  }
  .back:hover { color: var(--ink); border-color: var(--ink); }
  h1 { margin: 0 0 8px; font-size: clamp(25px, 4vw, 33px); line-height: 1.18; letter-spacing: -.025em; }
  .lede { margin: 0 0 26px; color: var(--muted); font-size: 15px; }
  .lang-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 12px; }
  .lang-card {
    text-align: left; border: 1px solid var(--line); background: transparent; color: var(--ink);
    border-radius: 15px; padding: 16px 17px; cursor: pointer; font: inherit; font-weight: 650;
    transition: border-color .15s, background .15s, transform .15s;
  }
  .lang-card small { display: block; margin-top: 3px; color: var(--muted); font-weight: 450; font-size: 12px; letter-spacing: .03em; }
  .lang-card:hover, .lang-card:focus-visible { border-color: var(--accent); background: var(--accent-soft); transform: translateY(-1px); outline: none; }
  .lang-card[aria-pressed="true"] { border-color: var(--accent); background: var(--accent-soft); }
  .field { margin-bottom: 20px; }
  label.field-label { display: block; font-weight: 650; font-size: 14px; margin-bottom: 6px; }
  .help { margin: 0 0 8px; color: var(--muted); font-size: 13px; }
  input[type=text], input[type=number] {
    width: 100%; border: 1px solid var(--line); border-radius: 12px; background: var(--bg);
    color: var(--ink); padding: 12px 14px; font: inherit; font-size: 15px;
  }
  input[type=text] { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 13.5px; }
  input:focus { outline: 2px solid var(--accent); outline-offset: 1px; border-color: transparent; }
  .region-box {
    display: flex; justify-content: space-between; align-items: center; gap: 14px;
    border: 1px solid var(--line); border-radius: 13px; padding: 12px 14px; background: var(--bg);
  }
  .region-box strong { font-size: 14px; }
  .region-pill {
    display: inline-flex; align-items: center; gap: 7px; border-radius: 999px;
    background: var(--accent-soft); color: var(--accent); padding: 5px 11px; font-size: 12.5px; font-weight: 700; white-space: nowrap;
  }
  .region-pill::before { content: ""; width: 7px; height: 7px; border-radius: 50%; background: currentColor; }
  .check-row {
    display: flex; gap: 11px; align-items: flex-start; border: 1px solid var(--line);
    border-radius: 13px; padding: 13px 14px; background: var(--bg);
  }
  .check-row input { width: 17px; height: 17px; margin: 2px 0 0; accent-color: var(--accent); }
  .check-row strong { display: block; font-size: 14px; }
  .check-row span { color: var(--muted); font-size: 12.5px; }
  .alert {
    margin: 0 0 18px; padding: 11px 13px; border-radius: 11px;
    border: 1px solid color-mix(in srgb, var(--danger) 35%, transparent);
    background: var(--danger-bg); color: var(--danger); font-size: 13.5px;
  }
  .alert strong { display: block; margin-bottom: 2px; }
  .actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 28px; }
  .btn {
    appearance: none; border: 0; border-radius: 12px; padding: 12px 20px;
    background: var(--accent); color: var(--accent-ink); font: inherit; font-weight: 700; cursor: pointer;
  }
  .btn:hover { filter: brightness(1.05); }
  .btn:disabled { opacity: .6; cursor: wait; }
  a.btn { display: inline-flex; align-items: center; text-decoration: none; }
  .done-mark {
    width: 52px; height: 52px; border-radius: 50%; display: grid; place-items: center;
    background: var(--accent-soft); color: var(--accent); font-size: 24px; margin-bottom: 18px;
  }
  .meta { margin-top: 22px; border-top: 1px solid var(--line); padding-top: 16px; display: grid; gap: 10px; }
  .meta-row { display: grid; gap: 2px; }
  .meta-row small { color: var(--muted); font-size: 12px; }
  .meta-row code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 12.5px; word-break: break-all; color: var(--ink); }
  .done-actions { margin-top: 24px; display: flex; align-items: center; gap: 14px; flex-wrap: wrap; }
  .done-actions span { color: var(--muted); font-size: 13px; }
  [hidden] { display: none !important; }
</style>
</head>
<body>
<main class="shell">
  <section class="card" id="card">
    <div class="topbar">
      <div class="brand">
        <div class="mark" aria-hidden="true">J</div>
        <div>
          <strong>JOTXT</strong>
          <span id="tagline">Just jot it down.</span>
        </div>
      </div>
      <button class="back" id="backBtn" type="button" hidden></button>
    </div>

    <div id="languageStep">
      <h1 id="langTitle"></h1>
      <p class="lede" id="langDesc"></p>
      <div class="lang-grid" id="langGrid"></div>
    </div>

    <div id="setupStep" hidden>
      <h1 id="setupTitle"></h1>
      <p class="lede" id="setupDesc"></p>
      <div class="alert" id="formError" role="alert" hidden>
        <strong id="formErrorTitle"></strong>
        <span id="formErrorText"></span>
      </div>
      <form id="setupForm" novalidate>
        <div class="field">
          <label class="field-label" for="dataDir" id="dataDirLabel"></label>
          <p class="help" id="dataDirHelp"></p>
          <input id="dataDir" name="data_dir" type="text" autocomplete="off" spellcheck="false" required>
        </div>
        <div class="field">
          <label class="field-label" for="port" id="portLabel"></label>
          <p class="help" id="portHelp"></p>
          <input id="port" name="port" type="number" inputmode="numeric" min="1" max="65535" required>
        </div>
        <div class="field">
          <div class="field-label" id="regionLabel"></div>
          <div class="region-box">
            <strong id="regionValue"></strong>
            <span class="region-pill" id="regionNote"></span>
          </div>
        </div>
        <div class="field" id="accelField">
          <label class="check-row" for="accelerate">
            <input id="accelerate" name="accelerate" type="checkbox">
            <span>
              <strong id="accelLabel"></strong>
              <span id="accelHelp"></span>
            </span>
          </label>
        </div>
        <div class="actions">
          <button class="btn" id="submitBtn" type="submit"></button>
        </div>
      </form>
    </div>

    <div id="doneStep" hidden>
      <div class="done-mark" aria-hidden="true">✓</div>
      <h1 id="doneTitle"></h1>
      <p class="lede" id="doneDesc"></p>
      <div class="meta">
        <div class="meta-row">
          <small id="configLabel"></small>
          <code id="configPath"></code>
        </div>
        <div class="meta-row" id="shortcutRow" hidden>
          <small id="shortcutLabel"></small>
          <code id="shortcutPath"></code>
        </div>
      </div>
      <div class="done-actions">
        <a class="btn" id="openBtn" href="#" hidden></a>
        <span id="doneClose"></span>
      </div>
    </div>
  </section>
</main>
<script>
const I18N = __I18N__;
const STATE = __STATE__;
const LANGS = __LANGS__;
let lang = STATE.defaults.language || 'en';
const $ = (id) => document.getElementById(id);
function copy(key) {
  return (I18N[lang] && I18N[lang][key]) || (I18N.en && I18N.en[key]) || key;
}
function setText(id, key) { $(id).textContent = copy(key); }
function applyLanguage(code) {
  lang = I18N[code] ? code : 'en';
  document.documentElement.lang = lang;
  document.title = copy('title');
  $('tagline').textContent = copy('tagline');
  $('backBtn').textContent = copy('back');
  setText('langTitle', 'languageTitle');
  setText('langDesc', 'languageDesc');
  setText('setupTitle', 'setupTitle');
  setText('setupDesc', 'setupDesc');
  setText('dataDirLabel', 'dataDirLabel');
  setText('dataDirHelp', 'dataDirHelp');
  setText('portLabel', 'portLabel');
  setText('portHelp', 'portHelp');
  setText('regionLabel', 'regionLabel');
  setText('accelLabel', 'accelerateLabel');
  setText('accelHelp', 'accelerateHelp');
  $('submitBtn').textContent = copy('submit');
  setText('doneTitle', 'doneTitle');
  setText('doneDesc', 'doneDesc');
  setText('doneOpen', 'doneOpen');
  setText('doneClose', 'doneClose');
  setText('configLabel', 'configLabel');
  setText('shortcutLabel', 'shortcutLabel');
  $('langGrid').querySelectorAll('.lang-card').forEach((btn) => {
    btn.setAttribute('aria-pressed', btn.dataset.lang === lang ? 'true' : 'false');
  });
}
function showStep(step) {
  $('languageStep').hidden = step !== 'language';
  $('setupStep').hidden = step !== 'setup';
  $('doneStep').hidden = step !== 'done';
  $('backBtn').hidden = step !== 'setup';
}
function initLanguageGrid() {
  const notes = { en: 'English', 'zh-CN': '简体中文', 'zh-TW': '繁體中文', ja: '日本語', ko: '한국어' };
  LANGS.forEach((entry, index) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'lang-card';
    btn.dataset.lang = entry.id;
    btn.innerHTML = '<span></span><small></small>';
    btn.querySelector('span').textContent = entry.label;
    btn.querySelector('small').textContent = entry.id + ' · ' + String(index + 1).padStart(2, '0');
    btn.addEventListener('click', () => {
      applyLanguage(entry.id);
      showStep('setup');
      $('port').focus();
    });
    $('langGrid').appendChild(btn);
  });
}
function fillForm() {
  $('dataDir').value = STATE.defaults.dataDir || '';
  $('port').value = STATE.defaults.port || 58680;
  $('regionValue').textContent = copy(STATE.region === 'CN' ? 'regionCN' : 'regionGlobal');
  $('regionNote').textContent = copy('regionNote');
  const cn = STATE.region === 'CN';
  $('accelField').hidden = !cn;
  $('accelerate').checked = cn && STATE.defaults.accelerate !== false;
}
function showError(code) {
  const key = code === 'invalid_port' ? 'errorPort' : code === 'invalid_data_dir' ? 'errorDataDir' : 'errorGeneric';
  $('formErrorTitle').textContent = copy('saveErrorTitle');
  $('formErrorText').textContent = copy(key);
  $('formError').hidden = false;
}
$('backBtn').addEventListener('click', () => {
  $('formError').hidden = true;
  showStep('language');
});
$('setupForm').addEventListener('submit', async (event) => {
  event.preventDefault();
  $('formError').hidden = true;
  const port = Number($('port').value);
  if (!Number.isInteger(port) || port < 1 || port > 65535) {
    showError('invalid_port');
    return;
  }
  const dataDir = $('dataDir').value.trim();
  if (!dataDir) {
    showError('invalid_data_dir');
    return;
  }
  const payload = {
    language: lang,
    data_dir: dataDir,
    port,
    accelerate: STATE.region === 'CN' && $('accelerate').checked,
  };
  $('submitBtn').disabled = true;
  $('submitBtn').textContent = copy('submitting');
  try {
    const response = await fetch('/api/config', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    const data = await response.json().catch(() => ({}));
    if (!response.ok || !data.ok) {
      showError(data.error || 'save_failed');
      return;
    }
    $('configPath').textContent = data.config_path || STATE.configPath || '';
    if (data.shortcut) {
      $('shortcutPath').textContent = data.shortcut;
      $('shortcutRow').hidden = false;
    }
    if (data.url) {
      $('openBtn').href = data.url;
      $('openBtn').hidden = false;
    }
    applyLanguage(lang);
    showStep('done');
    if (STATE.redirectOnDone && data.url) {
      setTimeout(() => { window.location.href = data.url; }, 1300);
    }
  } catch (err) {
    showError('save_failed');
  } finally {
    $('submitBtn').disabled = false;
    $('submitBtn').textContent = copy('submit');
  }
});
initLanguageGrid();
applyLanguage(lang);
fillForm();
showStep('language');
</script>
</body>
</html>`

// StartWebWizard starts the temporary local setup page and returns a handle
// whose Wait method returns the saved configuration.
type webWizardState struct {
	opts   WizardOptions
	region string
	ln     net.Listener
	server *http.Server

	mu     sync.Mutex
	result Config
	done   chan struct{}
	once   sync.Once
}

func StartWebWizard(opts WizardOptions) (*webWizardState, string, error) {
	if opts.Output == nil {
		opts.Output = os.Stdout
	}
	if opts.Detect == nil {
		opts.Detect = DetectRegion
	}
	region := opts.Detect()
	if region != "CN" {
		region = "GLOBAL"
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	w := &webWizardState{opts: opts, region: region, ln: ln, done: make(chan struct{})}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", w.handleIndex)
	mux.HandleFunc("POST /api/config", w.handleSave)
	mux.HandleFunc("GET /favicon.ico", func(rw http.ResponseWriter, _ *http.Request) {
		rw.WriteHeader(http.StatusNoContent)
	})
	w.server = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = w.server.Serve(ln) }()
	url := "http://" + ln.Addr().String() + "/"
	return w, url, nil
}

func (w *webWizardState) URL() string { return "http://" + w.ln.Addr().String() + "/" }

func (w *webWizardState) Wait() (Config, error) {
	<-w.done
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.result, nil
}

func (w *webWizardState) Close() {
	if w.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = w.server.Shutdown(ctx)
	}
}

func (w *webWizardState) finish(cfg Config) {
	w.once.Do(func() {
		w.mu.Lock()
		w.result = cfg
		w.mu.Unlock()
		close(w.done)
	})
}

func (w *webWizardState) defaults() Config {
	cfg := BaseConfig()
	if w.opts.HasExisting {
		cfg = w.opts.Existing
		cfg.Normalize()
	}
	cfg.Region = w.region
	if w.region != "CN" {
		cfg.Accelerate = false
	}
	if cfg.Language == "" {
		cfg.Language = DetectLanguage()
	}
	return cfg
}

func (w *webWizardState) handleIndex(rw http.ResponseWriter, _ *http.Request) {
	defaults := w.defaults()
	copyMap := setupCopy
	i18nJSON, _ := json.Marshal(copyMap)
	state := map[string]any{
		"region":         w.region,
		"configPath":     w.opts.ConfigPath,
		"redirectOnDone": w.opts.RedirectOnDone,
		"defaults": map[string]any{
			"language":   defaults.Language,
			"dataDir":    defaults.DataDir,
			"port":       defaults.Port,
			"accelerate": defaults.Accelerate,
		},
	}
	stateJSON, _ := json.Marshal(state)
	langsJSON, _ := json.Marshal(languageOptions)
	page := strings.NewReplacer(
		"__I18N__", string(i18nJSON),
		"__STATE__", string(stateJSON),
		"__LANGS__", string(langsJSON),
	).Replace(setupHTML)
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	rw.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(rw, page)
}

type setupPayload struct {
	Language   string `json:"language"`
	DataDir    string `json:"data_dir"`
	Port       int    `json:"port"`
	Accelerate bool   `json:"accelerate"`
}

func (w *webWizardState) handleSave(rw http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		writeSetupJSON(rw, http.StatusUnsupportedMediaType, map[string]any{"ok": false, "error": "invalid_request"})
		return
	}
	var payload setupPayload
	dec := json.NewDecoder(io.LimitReader(r.Body, 64<<10))
	if err := dec.Decode(&payload); err != nil {
		writeSetupJSON(rw, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid_request"})
		return
	}
	lang := NormalizeLanguage(payload.Language)
	if lang == "" {
		lang = LangEN
	}
	dataDir := normalizePath(payload.DataDir)
	if strings.TrimSpace(dataDir) == "" {
		writeSetupJSON(rw, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid_data_dir"})
		return
	}
	if payload.Port < 1 || payload.Port > 65535 {
		writeSetupJSON(rw, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid_port"})
		return
	}
	base := w.defaults()
	cfg := Config{
		Language:   lang,
		DataDir:    dataDir,
		Port:       payload.Port,
		Region:     w.region,
		Accelerate: payload.Accelerate && w.region == "CN",
		Mirror:     base.Mirror,
	}
	if strings.TrimSpace(cfg.Mirror) == "" {
		cfg.Mirror = DefaultMirror
	}
	shortcut, err := SaveAndApply(cfg, w.opts.ConfigPath)
	if err != nil {
		writeSetupJSON(rw, http.StatusInternalServerError, map[string]any{"ok": false, "error": "save_failed"})
		return
	}
	cfg.Normalize()
	resp := map[string]any{
		"ok":          true,
		"config_path": w.opts.ConfigPath,
		"url":         LocalURL(":" + strconv.Itoa(cfg.Port)),
		"shortcut":    shortcut,
		"language":    cfg.Language,
	}
	writeSetupJSON(rw, http.StatusOK, resp)
	if flusher, ok := rw.(http.Flusher); ok {
		flusher.Flush()
	}
	go func() {
		time.Sleep(80 * time.Millisecond)
		w.finish(cfg)
	}()
}

func writeSetupJSON(rw http.ResponseWriter, status int, payload map[string]any) {
	rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	rw.WriteHeader(status)
	_ = json.NewEncoder(rw).Encode(payload)
}

// RunWebWizard starts the browser-based setup guide, opens the default browser
// and waits until the user saves the configuration.
func RunWebWizard(opts WizardOptions) (Config, error) {
	w, url, err := StartWebWizard(opts)
	if err != nil {
		return Config{}, err
	}
	defer w.Close()
	if opts.Output != nil {
		fmt.Fprintf(opts.Output, "Setup page: %s\n", url)
	}
	if !envBool("JOTXT_NO_BROWSER") {
		_ = platform.OpenBrowser(url)
	}
	return w.Wait()
}

// ErrWizardClosed is returned by callers cancelling the browser wizard.
var ErrWizardClosed = errors.New("setup closed")
