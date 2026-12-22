//go:build windows

package platform

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	procSHGetFolderPathW            = shell32.NewProc("SHGetFolderPathW")
	procGetConsoleWindow            = kernel32.NewProc("GetConsoleWindow")
	procAttachConsole               = kernel32.NewProc("AttachConsole")
	procSetConsoleCP                = kernel32.NewProc("SetConsoleCP")
	procSetConsoleOutputCP          = kernel32.NewProc("SetConsoleOutputCP")
	procGetConsoleMode              = kernel32.NewProc("GetConsoleMode")
	procGetStdHandle                = kernel32.NewProc("GetStdHandle")
	procOpenProcess                 = kernel32.NewProc("OpenProcess")
	procCloseHandle                 = kernel32.NewProc("CloseHandle")
	procGetExitCodeProcess          = kernel32.NewProc("GetExitCodeProcess")
	procTerminateProcess            = kernel32.NewProc("TerminateProcess")
	procGetModuleHandleW            = kernel32.NewProc("GetModuleHandleW")
	procLoadImageW                  = user32.NewProc("LoadImageW")
	procLoadIconW                   = user32.NewProc("LoadIconW")
	procCreateIconFromResourceEx    = user32.NewProc("CreateIconFromResourceEx")
	procGetSystemMetrics            = user32.NewProc("GetSystemMetrics")
	procLoadCursorW                 = user32.NewProc("LoadCursorW")
	procRegisterClassExW            = user32.NewProc("RegisterClassExW")
	procCreateWindowExW             = user32.NewProc("CreateWindowExW")
	procDefWindowProcW              = user32.NewProc("DefWindowProcW")
	procDestroyWindow               = user32.NewProc("DestroyWindow")
	procPostQuitMessage             = user32.NewProc("PostQuitMessage")
	procGetMessageW                 = user32.NewProc("GetMessageW")
	procTranslateMessage            = user32.NewProc("TranslateMessage")
	procDispatchMessageW            = user32.NewProc("DispatchMessageW")
	procPostMessageW                = user32.NewProc("PostMessageW")
	procShellNotifyIconW            = shell32.NewProc("Shell_NotifyIconW")
	procCreatePopupMenu             = user32.NewProc("CreatePopupMenu")
	procAppendMenuW                 = user32.NewProc("AppendMenuW")
	procDestroyMenu                 = user32.NewProc("DestroyMenu")
	procTrackPopupMenu              = user32.NewProc("TrackPopupMenu")
	procSetForegroundWindow         = user32.NewProc("SetForegroundWindow")
	procGetCursorPos                = user32.NewProc("GetCursorPos")
	procShowWindow                  = user32.NewProc("ShowWindow")
	procRegisterWindowMessageW      = user32.NewProc("RegisterWindowMessageW")
	procChangeWindowMessageFilterEx = user32.NewProc("ChangeWindowMessageFilterEx")
	procMessageBoxW                 = user32.NewProc("MessageBoxW")
	procGetActiveWindow             = user32.NewProc("GetActiveWindow")
	procCoInitializeEx              = ole32.NewProc("CoInitializeEx")
)

const (
	csidlPersonal         = 0x0005
	csidlDesktopDirectory = 0x0010
	attachParentProcess   = 0xFFFFFFFF
	stillActive           = 259
	processQueryLimited   = 0x1000
	processTerminate      = 0x0001
	synchronize           = 0x00100000
	detachedProcess       = 0x00000008
	createNewProcessGroup = 0x00000200
	createNoWindow        = 0x08000000
	swHide                = 0
)

func DocumentsDir() (string, error) {
	var buf [1024]uint16
	hr, _, _ := procSHGetFolderPathW.Call(0, csidlPersonal, 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	if int32(hr) != 0 {
		// Fall back to the conventional per-user path if the shell API is
		// unavailable (for example in a restricted service session).
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Documents"), nil
	}
	return syscall.UTF16ToString(buf[:]), nil
}

func IsTerminal() bool {
	h, _, _ := procGetStdHandle.Call(uintptr(^uint32(9))) // STD_INPUT_HANDLE = -10
	if h == 0 || h == ^uintptr(0) {
		return false
	}
	var mode uint32
	r, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode)))
	return r != 0
}

