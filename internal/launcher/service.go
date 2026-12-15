package launcher

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"jotxt/internal/platform"
	"jotxt/internal/updater"
)

// ServerRunner starts the embedded HTTP/application server and blocks until
// ctx is cancelled or the server exits.
type ServerRunner func(ctx context.Context, rt RuntimeConfig) error

type cliOptions struct {
	configPath string
	addr       string
	db         string
	web        bool
	check      bool
}

type serviceInfo struct {
	PID       int       `json:"pid"`
	URL       string    `json:"url"`
	Addr      string    `json:"addr"`
	DataDir   string    `json:"dataDir"`
	DBPath    string    `json:"dbPath"`
	StartedAt time.Time `json:"startedAt"`
}

func pidFilePath(dataDir string) string { return filepath.Join(dataDir, "jotxt.pid") }
func logFilePath(dataDir string) string { return filepath.Join(dataDir, "jotxt.log") }

func readServiceInfo(dataDir string) (serviceInfo, error) {
	data, err := os.ReadFile(pidFilePath(dataDir))
	if err != nil {
		return serviceInfo{}, err
	}
	var info serviceInfo
	if err := json.Unmarshal(data, &info); err == nil && info.PID > 0 {
		return info, nil
	}
	// Tolerate a plain PID file from early builds.
	if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil && pid > 0 {
		return serviceInfo{PID: pid}, nil
	}
	return serviceInfo{}, errors.New("invalid pid file")
}

func writeServiceInfo(dataDir string, info serviceInfo) error {
	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(pidFilePath(dataDir), append(data, '\n'), 0o644)
}

func removeServiceInfo(dataDir string, pid int) {
	info, err := readServiceInfo(dataDir)
	if err != nil {
		return
	}
	if pid == 0 || info.PID == pid {
		_ = os.Remove(pidFilePath(dataDir))
	}
}

func serviceStatus(dataDir string) (serviceInfo, bool) {
	info, err := readServiceInfo(dataDir)
	if err != nil {
		return serviceInfo{}, false
	}
	if !platform.ProcessAlive(info.PID) {
		_ = os.Remove(pidFilePath(dataDir))
		return info, false
	}
	return info, true
}

func flagSet(name string) (*flag.FlagSet, *cliOptions) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opts := &cliOptions{}
	fs.StringVar(&opts.configPath, "config", "", "path to jotxt.conf")
	return fs, opts
}

func parseCLI(args []string) (string, cliOptions, string, error) {
	cmd := "run"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd = args[0]
		rest = args[1:]
	}
	if cmd == "serve" {
		cmd = "run"
	}
	switch cmd {
	case "help", "version":
		if len(rest) > 0 {
			return cmd, cliOptions{}, "", fmt.Errorf("unexpected argument: %s", rest[0])
		}
		return cmd, cliOptions{}, "", nil
	case "run", "start":
		fs, opts := flagSet(cmd)
		fs.StringVar(&opts.addr, "addr", "", "HTTP listen address")
		fs.StringVar(&opts.db, "db", "", "path to the SQLite database")
		if err := fs.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return "help", cliOptions{}, "", nil
			}
			return cmd, *opts, "", err
		}
		return cmd, *opts, fs.Arg(0), nil
	case "stop", "status", "restart":
		fs, opts := flagSet(cmd)
		if err := fs.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return "help", cliOptions{}, "", nil
			}
			return cmd, *opts, "", err
		}
		return cmd, *opts, fs.Arg(0), nil
	case "init":
		fs, opts := flagSet(cmd)
		fs.BoolVar(&opts.web, "web", false, "use the browser setup page")
		if err := fs.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return "help", cliOptions{}, "", nil
			}
			return cmd, *opts, "", err
		}
		return cmd, *opts, fs.Arg(0), nil
	case "update":
		fs, opts := flagSet(cmd)
		fs.BoolVar(&opts.check, "check", false, "only check for updates")
		if err := fs.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return "help", cliOptions{}, "", nil
			}
			return cmd, *opts, "", err
		}
		return cmd, *opts, fs.Arg(0), nil
	default:
		return cmd, cliOptions{}, "", fmt.Errorf("unknown command: %s", cmd)
	}
}

