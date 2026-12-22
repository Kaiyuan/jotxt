package launcher

import (
	"fmt"
	"os"
	"strings"
)

const (
	LangEN   = "en"
	LangZhCN = "zh-CN"
	LangZhTW = "zh-TW"
	LangJa   = "ja"
	LangKo   = "ko"
)

type languageOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

var languageOptions = []languageOption{
	{LangEN, "English"},
	{LangZhCN, "简体中文"},
	{LangZhTW, "繁體中文"},
	{LangJa, "日本語"},
	{LangKo, "한국어"},
}

func NormalizeLanguage(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	switch {
	case v == "en" || strings.HasPrefix(v, "en-") || strings.HasPrefix(v, "en_"):
		return LangEN
	case v == "zh" || v == "zh-cn" || v == "zh_cn" || v == "zh-hans" || v == "zh-sg" || strings.HasPrefix(v, "zh-hans"):
		return LangZhCN
	case v == "zh-tw" || v == "zh_tw" || v == "zh-hk" || v == "zh-mo" || strings.HasPrefix(v, "zh-hant"):
		return LangZhTW
	case v == "ja" || strings.HasPrefix(v, "ja-") || strings.HasPrefix(v, "ja_"):
		return LangJa
	case v == "ko" || strings.HasPrefix(v, "ko-") || strings.HasPrefix(v, "ko_"):
		return LangKo
	}
	return ""
}

func DetectLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		// LANGUAGE can contain a colon-separated priority list.
		if v := strings.FieldsFunc(os.Getenv(key), func(r rune) bool { return r == ':' || r == '.' }); len(v) > 0 {
			for _, item := range v {
				if lang := NormalizeLanguage(item); lang != "" {
					return lang
				}
			}
		}
	}
	return LangEN
}