// EnsureConsole attaches to the parent terminal when the Windows GUI binary
// was launched from cmd, PowerShell, or Windows Terminal. It returns false for
// a double-clicked GUI launch or when standard input is redirected, which use
// the browser setup wizard instead.
func EnsureConsole() bool {
	inHandle, _, _ := procGetStdHandle.Call(uintptr(^uint32(9)))
	outHandle, _, _ := procGetStdHandle.Call(uintptr(^uint32(10)))
	errHandle, _, _ := procGetStdHandle.Call(uintptr(^uint32(11)))
	inValid := inHandle != 0 && inHandle != ^uintptr(0)
	outValid := outHandle != 0 && outHandle != ^uintptr(0)
	errValid := errHandle != 0 && errHandle != ^uintptr(0)

	hwnd, _, _ := procGetConsoleWindow.Call()
	if hwnd == 0 {
		r, _, _ := procAttachConsole.Call(attachParentProcess)
		if r == 0 {
			return false
		}
	}
	procSetConsoleCP.Call(65001)
	procSetConsoleOutputCP.Call(65001)

	interactive := false
	var mode uint32
	if inValid {
		r, _, _ := procGetConsoleMode.Call(inHandle, uintptr(unsafe.Pointer(&mode)))
		interactive = r != 0
	} else if in, err := os.OpenFile("CONIN$", os.O_RDWR, 0); err == nil {
		r, _, _ := procGetConsoleMode.Call(in.Fd(), uintptr(unsafe.Pointer(&mode)))
		if r != 0 {
			os.Stdin = in
			interactive = true
		} else {
			in.Close()
		}
	}
	if !outValid {
		if out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
			os.Stdout = out
		}
	}
	if !errValid {
		if errOut, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
			os.Stderr = errOut
		}
	}
	return interactive
}

func OpenBrowser(url string) error {
	// rundll32 uses the user's default browser and does not spawn a console.
	return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}

func detachedSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: detachedProcess | createNoWindow | createNewProcessGroup,
	}
}

func StartDetached(cmd *exec.Cmd) error {
	prepareDetached(cmd)
	return cmd.Start()
}

func ProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, _, _ := procOpenProcess.Call(processQueryLimited|synchronize, 0, uintptr(uint32(pid)))
	if h == 0 {
		return false
	}
	defer procCloseHandle.Call(h)
	var code uint32
	r, _, _ := procGetExitCodeProcess.Call(h, uintptr(unsafe.Pointer(&code)))
	return r != 0 && code == stillActive
}

func StopProcess(pid int) error {
	if pid <= 0 {
		return os.ErrProcessDone
	}
	h, _, _ := procOpenProcess.Call(processTerminate|synchronize, 0, uintptr(uint32(pid)))
	if h == 0 {
		return os.ErrProcessDone
	}
	defer procCloseHandle.Call(h)
	r, _, _ := procTerminateProcess.Call(h, 1)
	if r == 0 {
		return errors.New("terminate process failed")
	}
	return nil
}

func CreateDesktopShortcut(targetURL string) (string, error) {
	var buf [1024]uint16
	hr, _, _ := procSHGetFolderPathW.Call(0, csidlDesktopDirectory, 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	var desktop string
	if int32(hr) == 0 {
		desktop = syscall.UTF16ToString(buf[:])
	}
	if desktop == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		desktop = filepath.Join(home, "Desktop")
	}
	if err := os.MkdirAll(desktop, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(desktop, "JOTXT.url")
	content := "[InternetShortcut]\r\nURL=" + targetURL + "\r\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", err
	}
	notifyShellChanged()
	return path, nil
}

func notifyShellChanged() {
	procSHChangeNotify := shell32.NewProc("SHChangeNotify")
	if procSHChangeNotify.Find() == nil {
		procSHChangeNotify.Call(0x08000000, 0x0005, 0, 0) // SHCNE_ASSOCCHANGED, SHCNF_IDLIST
	}
}

func HideConsole() {
	hwnd, _, _ := procGetConsoleWindow.Call()
	if hwnd != 0 {
		procShowWindow.Call(hwnd, swHide)
	}
}