func resolveConfigPath(opts cliOptions) string {
	if strings.TrimSpace(opts.configPath) != "" {
		return opts.configPath
	}
	return ConfigPath()
}

func loadConfigFile(opts cliOptions) (Config, string, bool, error) {
	path := resolveConfigPath(opts)
	cfg, exists, err := LoadConfig(path)
	if err != nil {
		return cfg, path, exists, err
	}
	if !exists {
		cfg = FallbackConfig()
	}
	return cfg, path, exists, nil
}

// Main is the process entry point used by main.go. It attaches to the parent
// console on Windows when launched from a terminal, then dispatches the CLI.
func Main(runServer ServerRunner, version string, iconPNG []byte) int {
	interactive := false
	if os.Getenv("JOTXT_DAEMON_CHILD") != "1" && !envBool("JOTXT_NONINTERACTIVE") {
		interactive = platform.EnsureConsole()
	}
	return execute(os.Args[1:], runServer, version, iconPNG, os.Stdin, os.Stdout, os.Stderr, interactive)
}

func execute(args []string, runServer ServerRunner, version string, iconPNG []byte, in io.Reader, out, errOut io.Writer, interactive bool) int {
	cmd, opts, extra, err := parseCLI(args)
	if err != nil {
		fmt.Fprintln(errOut, err)
		printHelp(errOut)
		return 2
	}
	if extra != "" {
		fmt.Fprintln(errOut, fmt.Sprintf("unexpected argument: %s", extra))
		printHelp(errOut)
		return 2
	}
	switch cmd {
	case "help":
		printHelp(out)
		return 0
	case "version":
		fmt.Fprintf(out, "jotxt %s\n", version)
		return 0
	}

	configPath := resolveConfigPath(opts)
	switch cmd {
	case "init":
		return cmdInit(opts, configPath, in, out, errOut, interactive)
	case "update":
		return cmdUpdate(opts, configPath, version, out, errOut)
	case "status":
		return cmdStatus(opts, configPath, version, out, errOut)
	case "stop":
		return cmdStop(opts, configPath, out, errOut)
	case "start":
		return cmdStart(opts, configPath, version, in, out, errOut, interactive, iconPNG)
	case "restart":
		return cmdRestart(opts, configPath, version, in, out, errOut, interactive, iconPNG)
	case "run":
		return cmdRun(opts, configPath, runServer, version, in, out, errOut, interactive, iconPNG)
	default:
		printHelp(out)
		return 2
	}
}

func cmdInit(opts cliOptions, configPath string, in io.Reader, out, errOut io.Writer, interactive bool) int {
	cfg, exists, err := LoadConfig(configPath)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	wopts := WizardOptions{
		Input:       in,
		Output:      out,
		ConfigPath:  configPath,
		Existing:    cfg,
		HasExisting: exists,
		Detect:      DetectRegion,
	}
	var saved Config
	if opts.web || (!interactive && runtime.GOOS == "windows") {
		saved, err = RunWebWizard(wopts)
	} else if interactive {
		saved, err = RunTerminalWizard(wopts)
	} else {
		err = errors.New(text(cfg.Language, "wizard.required"))
	}
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	fmt.Fprintln(out, text(saved.Language, "cmd.initDone"))
	return 0
}

