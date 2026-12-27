// Package config собирает настройки десктопной оболочки из флагов и окружения.
package config

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const defaultListen = "127.0.0.1:0"

// HomePort — обычный порт окна. Браузер хранит язык, вид интерфейса и место в книге отдельно для каждого
// порта: со случайным портом программа забывала их при каждом запуске.
const HomePort = "127.0.0.1:18095"

// Config — параметры локального офлайн-приложения.
type Config struct {
	Listen     string
	Database   string
	DataDir    string
	WebDir     string
	MobileDir  string
	DesktopDir string
	NoBrowser  bool
}

// Parse читает флаги командной строки. Флаг важнее переменной окружения.
func Parse(args []string, stderr io.Writer) (Config, error) {
	fs := flag.NewFlagSet("startyping-desktop", flag.ContinueOnError)
	if stderr != nil {
		fs.SetOutput(stderr)
	}
	listen := fs.String("listen", "", "адрес HTTP (по умолчанию LISTEN или 127.0.0.1:0)")
	db := fs.String("db", "", "файл SQLite (по умолчанию DATABASE или DATA_DIR/star_typing.db)")
	dataDir := fs.String("data-dir", "", "каталог данных (по умолчанию DATA_DIR или пользовательский каталог)")
	webDir := fs.String("web-dir", "", "каталог веб-сборки (WEB_DIR)")
	mobileDir := fs.String("mobile-dir", "", "каталог модуля MyLingoStar (MOBILE_MODULE_DIR)")
	desktopDir := fs.String("desktop-dir", "", "профили My_Stamina (DESKTOP_DATA_DIR)")
	noBrowser := fs.Bool("no-browser", false, "не открывать окно и браузер")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() != 0 {
		return Config{}, fmt.Errorf("лишние аргументы: %s", strings.Join(fs.Args(), " "))
	}

	cfg := Config{
		Listen:     firstNonEmpty(*listen, os.Getenv("LISTEN"), homeListen()),
		DataDir:    firstNonEmpty(*dataDir, os.Getenv("DATA_DIR")),
		WebDir:     firstNonEmpty(*webDir, os.Getenv("WEB_DIR")),
		MobileDir:  firstNonEmpty(*mobileDir, os.Getenv("MOBILE_MODULE_DIR")),
		DesktopDir: firstNonEmpty(*desktopDir, os.Getenv("DESKTOP_DATA_DIR")),
		NoBrowser:  *noBrowser,
	}
	if cfg.DataDir == "" {
		dir, err := UserDataDir()
		if err != nil {
			return Config{}, err
		}
		cfg.DataDir = dir
	}
	cfg.DataDir = filepath.Clean(cfg.DataDir)
	cfg.Database = firstNonEmpty(*db, os.Getenv("DATABASE"), filepath.Join(cfg.DataDir, "star_typing.db"))
	cfg.Database = filepath.Clean(cfg.Database)
	cfg.Listen = firstListen(cfg.Listen)
	return cfg, nil
}

// homeListen — обычный порт, а если он занят, любой свободный.
func homeListen() string {
	l, err := net.Listen("tcp", HomePort)
	if err != nil {
		return defaultListen
	}
	_ = l.Close()
	return HomePort
}

// UserDataDir — пользовательский каталог данных Star Typing.
func UserDataDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		if local := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); local != "" {
			return filepath.Join(local, "StarTyping"), nil
		}
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "StarTyping"), nil
	}
	if xdg := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); xdg != "" {
		return filepath.Join(xdg, "star-typing"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "star-typing"), nil
}

func firstListen(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, ','); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	if s == "" {
		return defaultListen
	}
	return s
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}