func ReplaceExecutable(exe, staged string, restart bool) (bool, error) {
	old := exe + ".old"
	_ = os.Remove(old)
	if err := os.Rename(exe, old); err == nil {
		if err := os.Rename(staged, exe); err != nil {
			_ = os.Rename(old, exe)
			return false, err
		}
		_ = os.Remove(old)
		return false, nil
	}
	// Windows normally refuses to overwrite a running image. Stage a small
	// hidden helper that waits for this process to exit, swaps the binary, and
	// relaunches the tray/service when requested.
	helper := filepath.Join(os.TempDir(), fmt.Sprintf("jotxt-update-%d.cmd", os.Getpid()))
	restartLine := ""
	if restart {
		restartLine = fmt.Sprintf("start \"\" \"%s\"\r\n", exe)
	}
	script := "@echo off\r\n" +
		"setlocal\r\n" +
		"for /L %%i in (1,1,30) do (\r\n" +
		fmt.Sprintf("  move /y \"%s\" \"%s\" >nul 2>&1\r\n", staged, exe) +
		"  if not errorlevel 1 goto done\r\n" +
		"  ping -n 2 127.0.0.1 >nul\r\n" +
		")\r\n" +
		"exit /b 1\r\n" +
		":done\r\n" +
		restartLine +
		"del \"%~f0\" >nul 2>&1\r\n"
	if err := os.WriteFile(helper, []byte(script), 0o700); err != nil {
		return false, err
	}
	cmd := exec.Command("cmd.exe", "/c", helper)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return false, err
	}
	_ = cmd.Process.Release()
	return true, nil
}

func CleanupOldExecutable(exe string) {
	_ = os.Remove(exe + ".old")
}