// ensureRuntimeConfig triggers the first-run wizard for commands that need a
// working configuration. Non-interactive Unix invocations keep the historical
// environment-based fallback.
func ensureRuntimeConfig(cmd, configPath string, in io.Reader, out, errOut io.Writer, interactive bool) (Config, bool, int) {
	cfg, exists, err := LoadConfig(configPath)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return Config{}, false, 1
	}
	if exists {
		return cfg, true, 0
	}
	if interactive {
		saved, err := RunTerminalWizard(WizardOptions{
			Input:      in,
			Output:     out,
			ConfigPath: configPath,
			Existing:   cfg,
			Detect:     DetectRegion,
		})
		if err != nil {
			fmt.Fprintln(errOut, err)
			return Config{}, false, 1
		}
		return saved, true, 0
	}
	if runtime.GOOS == "windows" {
		saved, err := RunWebWizard(WizardOptions{
			Output:         out,
			ConfigPath:     configPath,
			Existing:       cfg,
			Detect:         DetectRegion,
			RedirectOnDone: true,
		})
		if err != nil {
			fmt.Fprintln(errOut, err)
			return Config{}, false, 1
		}
		return saved, true, 0
	}
	return FallbackConfig(), false, 0
}

func cmdStart(opts cliOptions, configPath, version string, in io.Reader, out, errOut io.Writer, interactive bool, iconPNG []byte) int {
	cfg, _, code := ensureRuntimeConfig("start", configPath, in, out, errOut, interactive)
	if code != 0 {
		return code
	}
	rt := ResolveRuntime(cfg, configPath, true, opts.addr, opts.db)
	return startDetachedService(rt, cfg, configPath, version, out, errOut)
}

func cmdRestart(opts cliOptions, configPath, version string, in io.Reader, out, errOut io.Writer, interactive bool, iconPNG []byte) int {
	cfg, _, code := ensureRuntimeConfig("restart", configPath, in, out, errOut, interactive)
	if code != 0 {
		return code
	}
	rt := ResolveRuntime(cfg, configPath, true, opts.addr, opts.db)
	lang := cfg.Language
	if _, alive := serviceStatus(rt.DataDir); alive {
		if code := stopRunningService(rt, lang, out, errOut); code != 0 {
			return code
		}
	}
	return startDetachedService(rt, cfg, configPath, version, out, errOut)
}

func withEnv(base []string, overrides map[string]string) []string {
	out := make([]string, 0, len(base)+len(overrides))
	for _, item := range base {
		key, _, _ := strings.Cut(item, "=")
		if _, replaced := overrides[key]; replaced {
			continue
		}
		out = append(out, item)
	}
	for k, v := range overrides {
		out = append(out, k+"="+v)
	}
	return out
}