var messages = map[string]map[string]string{
	LangEN: {
		"wizard.title":        "JOTXT first-run setup",
		"wizard.language":     "Choose interface language",
		"wizard.languageHint": "Select a number (default 1): ",
		"wizard.dataDir":      "Data folder (database, files, plugins)",
		"wizard.dataDirHint":  "Press Enter to use the default: ",
		"wizard.port":         "Listening port",
		"wizard.portHint":     "Press Enter to use the default: ",
		"wizard.regionCheck":  "Detecting your region...",
		"wizard.regionCN":     "Detected region: China (CN)",
		"wizard.regionOther":  "Detected region: outside China (GLOBAL)",
		"wizard.accelerate":   "Enable China acceleration (Go proxy and release download mirror)? [Y/n]: ",
		"wizard.yes":          "Yes",
		"wizard.no":           "No",
		"wizard.invalidPort":  "Port must be a number between 1 and 65535.",
		"wizard.invalidDir":   "Data folder cannot be empty.",
		"wizard.saved":        "Configuration saved to %s",
		"wizard.createdDir":   "Created data folder: %s",
		"wizard.shortcut":     "Desktop shortcut created: %s",
		"wizard.shortcutFail": "Could not create desktop shortcut: %v",
		"wizard.noConfig":     "Configuration file: %s",
		"wizard.required":     "This command needs an interactive terminal or the setup page.",
		"wizard.cancelled":    "Setup cancelled.",

		"cmd.helpTitle":     "JOTXT commands",
		"cmd.starting":      "Starting JOTXT...",
		"cmd.started":       "JOTXT is running at %s (PID %d)",
		"cmd.already":       "JOTXT is already running at %s (PID %d)",
		"cmd.stopped":       "JOTXT stopped (PID %d)",
		"cmd.notRunning":    "JOTXT is not running.",
		"cmd.interrupted":   "Interrupted; waiting for JOTXT to stop...",
		"cmd.shuttingDown":  "Shutting down JOTXT...",
		"cmd.running":       "running",
		"cmd.stoppedState":  "stopped",
		"cmd.statusLine":    "JOTXT %s: %s",
		"cmd.statusURL":     "URL: %s",
		"cmd.statusData":    "Data: %s",
		"cmd.statusLog":     "Log: %s",
		"cmd.startFailed":   "JOTXT failed to start. See log: %s",
		"cmd.stopFailed":    "Could not stop JOTXT: %v",
		"cmd.updateCheck":   "Checking for updates (current: %s)...",
		"cmd.updateLatest":  "JOTXT is already up to date (%s).",
		"cmd.updateFound":   "New version available: %s (current: %s)",
		"cmd.updateGet":     "Downloading %s...",
		"cmd.updateDone":    "JOTXT updated to %s.",
		"cmd.updateRestart": "Restarting JOTXT...",
		"cmd.updateStaged":  "Update staged; it will finish after this process exits.",
		"cmd.updateErr":     "Update failed: %v",
		"cmd.checkOnly":     "Run `jotxt update` to download and install it.",
		"cmd.initDone":      "Setup complete. Start JOTXT with: jotxt start",
		"cmd.nonWindows":    "Desktop integration is only available on Windows.",

		"tray.tooltip":    "JOTXT — Quick Notes",
		"tray.open":       "Open",
		"tray.update":     "Check for updates",
		"tray.exit":       "Exit",
		"tray.upToDate":   "JOTXT is already up to date (%s).",
		"tray.updateFail": "Update check failed: %v",
		"tray.updated":    "JOTXT updated to %s. Restarting...",
		"tray.restart":    "JOTXT has been updated. Exit and reopen JOTXT to use %s.",
	},
	LangZhCN: {
		"wizard.title":        "JOTXT 首次运行设置",
		"wizard.language":     "请选择界面语言",
		"wizard.languageHint": "输入编号（默认 1）：",
		"wizard.dataDir":      "数据保存目录（数据库、文件、插件）",
		"wizard.dataDirHint":  "直接回车使用默认目录：",
		"wizard.port":         "监听端口",
		"wizard.portHint":     "直接回车使用默认端口：",
		"wizard.regionCheck":  "正在检测所在地区...",
		"wizard.regionCN":     "检测到所在地区：中国（CN）",
		"wizard.regionOther":  "检测到所在地区：中国以外（GLOBAL）",
		"wizard.accelerate":   "是否开启中国区加速（Go 代理与发布包镜像下载）？[Y/n]：",
		"wizard.yes":          "是",
		"wizard.no":           "否",
		"wizard.invalidPort":  "端口必须是 1 到 65535 之间的数字。",
		"wizard.invalidDir":   "数据目录不能为空。",
		"wizard.saved":        "配置已保存到 %s",
		"wizard.createdDir":   "已创建数据目录：%s",
		"wizard.shortcut":     "已创建桌面快捷方式：%s",
		"wizard.shortcutFail": "创建桌面快捷方式失败：%v",
		"wizard.noConfig":     "配置文件：%s",
		"wizard.required":     "此命令需要交互式终端或浏览器设置页面。",
		"wizard.cancelled":    "设置已取消。",

		"cmd.helpTitle":     "JOTXT 命令",
		"cmd.starting":      "正在启动 JOTXT...",
		"cmd.started":       "JOTXT 已启动：%s（PID %d）",
		"cmd.already":       "JOTXT 已在运行：%s（PID %d）",
		"cmd.stopped":       "JOTXT 已停止（PID %d）",
		"cmd.notRunning":    "JOTXT 未运行。",
		"cmd.interrupted":   "已中断，正在等待 JOTXT 停止...",
		"cmd.shuttingDown":  "正在关闭 JOTXT...",
		"cmd.running":       "运行中",
		"cmd.stoppedState":  "已停止",
		"cmd.statusLine":    "JOTXT %s：%s",
		"cmd.statusURL":     "访问地址：%s",
		"cmd.statusData":    "数据目录：%s",
		"cmd.statusLog":     "日志文件：%s",
		"cmd.startFailed":   "JOTXT 启动失败，请查看日志：%s",
		"cmd.stopFailed":    "无法停止 JOTXT：%v",
		"cmd.updateCheck":   "正在检查更新（当前版本：%s）...",
		"cmd.updateLatest":  "JOTXT 已是最新版本（%s）。",
		"cmd.updateFound":   "发现新版本：%s（当前：%s）",
		"cmd.updateGet":     "正在下载 %s...",
		"cmd.updateDone":    "JOTXT 已更新到 %s。",
		"cmd.updateRestart": "正在重新启动 JOTXT...",
		"cmd.updateStaged":  "更新已暂存，将在本进程退出后完成替换。",
		"cmd.updateErr":     "更新失败：%v",
		"cmd.checkOnly":     "运行 `jotxt update` 下载并安装新版本。",
		"cmd.initDone":      "设置完成。运行 `jotxt start` 启动 JOTXT。",
		"cmd.nonWindows":    "桌面集成功能仅支持 Windows。",

		"tray.tooltip":    "JOTXT — 快速笔记",
		"tray.open":       "打开",
		"tray.update":     "检查更新",
		"tray.exit":       "退出",
		"tray.upToDate":   "JOTXT 已是最新版本（%s）。",
		"tray.updateFail": "检查更新失败：%v",
		"tray.updated":    "JOTXT 已更新到 %s，正在重新启动...",
		"tray.restart":    "JOTXT 已更新，请退出并重新打开以使用 %s。",
	},
	LangZhTW: {
		"wizard.title":        "JOTXT 首次執行設定",
		"wizard.language":     "請選擇介面語言",
		"wizard.languageHint": "輸入編號（預設 1）：",
		"wizard.dataDir":      "資料儲存資料夾（資料庫、檔案、外掛）",
		"wizard.dataDirHint":  "直接按 Enter 使用預設資料夾：",
		"wizard.port":         "監聽連接埠",
		"wizard.portHint":     "直接按 Enter 使用預設連接埠：",
		"wizard.regionCheck":  "正在偵測所在區域...",
		"wizard.regionCN":     "偵測到所在區域：中國（CN）",
		"wizard.regionOther":  "偵測到所在區域：中國以外（GLOBAL）",
		"wizard.accelerate":   "是否開啟中國區加速（Go 代理與發佈包鏡像下載）？[Y/n]：",
		"wizard.yes":          "是",
		"wizard.no":           "否",
		"wizard.invalidPort":  "連接埠必須是 1 到 65535 之間的數字。",
		"wizard.invalidDir":   "資料資料夾不能為空。",
		"wizard.saved":        "設定已儲存到 %s",
		"wizard.createdDir":   "已建立資料資料夾：%s",
		"wizard.shortcut":     "已建立桌面捷徑：%s",
		"wizard.shortcutFail": "建立桌面捷徑失敗：%v",
		"wizard.noConfig":     "設定檔：%s",
		"wizard.required":     "此命令需要互動式終端機或瀏覽器設定頁面。",
		"wizard.cancelled":    "設定已取消。",

		"cmd.helpTitle":     "JOTXT 命令",
		"cmd.starting":      "正在啟動 JOTXT...",
		"cmd.started":       "JOTXT 已啟動：%s（PID %d）",
		"cmd.already":       "JOTXT 已在執行：%s（PID %d）",
		"cmd.stopped":       "JOTXT 已停止（PID %d）",
		"cmd.notRunning":    "JOTXT 未執行。",
		"cmd.interrupted":   "已中斷，正在等待 JOTXT 停止...",
		"cmd.shuttingDown":  "正在關閉 JOTXT...",
		"cmd.running":       "執行中",
		"cmd.stoppedState":  "已停止",
		"cmd.statusLine":    "JOTXT %s：%s",
		"cmd.statusURL":     "網址：%s",
		"cmd.statusData":    "資料夾：%s",
		"cmd.statusLog":     "日誌檔：%s",
		"cmd.startFailed":   "JOTXT 啟動失敗，請查看日誌：%s",
		"cmd.stopFailed":    "無法停止 JOTXT：%v",
		"cmd.updateCheck":   "正在檢查更新（目前版本：%s）...",
		"cmd.updateLatest":  "JOTXT 已是最新版本（%s）。",
		"cmd.updateFound":   "發現新版本：%s（目前：%s）",
		"cmd.updateGet":     "正在下載 %s...",
		"cmd.updateDone":    "JOTXT 已更新到 %s。",
		"cmd.updateRestart": "正在重新啟動 JOTXT...",
		"cmd.updateStaged":  "更新已暫存，將在本程序結束後完成替換。",
		"cmd.updateErr":     "更新失敗：%v",
		"cmd.checkOnly":     "執行 `jotxt update` 下載並安裝新版本。",
		"cmd.initDone":      "設定完成。執行 `jotxt start` 啟動 JOTXT。",
		"cmd.nonWindows":    "桌面整合功能僅支援 Windows。",

		"tray.tooltip":    "JOTXT — 快速筆記",
		"tray.open":       "開啟",
		"tray.update":     "檢查更新",
		"tray.exit":       "結束",
		"tray.upToDate":   "JOTXT 已是最新版本（%s）。",
		"tray.updateFail": "檢查更新失敗：%v",
		"tray.updated":    "JOTXT 已更新到 %s，正在重新啟動...",
		"tray.restart":    "JOTXT 已更新，請結束並重新開啟以使用 %s。",
	},
	LangJa: {
		"wizard.title":        "JOTXT 初回セットアップ",
		"wizard.language":     "表示言語を選択してください",
		"wizard.languageHint": "番号を入力してください（既定 1）：",
		"wizard.dataDir":      "データ保存フォルダー（データベース、ファイル、プラグイン）",
		"wizard.dataDirHint":  "Enter で既定のフォルダーを使用：",
		"wizard.port":         "待ち受けポート",
		"wizard.portHint":     "Enter で既定のポートを使用：",
		"wizard.regionCheck":  "地域を検出しています...",
		"wizard.regionCN":     "検出した地域：中国（CN）",
		"wizard.regionOther":  "検出した地域：中国以外（GLOBAL）",
		"wizard.accelerate":   "中国向け高速化（Go プロキシとリリースのミラー）を有効にしますか？[Y/n]：",
		"wizard.yes":          "はい",
		"wizard.no":           "いいえ",
		"wizard.invalidPort":  "ポートは 1〜65535 の数字で入力してください。",
		"wizard.invalidDir":   "データフォルダーは空にできません。",
		"wizard.saved":        "設定を保存しました：%s",
		"wizard.createdDir":   "データフォルダーを作成しました：%s",
		"wizard.shortcut":     "デスクトップショートカットを作成しました：%s",
		"wizard.shortcutFail": "デスクトップショートカットを作成できませんでした：%v",
		"wizard.noConfig":     "設定ファイル：%s",
		"wizard.required":     "このコマンドには対話型ターミナルまたはセットアップページが必要です。",
		"wizard.cancelled":    "セットアップをキャンセルしました。",

		"cmd.helpTitle":     "JOTXT コマンド",
		"cmd.starting":      "JOTXT を起動しています...",
		"cmd.started":       "JOTXT を起動しました：%s（PID %d）",
		"cmd.already":       "JOTXT はすでに実行中です：%s（PID %d）",
		"cmd.stopped":       "JOTXT を停止しました（PID %d）",
		"cmd.notRunning":    "JOTXT は実行されていません。",
		"cmd.interrupted":   "中断されました。JOTXT の停止を待っています...",
		"cmd.shuttingDown":  "JOTXT を終了しています...",
		"cmd.running":       "実行中",
		"cmd.stoppedState":  "停止",
		"cmd.statusLine":    "JOTXT %s：%s",
		"cmd.statusURL":     "URL：%s",
		"cmd.statusData":    "データ：%s",
		"cmd.statusLog":     "ログ：%s",
		"cmd.startFailed":   "JOTXT の起動に失敗しました。ログを確認してください：%s",
		"cmd.stopFailed":    "JOTXT を停止できませんでした：%v",
		"cmd.updateCheck":   "更新を確認しています（現在：%s）...",
		"cmd.updateLatest":  "JOTXT は最新です（%s）。",
		"cmd.updateFound":   "新しいバージョンがあります：%s（現在：%s）",
		"cmd.updateGet":     "%s をダウンロードしています...",
		"cmd.updateDone":    "JOTXT を %s に更新しました。",
		"cmd.updateRestart": "JOTXT を再起動しています...",
		"cmd.updateStaged":  "更新を準備しました。このプロセスの終了後に反映されます。",
		"cmd.updateErr":     "更新に失敗しました：%v",
		"cmd.checkOnly":     "`jotxt update` を実行してダウンロードとインストールを行ってください。",
		"cmd.initDone":      "セットアップが完了しました。`jotxt start` で起動できます。",
		"cmd.nonWindows":    "デスクトップ統合は Windows でのみ利用できます。",

		"tray.tooltip":    "JOTXT — クイックメモ",
		"tray.open":       "開く",
		"tray.update":     "アップデートを確認",
		"tray.exit":       "終了",
		"tray.upToDate":   "JOTXT は最新です（%s）。",
		"tray.updateFail": "アップデートの確認に失敗しました：%v",
		"tray.updated":    "JOTXT を %s に更新しました。再起動しています...",
		"tray.restart":    "JOTXT を更新しました。終了して再度開くと %s を使用できます。",
	},
	LangKo: {
		"wizard.title":        "JOTXT 첫 실행 설정",
		"wizard.language":     "인터페이스 언어를 선택하세요",
		"wizard.languageHint": "번호 입력(기본 1): ",
		"wizard.dataDir":      "데이터 저장 폴더(데이터베이스, 파일, 플러그인)",
		"wizard.dataDirHint":  "Enter를 눌러 기본 폴더 사용: ",
		"wizard.port":         "수신 포트",
		"wizard.portHint":     "Enter를 눌러 기본 포트 사용: ",
		"wizard.regionCheck":  "지역을 감지하는 중...",
		"wizard.regionCN":     "감지된 지역: 중국(CN)",
		"wizard.regionOther":  "감지된 지역: 중국 외(GLOBAL)",
		"wizard.accelerate":   "중국 지역 가속(Go 프록시 및 릴리스 미러 다운로드)을 사용할까요? [Y/n]: ",
		"wizard.yes":          "예",
		"wizard.no":           "아니요",
		"wizard.invalidPort":  "포트는 1에서 65535 사이의 숫자여야 합니다.",
		"wizard.invalidDir":   "데이터 폴더는 비워둘 수 없습니다.",
		"wizard.saved":        "설정이 저장되었습니다: %s",
		"wizard.createdDir":   "데이터 폴더를 만들었습니다: %s",
		"wizard.shortcut":     "바탕 화면 바로 가기를 만들었습니다: %s",
		"wizard.shortcutFail": "바탕 화면 바로 가기를 만들지 못했습니다: %v",
		"wizard.noConfig":     "설정 파일: %s",
		"wizard.required":     "이 명령은 대화형 터미널 또는 설정 페이지가 필요합니다.",
		"wizard.cancelled":    "설정이 취소되었습니다.",

		"cmd.helpTitle":     "JOTXT 명령",
		"cmd.starting":      "JOTXT 시작 중...",
		"cmd.started":       "JOTXT가 실행 중입니다: %s (PID %d)",
		"cmd.already":       "JOTXT가 이미 실행 중입니다: %s (PID %d)",
		"cmd.stopped":       "JOTXT가 중지되었습니다(PID %d)",
		"cmd.notRunning":    "JOTXT가 실행 중이 아닙니다.",
		"cmd.interrupted":   "중단되었습니다. JOTXT가 중지되기를 기다리는 중...",
		"cmd.shuttingDown":  "JOTXT를 종료하는 중...",
		"cmd.running":       "실행 중",
		"cmd.stoppedState":  "중지됨",
		"cmd.statusLine":    "JOTXT %s: %s",
		"cmd.statusURL":     "URL: %s",
		"cmd.statusData":    "데이터: %s",
		"cmd.statusLog":     "로그: %s",
		"cmd.startFailed":   "JOTXT 시작에 실패했습니다. 로그를 확인하세요: %s",
		"cmd.stopFailed":    "JOTXT를 중지하지 못했습니다: %v",
		"cmd.updateCheck":   "업데이트 확인 중(현재: %s)...",
		"cmd.updateLatest":  "JOTXT가 최신 버전입니다(%s).",
		"cmd.updateFound":   "새 버전 사용 가능: %s (현재: %s)",
		"cmd.updateGet":     "%s 다운로드 중...",
		"cmd.updateDone":    "JOTXT가 %s(으)로 업데이트되었습니다.",
		"cmd.updateRestart": "JOTXT 재시작 중...",
		"cmd.updateStaged":  "업데이트가 준비되었습니다. 이 프로세스가 종료된 후 적용됩니다.",
		"cmd.updateErr":     "업데이트 실패: %v",
		"cmd.checkOnly":     "`jotxt update`를 실행하여 다운로드하고 설치하세요.",
		"cmd.initDone":      "설정이 완료되었습니다. `jotxt start`로 JOTXT를 시작하세요.",
		"cmd.nonWindows":    "데스크톱 통합은 Windows에서만 사용할 수 있습니다.",

		"tray.tooltip":    "JOTXT — 빠른 메모",
		"tray.open":       "열기",
		"tray.update":     "업데이트 확인",
		"tray.exit":       "종료",
		"tray.upToDate":   "JOTXT가 최신 버전입니다(%s).",
		"tray.updateFail": "업데이트 확인 실패: %v",
		"tray.updated":    "JOTXT가 %s(으)로 업데이트되었습니다. 재시작 중...",
		"tray.restart":    "JOTXT가 업데이트되었습니다. 종료 후 다시 열면 %s을(를) 사용할 수 있습니다.",
	},
}

func text(lang, key string) string {
	lang = NormalizeLanguage(lang)
	if lang == "" {
		lang = LangEN
	}
	if table, ok := messages[lang]; ok {
		if v, ok := table[key]; ok {
			return v
		}
	}
	if v, ok := messages[LangEN][key]; ok {
		return v
	}
	return key
}

func textf(lang, key string, args ...any) string {
	return fmt.Sprintf(text(lang, key), args...)
}