// ScheduleRestartAfterExit starts a fresh JOTXT process after the current
// process exits. It gives the tray enough time to show its status balloon.
func ScheduleRestartAfterExit(exe string) error {
	helper := filepath.Join(os.TempDir(), fmt.Sprintf("jotxt-restart-%d.cmd", os.Getpid()))
	script := "@echo off\r\n" +
		"ping -n 5 127.0.0.1 >nul\r\n" +
		fmt.Sprintf("start \"\" \"%s\"\r\n", exe) +
		"del \"%~f0\" >nul 2>&1\r\n"
	if err := os.WriteFile(helper, []byte(script), 0o700); err != nil {
		return err
	}
	cmd := exec.Command("cmd.exe", "/c", helper)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// ---------------------------------------------------------------------------
// Windows notification-area icon
// ---------------------------------------------------------------------------

const (
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmApp           = 0x8000
	wmTrayCallback  = wmApp + 1
	wmTrayResult    = wmApp + 2
	wmTrayRetry     = wmApp + 3
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmContextMenu   = 0x007B

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004
	nifInfo    = 0x00000010

	niifInfo = 0x00000001
	niifWarn = 0x00000002

	mfString   = 0x00000000
	tpmRight   = 0x00000002
	tpmBottom  = 0x00000020
	tpmReturn  = 0x00000100
	imageIcon  = 1
	lrLoadFile = 0x00000010

	smCxSmIcon  = 49
	smCySmIcon  = 50
	msgFltAllow = 1
	iconVersion = 0x00030000

	idOpen   = 1001
	idUpdate = 1002
	idExit   = 1003
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         guid
	HBalloonIcon     uintptr
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type winMsg struct {
	HWnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       struct{ X, Y int32 }
	LPrivate uint32
}

type point struct {
	X int32
	Y int32
}

type trayInstance struct {
	opts           TrayOptions
	hwnd           uintptr
	icon           uintptr
	class          *uint16
	taskbarMsg     uint32
	mu             sync.Mutex
	retryScheduled bool
	retryGen       uint64
	result         struct {
		title   string
		body    string
		flags   uint32
		restart bool
	}
}

var (
	currentTray     *trayInstance
	wndProcCallback = syscall.NewCallback(trayWndProc)
)

func copyUTF16(dst []uint16, s string) {
	u := syscall.StringToUTF16(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func loadTrayIcon(hInstance uintptr, pngData []byte) uintptr {
	// Prefer the embedded multi-resolution icon group (resource id 1) so the
	// tray matches the application icon and never depends on temp files or
	// user-specific paths.
	cx, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	cy, _, _ := procGetSystemMetrics.Call(smCySmIcon)
	if cx == 0 {
		cx = 16
	}
	if cy == 0 {
		cy = 16
	}
	if h, _, _ := procLoadImageW.Call(hInstance, 1, imageIcon, cx, cy, 0); h != 0 {
		return h
	}
	if h, err := iconFromPNG(pngData); err == nil && h != 0 {
		return h
	}
	h, _, _ := procLoadIconW.Call(0, 32512) // IDI_APPLICATION
	return h
}

func iconFromPNG(pngData []byte) (uintptr, error) {
	if len(pngData) < 24 {
		return 0, errors.New("empty icon")
	}
	// Validate that the embedded asset is a real PNG and read its dimensions.
	cfg, err := png.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		return 0, err
	}
	w, h := cfg.Width, cfg.Height
	if w > 256 {
		w = 256
	}
	if h > 256 {
		h = 256
	}
	// Create the icon directly from the PNG payload (supported since Windows
	// Vista) instead of writing an ICO file to the user's temp directory.
	if procCreateIconFromResourceEx.Find() == nil {
		icon, _, _ := procCreateIconFromResourceEx.Call(
			uintptr(unsafe.Pointer(&pngData[0])),
			uintptr(len(pngData)),
			1, // fIcon
			iconVersion,
			uintptr(w),
			uintptr(h),
			0,
		)
		runtime.KeepAlive(pngData)
		if icon != 0 {
			return icon, nil
		}
	}
	dir := make([]byte, 22)
	dir[0], dir[1] = 0, 0
	binary.LittleEndian.PutUint16(dir[2:], 1)
	binary.LittleEndian.PutUint16(dir[4:], 1)
	if w < 256 {
		dir[6] = byte(w)
	}
	if h < 256 {
		dir[7] = byte(h)
	}
	binary.LittleEndian.PutUint16(dir[10:], 1)
	binary.LittleEndian.PutUint16(dir[12:], 32)
	binary.LittleEndian.PutUint32(dir[14:], uint32(len(pngData)))
	binary.LittleEndian.PutUint32(dir[18:], 22)
	ico := append(dir, pngData...)
	path := filepath.Join(os.TempDir(), fmt.Sprintf("jotxt-tray-%d.ico", os.Getpid()))
	if err := os.WriteFile(path, ico, 0o600); err != nil {
		return 0, err
	}
	defer os.Remove(path)
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	icon, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(p)), imageIcon, uintptr(w), uintptr(h), lrLoadFile)
	if icon == 0 {
		return 0, errors.New("LoadImageW failed")
	}
	return icon, nil
}

func addTrayIcon(t *trayInstance) bool {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = t.hwnd
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmTrayCallback
	nid.HIcon = t.icon
	copyUTF16(nid.SzTip[:], t.opts.Labels.Tooltip)
	r, _, _ := procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	return r != 0
}

func scheduleTrayRetry(t *trayInstance) {
	t.mu.Lock()
	if t.retryScheduled {
		t.mu.Unlock()
		return
	}
	t.retryScheduled = true
	t.retryGen++
	gen := t.retryGen
	t.mu.Unlock()
	time.AfterFunc(500*time.Millisecond, func() {
		procPostMessageW.Call(t.hwnd, wmTrayRetry, uintptr(gen), 0)
	})
}

func tryAddTrayIcon(t *trayInstance) bool {
	if addTrayIcon(t) {
		t.mu.Lock()
		t.retryScheduled = false
		t.retryGen++
		t.mu.Unlock()
		return true
	}
	scheduleTrayRetry(t)
	return false
}

func showTrayBalloon(t *trayInstance, title, body string, flags uint32) {
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = t.hwnd
	nid.UID = 1
	nid.UFlags = nifInfo
	copyUTF16(nid.SzInfoTitle[:], title)
	copyUTF16(nid.SzInfo[:], body)
	nid.DwInfoFlags = flags
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func showMenu(t *trayInstance) {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)
	open, _ := syscall.UTF16PtrFromString(t.opts.Labels.Open)
	update, _ := syscall.UTF16PtrFromString(t.opts.Labels.Update)
	exit, _ := syscall.UTF16PtrFromString(t.opts.Labels.Exit)
	procAppendMenuW.Call(menu, mfString, idOpen, uintptr(unsafe.Pointer(open)))
	procAppendMenuW.Call(menu, mfString, idUpdate, uintptr(unsafe.Pointer(update)))
	procAppendMenuW.Call(menu, 0x00000800, 0, 0) // MF_SEPARATOR
	procAppendMenuW.Call(menu, mfString, idExit, uintptr(unsafe.Pointer(exit)))
	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(t.hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmRight|tpmBottom|tpmReturn, uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
	procPostMessageW.Call(t.hwnd, 0, 0, 0)
	switch cmd {
	case idOpen:
		_ = OpenBrowser(t.opts.URL)
	case idUpdate:
		if t.opts.OnUpdate != nil {
			go func() {
				title, body, restart := t.opts.OnUpdate()
				flags := uint32(niifInfo)
				lower := strings.ToLower(body)
				if strings.Contains(lower, "error") || strings.Contains(lower, "fail") ||
					strings.Contains(body, "失败") || strings.Contains(body, "失敗") ||
					strings.Contains(body, "エラー") || strings.Contains(body, "오류") || strings.Contains(body, "실패") {
					flags = niifWarn
				}
				t.mu.Lock()
				t.result.title, t.result.body, t.result.flags, t.result.restart = title, body, flags, restart
				t.mu.Unlock()
				procPostMessageW.Call(t.hwnd, wmTrayResult, 0, 0)
			}()
		}
	case idExit:
		procDestroyWindow.Call(t.hwnd)
	}
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	t := currentTray
	if t == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}
	switch msg {
	case wmTrayCallback:
		mouse := lParam & 0xFFFF
		switch mouse {
		case wmLButtonDblClk:
			_ = OpenBrowser(t.opts.URL)
		case wmRButtonUp, wmContextMenu:
			showMenu(t)
		}
		return 0
	case wmTrayResult:
		t.mu.Lock()
		title, body, flags, restart := t.result.title, t.result.body, t.result.flags, t.result.restart
		t.mu.Unlock()
		showTrayBalloon(t, title, body, flags)
		if restart {
			hwnd := hwnd
			time.AfterFunc(1800*time.Millisecond, func() {
				procPostMessageW.Call(hwnd, wmClose, 0, 0)
			})
		}
		return 0
	case wmTrayRetry:
		t.mu.Lock()
		valid := t.retryScheduled && uint64(wParam) == t.retryGen
		if valid {
			t.retryScheduled = false
		}
		t.mu.Unlock()
		if valid {
			tryAddTrayIcon(t)
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		var nid notifyIconDataW
		nid.CbSize = uint32(unsafe.Sizeof(nid))
		nid.HWnd = hwnd
		nid.UID = 1
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
		procPostQuitMessage.Call(0)
		return 0
	default:
		if t.taskbarMsg != 0 && msg == t.taskbarMsg {
			tryAddTrayIcon(t)
			return 0
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func RunTray(opts TrayOptions) error {
	// Window creation, Shell_NotifyIcon and GetMessage must stay on one OS
	// thread: Windows message queues are per-thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if opts.Labels.Tooltip == "" {
		opts.Labels.Tooltip = "JOTXT"
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("JOTXTrayWindowClass")
	title, _ := syscall.UTF16PtrFromString("JOTXT")
	cursor, _, _ := procLoadCursorW.Call(0, 32512) // IDC_ARROW
	icon := loadTrayIcon(hInstance, opts.IconPNG)

	var wc wndClassExW
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	wc.LpfnWndProc = wndProcCallback
	wc.HInstance = hInstance
	wc.HIcon = icon
	wc.HIconSm = icon
	wc.HCursor = cursor
	wc.LpszClassName = className
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		0,
		0, 0, 0, 0,
		0,
		0,
		hInstance,
		0,
	)
	if hwnd == 0 {
		return errors.New("create tray window failed")
	}

	taskbarName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	msgID, _, _ := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(taskbarName)))
	t := &trayInstance{
		opts:       opts,
		hwnd:       hwnd,
		icon:       icon,
		class:      className,
		taskbarMsg: uint32(msgID),
	}
	currentTray = t
	if procChangeWindowMessageFilterEx.Find() == nil {
		if msgID != 0 {
			// Elevated processes need this filter to receive Explorer's
			// TaskbarCreated broadcast after a shell restart.
			procChangeWindowMessageFilterEx.Call(hwnd, msgID, msgFltAllow, 0)
		}
		// Also allow notification-area callback messages so the tray menu
		// and double-click still work when launched elevated.
		procChangeWindowMessageFilterEx.Call(hwnd, wmTrayCallback, msgFltAllow, 0)
	}
	tryAddTrayIcon(t)

	var msg winMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	currentTray = nil
	return nil
}

// MessageBox shows a small native dialog; used only for fatal Windows GUI
// errors when no terminal is attached.
func MessageBox(title, body string) {
	t, _ := syscall.UTF16PtrFromString(title)
	b, _ := syscall.UTF16PtrFromString(body)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(b)), uintptr(unsafe.Pointer(t)), 0x00000010)
}