func startDetachedService(rt RuntimeConfig, cfg Config, configPath, version string, out, errOut io.Writer) int {
	lang := cfg.Language
	if info, alive := serviceStatus(rt.DataDir); alive {
		url := info.URL
		if url == "" {
			url = rt.URL()
		}
		fmt.Fprintln(out, textf(lang, "cmd.already", url, info.PID))
		return 0
	}
	if err := os.MkdirAll(rt.DataDir, 0o750); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	logPath := logFilePath(rt.DataDir)
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		fmt.Fprintln(errOut, textf(lang, "cmd.startFailed", logPath))
		return 1
	}
	defer logFile.Close()

	cmd := exec.Command(exe, "run")
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Stdin = nil
	cmd.Env = withEnv(os.Environ(), map[string]string{
		"JOTXT_CONFIG":       configPath,
		"JOTXT_DATA_DIR":     rt.DataDir,
		"JOTXT_ADDR":         rt.Addr,
		"JOTXT_DB":           rt.DBPath,
		"JOTXT_DAEMON_CHILD": "1",
	})
	fmt.Fprintln(out, text(lang, "cmd.starting"))

	// On Unix/Windows StartDetached detaches the child from the terminal.
	if err := platform.StartDetached(cmd); err != nil {
		fmt.Fprintln(errOut, textf(lang, "cmd.startFailed", logPath))
		return 1
	}
	pid := cmd.Process.Pid
	waitCh := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(waitCh)
	}()

	deadline := time.Now().Add(15 * time.Second)
	healthURL := strings.TrimRight(rt.URL(), "/") + "/api/health"
	client := &http.Client{Timeout: 400 * time.Millisecond}
	for time.Now().Before(deadline) {
		select {
		case <-waitCh:
			fmt.Fprintln(errOut, textf(lang, "cmd.startFailed", logPath))
			return 1
		default:
		}
		resp, healthErr := client.Get(healthURL)
		if healthErr == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK && platform.ProcessAlive(pid) {
				info := serviceInfo{PID: pid, URL: rt.URL(), Addr: rt.Addr, DataDir: rt.DataDir, DBPath: rt.DBPath, StartedAt: time.Now()}
				// The child writes the same pid file; this also covers a very
				// fast first health response before its write completes.
				if existing, readErr := readServiceInfo(rt.DataDir); readErr != nil || !platform.ProcessAlive(existing.PID) {
					_ = writeServiceInfo(rt.DataDir, info)
				}
				fmt.Fprintln(out, textf(lang, "cmd.started", rt.URL(), pid))
				return 0
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Fprintln(errOut, textf(lang, "cmd.startFailed", logPath))
	return 1
}

func stopRunningService(rt RuntimeConfig, lang string, out, errOut io.Writer) int {
	info, alive := serviceStatus(rt.DataDir)
	if !alive {
		_ = os.Remove(pidFilePath(rt.DataDir))
		fmt.Fprintln(out, text(lang, "cmd.notRunning"))
		return 0
	}
	if err := platform.StopProcess(info.PID); err != nil {
		fmt.Fprintln(errOut, textf(lang, "cmd.stopFailed", err))
		return 1
	}
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if !platform.ProcessAlive(info.PID) {
			removeServiceInfo(rt.DataDir, info.PID)
			fmt.Fprintln(out, textf(lang, "cmd.stopped", info.PID))
			return 0
		}
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Fprintln(errOut, textf(lang, "cmd.stopFailed", "process did not exit in time"))
	return 1
}

func cmdStop(opts cliOptions, configPath string, out, errOut io.Writer) int {
	cfg, path, _, err := loadConfigFile(opts)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if path == "" {
		path = configPath
	}
	rt := ResolveRuntime(cfg, path, false, "", "")
	if _, alive := serviceStatus(rt.DataDir); !alive {
		fmt.Fprintln(out, text(cfg.Language, "cmd.notRunning"))
		return 0
	}
	return stopRunningService(rt, cfg.Language, out, errOut)
}

func cmdStatus(opts cliOptions, configPath, version string, out, errOut io.Writer) int {
	cfg, path, _, err := loadConfigFile(opts)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if path == "" {
		path = configPath
	}
	rt := ResolveRuntime(cfg, path, false, "", "")
	lang := cfg.Language
	info, alive := serviceStatus(rt.DataDir)
	state := text(lang, "cmd.stoppedState")
	if alive {
		state = text(lang, "cmd.running")
	}
	fmt.Fprintln(out, textf(lang, "cmd.statusLine", version, state))
	if alive {
		url := info.URL
		if url == "" {
			url = rt.URL()
		}
		fmt.Fprintln(out, fmt.Sprintf("PID: %d", info.PID))
		fmt.Fprintln(out, textf(lang, "cmd.statusURL", url))
	} else {
		fmt.Fprintln(out, textf(lang, "cmd.statusURL", rt.URL()))
	}
	fmt.Fprintln(out, textf(lang, "cmd.statusData", rt.DataDir))
	if _, err := os.Stat(logFilePath(rt.DataDir)); err == nil {
		fmt.Fprintln(out, textf(lang, "cmd.statusLog", logFilePath(rt.DataDir)))
	}
	return 0
}

func cmdRun(opts cliOptions, configPath string, runServer ServerRunner, version string, in io.Reader, out, errOut io.Writer, interactive bool, iconPNG []byte) int {
	cfg, _, code := ensureRuntimeConfig("run", configPath, in, out, errOut, interactive)
	if code != 0 {
		return code
	}
	rt := ResolveRuntime(cfg, configPath, true, opts.addr, opts.db)
	lang := cfg.Language
	if info, alive := serviceStatus(rt.DataDir); alive && info.PID != os.Getpid() {
		url := info.URL
		if url == "" {
			url = rt.URL()
		}
		fmt.Fprintln(out, textf(lang, "cmd.already", url, info.PID))
		return 0
	}
	if err := os.MkdirAll(rt.DataDir, 0o750); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	myPID := os.Getpid()
	info := serviceInfo{PID: myPID, URL: rt.URL(), Addr: rt.Addr, DataDir: rt.DataDir, DBPath: rt.DBPath, StartedAt: time.Now()}
	if err := writeServiceInfo(rt.DataDir, info); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	defer removeServiceInfo(rt.DataDir, myPID)
	if exe, err := os.Executable(); err == nil {
		platform.CleanupOldExecutable(exe)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- runServer(ctx, rt)
	}()

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signalCh)

	if runtime.GOOS == "windows" {
		return runWindowsApp(ctx, cancel, signalCh, errCh, cfg, rt, version, iconPNG, out, errOut)
	}

	select {
	case err := <-errCh:
		cancel()
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	case <-signalCh:
		fmt.Fprintln(out, text(lang, "cmd.interrupted"))
		cancel()
		select {
		case err := <-errCh:
			if err != nil {
				fmt.Fprintln(errOut, err)
				return 1
			}
		case <-time.After(8 * time.Second):
		}
		return 0
	}
}

