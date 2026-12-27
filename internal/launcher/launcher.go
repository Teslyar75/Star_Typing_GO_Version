// Package launcher открывает локальный UI Star Typing в окне приложения
// без CGO: Chromium/Edge/Chrome в режиме --app, иначе системный браузер.
package launcher

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	ModeNone   = "none"
	ModeApp    = "app"
	ModeSystem = "system"
)

// Command — выбранная команда запуска окна или браузера.
type Command struct {
	Path string
	Args []string
	Mode string
}

// Options задаёт URL локального сервера и каталог профиля окна.
type Options struct {
	URL         string
	UserDataDir string
	NoBrowser   bool
}

// Session — уже запущенный процесс окна или системного открывателя.
type Session struct {
	Cmd  *exec.Cmd
	Mode string
}

// Host описывает поиск браузеров на текущей машине. Поля можно подменить в тестах.
type Host struct {
	GOOS     string
	LookPath func(string) (string, error)
	Exists   func(string) bool
	Getenv   func(string) string
}

// DefaultHost использует PATH, файловую систему и окружение процесса.
func DefaultHost() Host {
	return Host{
		GOOS:     runtime.GOOS,
		LookPath: exec.LookPath,
		Exists:   fileExists,
		Getenv:   os.Getenv,
	}
}

// Select выбирает команду запуска для url. Ничего не стартует.
func Select(opts Options) (Command, error) {
	return DefaultHost().Select(opts)
}

// Select выбирает команду на заданном Host.
func (h Host) Select(opts Options) (Command, error) {
	h = h.withDefaults()
	if opts.NoBrowser {
		return Command{Mode: ModeNone}, nil
	}
	url := strings.TrimSpace(opts.URL)
	if url == "" {
		return Command{}, fmt.Errorf("пустой адрес интерфейса")
	}
	if bin := h.findAppBrowser(); bin != "" {
		return Command{
			Path: bin,
			Args: appArgs(url, opts.UserDataDir),
			Mode: ModeApp,
		}, nil
	}
	return h.systemCommand(url), nil
}

// Open выбирает команду и запускает её. При NoBrowser возвращает пустую сессию.
func Open(opts Options) (*Session, error) {
	cmd, err := Select(opts)
	if err != nil {
		return nil, err
	}
	if cmd.Mode == ModeNone {
		return &Session{Mode: ModeNone}, nil
	}
	if opts.UserDataDir != "" && cmd.Mode == ModeApp {
		if err := os.MkdirAll(opts.UserDataDir, 0o700); err != nil {
			return nil, err
		}
	}
	c := exec.Command(cmd.Path, cmd.Args...)
	c.Stdout = nil
	c.Stderr = nil
	if err := c.Start(); err != nil {
		if cmd.Mode == ModeApp {
			fallback := DefaultHost().systemCommand(opts.URL)
			c = exec.Command(fallback.Path, fallback.Args...)
			if err2 := c.Start(); err2 != nil {
				return nil, fmt.Errorf("не удалось открыть интерфейс: %v; запасной запуск: %w", err, err2)
			}
			return &Session{Cmd: c, Mode: ModeSystem}, nil
		}
		return nil, fmt.Errorf("не удалось открыть интерфейс: %w", err)
	}
	return &Session{Cmd: c, Mode: cmd.Mode}, nil
}

// Wait ждёт завершения процесса окна. Для системного открывателя возвращается сразу после старта.
func (s *Session) Wait() error {
	if s == nil || s.Cmd == nil {
		return nil
	}
	return s.Cmd.Wait()
}

func (h Host) withDefaults() Host {
	if h.GOOS == "" {
		h.GOOS = runtime.GOOS
	}
	if h.LookPath == nil {
		h.LookPath = exec.LookPath
	}
	if h.Exists == nil {
		h.Exists = fileExists
	}
	if h.Getenv == nil {
		h.Getenv = os.Getenv
	}
	return h
}

func (h Host) findAppBrowser() string {
	for _, candidate := range h.appCandidates() {
		if candidate == "" {
			continue
		}
		if filepath.IsAbs(candidate) || strings.ContainsAny(candidate, `/\`) {
			if h.Exists(candidate) {
				return candidate
			}
			continue
		}
		if path, err := h.LookPath(candidate); err == nil && path != "" {
			return path
		}
	}
	return ""
}

func (h Host) appCandidates() []string {
	switch h.GOOS {
	case "windows":
		return windowsAppCandidates(h.Getenv)
	case "darwin":
		return []string{
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"microsoft-edge",
			"google-chrome",
			"chromium",
		}
	default:
		return []string{
			"microsoft-edge",
			"microsoft-edge-stable",
			"google-chrome",
			"google-chrome-stable",
			"chromium",
			"chromium-browser",
			"chrome",
		}
	}
}

func windowsAppCandidates(getenv func(string) string) []string {
	local := getenv("LOCALAPPDATA")
	pf := getenv("ProgramFiles")
	pfx86 := getenv("ProgramFiles(x86)")
	var out []string
	add := func(parts ...string) {
		if parts[0] == "" {
			return
		}
		out = append(out, filepath.Join(parts...))
	}
	add(pfx86, "Microsoft", "Edge", "Application", "msedge.exe")
	add(pf, "Microsoft", "Edge", "Application", "msedge.exe")
	add(local, "Microsoft", "Edge", "Application", "msedge.exe")
	out = append(out, "msedge")
	add(pf, "Google", "Chrome", "Application", "chrome.exe")
	add(pfx86, "Google", "Chrome", "Application", "chrome.exe")
	add(local, "Google", "Chrome", "Application", "chrome.exe")
	out = append(out, "chrome")
	return out
}

func (h Host) systemCommand(url string) Command {
	switch h.GOOS {
	case "windows":
		return Command{Path: "cmd", Args: []string{"/c", "start", "", url}, Mode: ModeSystem}
	case "darwin":
		return Command{Path: "open", Args: []string{url}, Mode: ModeSystem}
	default:
		return Command{Path: "xdg-open", Args: []string{url}, Mode: ModeSystem}
	}
}

func appArgs(url, userDataDir string) []string {
	args := []string{
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-features=Translate",
	}
	if userDataDir != "" {
		args = append(args, "--user-data-dir="+userDataDir)
	}
	args = append(args, "--app="+url)
	return args
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