func cmdUpdate(opts cliOptions, configPath, version string, out, errOut io.Writer) int {
	cfg, path, _, err := loadConfigFile(opts)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if path == "" {
		path = configPath
	}
	lang := cfg.Language
	rt := ResolveRuntime(cfg, path, false, "", "")
	fmt.Fprintln(out, textf(lang, "cmd.updateCheck", version))

	uopts := updater.Options{Current: version, Accelerate: cfg.Accelerate, Mirror: cfg.Mirror}
	ctx := context.Background()
	rel, err := updater.Check(ctx, uopts)
	if err != nil {
		fmt.Fprintln(errOut, textf(lang, "cmd.updateErr", err))
		return 1
	}
	if !updater.IsNewer(rel.Version, version) {
		fmt.Fprintln(out, textf(lang, "cmd.updateLatest", version))
		return 0
	}
	fmt.Fprintln(out, textf(lang, "cmd.updateFound", rel.Version, version))
	if opts.check {
		fmt.Fprintln(out, text(lang, "cmd.checkOnly"))
		return 0
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(errOut, textf(lang, "cmd.updateErr", err))
		return 1
	}
	if resolved, evalErr := filepath.EvalSymlinks(exe); evalErr == nil {
		exe = resolved
	}
	fmt.Fprintln(out, textf(lang, "cmd.updateGet", rel.Asset))
	dir := updater.StagedPathFor(exe)
	staged, err := updater.Download(ctx, uopts, rel, dir)
	if err != nil {
		fmt.Fprintln(errOut, textf(lang, "cmd.updateErr", err))
		return 1
	}
	replaced := false
	defer func() {
		if !replaced {
			_ = os.Remove(staged)
		}
	}()

	_, wasRunning := serviceStatus(rt.DataDir)
	if wasRunning {
		if code := stopRunningService(rt, lang, out, errOut); code != 0 {
			return code
		}
	}
	deferred, err := platform.ReplaceExecutable(exe, staged, wasRunning)
	if err != nil {
		fmt.Fprintln(errOut, textf(lang, "cmd.updateErr", err))
		return 1
	}
	replaced = true
	if deferred {
		fmt.Fprintln(out, textf(lang, "cmd.updateDone", rel.Version))
		fmt.Fprintln(out, text(lang, "cmd.updateStaged"))
		return 0
	}
	platform.CleanupOldExecutable(exe)
	if wasRunning {
		fmt.Fprintln(out, text(lang, "cmd.updateRestart"))
		// Reload the config so a new version sees any newly supported fields.
		newCfg, _, loadErr := LoadConfig(path)
		if loadErr != nil || newCfg.Language == "" {
			newCfg = cfg
		}
		newRt := ResolveRuntime(newCfg, path, true, "", "")
		code := startDetachedService(newRt, newCfg, path, rel.Version, out, errOut)
		if code != 0 {
			return code
		}
	}
	fmt.Fprintln(out, textf(lang, "cmd.updateDone", rel.Version))
	return 0
}

func printHelp(out io.Writer) {
	fmt.Fprint(out, `JOTXT — self-hosted notes workspace

Usage:
  jotxt [command] [options]

Commands:
  (none), run         Run JOTXT in the foreground (Windows: tray + server)
  start               Start JOTXT in the background
  stop                Stop the running background JOTXT process
  restart             Stop and start JOTXT
  status              Show process status, URL, data folder and log path
  init                Re-run the setup wizard (writes ~/jotxt.conf)
  update              Check for a new release and update the binary
  update --check      Only check whether a new version exists
  version             Print the installed version
  help                Show this help

Legacy options:
  -addr ADDR          HTTP listen address (overrides config port)
  -db PATH            SQLite database path
  -config PATH        Use a different config file (default ~/jotxt.conf)

Environment:
  JOTXT_CONFIG        Config file path (default ~/jotxt.conf)
  JOTXT_DATA_DIR      Override the data folder
  JOTXT_ADDR          Override the listen address
  JOTXT_DB            Override the SQLite database path
  JOTXT_REGION        Force CN or GLOBAL region detection
  JOTXT_REPO          GitHub repository for release checks
  JOTXT_RELEASE_BASE_URL  Direct binary download base URL
  JOTXT_NONINTERACTIVE  Skip the interactive setup wizard (Docker/CI)
  JOTXT_VERSION       (installer) release tag to install

First run: run 'jotxt' and follow the language-first setup guide. On Windows
the setup page opens in the browser and a desktop shortcut plus tray icon are
created automatically.
`)
}

// runWindowsApp is implemented separately for Windows and non-Windows builds.
func runTrayUpdate(cfg Config, rt RuntimeConfig, version string) (string, string, bool) {
	lang := cfg.Language
	uopts := updater.Options{Current: version, Accelerate: cfg.Accelerate, Mirror: cfg.Mirror}
	ctx := context.Background()
	rel, err := updater.Check(ctx, uopts)
	if err != nil {
		return "JOTXT", textf(lang, "tray.updateFail", err), false
	}
	if !updater.IsNewer(rel.Version, version) {
		return "JOTXT", textf(lang, "tray.upToDate", version), false
	}
	exe, err := os.Executable()
	if err != nil {
		return "JOTXT", textf(lang, "tray.updateFail", err), false
	}
	if resolved, evalErr := filepath.EvalSymlinks(exe); evalErr == nil {
		exe = resolved
	}
	staged, err := updater.Download(ctx, uopts, rel, updater.StagedPathFor(exe))
	if err != nil {
		return "JOTXT", textf(lang, "tray.updateFail", err), false
	}
	deferred, err := platform.ReplaceExecutable(exe, staged, true)
	if err != nil {
		_ = os.Remove(staged)
		return "JOTXT", textf(lang, "tray.updateFail", err), false
	}
	if !deferred {
		if err := platform.ScheduleRestartAfterExit(exe); err != nil {
			return "JOTXT", textf(lang, "tray.restart", rel.Version), false
		}
	}
	return "JOTXT", textf(lang, "tray.updated", rel.Version), true
}
