package config

import (
	"net"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseDefaultsEphemeralPortAndUserDB(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	t.Setenv("DATABASE", "")
	t.Setenv("LISTEN", "")
	t.Setenv("WEB_DIR", "")
	t.Setenv("MOBILE_MODULE_DIR", "")
	t.Setenv("DESKTOP_DATA_DIR", "")

	cfg, err := Parse(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != HomePort && cfg.Listen != "127.0.0.1:0" {
		t.Fatalf("listen %q", cfg.Listen)
	}
	if cfg.DataDir != dir {
		t.Fatalf("data dir %q", cfg.DataDir)
	}
	if cfg.Database != filepath.Join(dir, "star_typing.db") {
		t.Fatalf("database %q", cfg.Database)
	}
	if cfg.NoBrowser {
		t.Fatal("browser should stay enabled by default")
	}
}

func TestParseFlagsOverrideEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", filepath.Join(dir, "env-data"))
	t.Setenv("DATABASE", filepath.Join(dir, "env.db"))
	t.Setenv("LISTEN", "127.0.0.1:8090")
	t.Setenv("WEB_DIR", filepath.Join(dir, "web-env"))
	t.Setenv("MOBILE_MODULE_DIR", filepath.Join(dir, "mobile-env"))
	t.Setenv("DESKTOP_DATA_DIR", filepath.Join(dir, "stamina-env"))

	db := filepath.Join(dir, "flag.db")
	cfg, err := Parse([]string{
		"--listen", "127.0.0.1:0",
		"--db", db,
		"--data-dir", dir,
		"--web-dir", filepath.Join(dir, "web"),
		"--mobile-dir", filepath.Join(dir, "mobile"),
		"--desktop-dir", filepath.Join(dir, "stamina"),
		"--no-browser",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != "127.0.0.1:0" || cfg.Database != db || cfg.DataDir != dir {
		t.Fatalf("%+v", cfg)
	}
	if cfg.WebDir != filepath.Join(dir, "web") || cfg.MobileDir != filepath.Join(dir, "mobile") {
		t.Fatalf("%+v", cfg)
	}
	if cfg.DesktopDir != filepath.Join(dir, "stamina") || !cfg.NoBrowser {
		t.Fatalf("%+v", cfg)
	}
}

func TestParseReadsEnvWhenFlagsOmitted(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "shared.db")
	t.Setenv("DATA_DIR", dir)
	t.Setenv("DATABASE", db)
	t.Setenv("LISTEN", "127.0.0.1:18090,127.0.0.1:18091")
	t.Setenv("WEB_DIR", filepath.Join(dir, "web"))
	t.Setenv("MOBILE_MODULE_DIR", filepath.Join(dir, "mobile"))
	t.Setenv("DESKTOP_DATA_DIR", filepath.Join(dir, "My_Stamina"))

	cfg, err := Parse(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != "127.0.0.1:18090" {
		t.Fatalf("listen %q", cfg.Listen)
	}
	if cfg.Database != db || cfg.DesktopDir != filepath.Join(dir, "My_Stamina") {
		t.Fatalf("%+v", cfg)
	}
	if cfg.WebDir != filepath.Join(dir, "web") || cfg.MobileDir != filepath.Join(dir, "mobile") {
		t.Fatalf("%+v", cfg)
	}
}

func TestUserDataDirUsesPlatformLocation(t *testing.T) {
	t.Setenv("DATA_DIR", "")
	switch runtime.GOOS {
	case "windows":
		local := t.TempDir()
		t.Setenv("LOCALAPPDATA", local)
		got, err := UserDataDir()
		if err != nil {
			t.Fatal(err)
		}
		if got != filepath.Join(local, "StarTyping") {
			t.Fatalf("%q", got)
		}
	case "darwin":
		home := t.TempDir()
		t.Setenv("HOME", home)
		got, err := UserDataDir()
		if err != nil {
			t.Fatal(err)
		}
		if got != filepath.Join(home, "Library", "Application Support", "StarTyping") {
			t.Fatalf("%q", got)
		}
	default:
		xdg := t.TempDir()
		t.Setenv("XDG_DATA_HOME", xdg)
		got, err := UserDataDir()
		if err != nil {
			t.Fatal(err)
		}
		if got != filepath.Join(xdg, "star-typing") {
			t.Fatalf("%q", got)
		}
	}
}

func TestBusyHomePortFallsBackToFree(t *testing.T) {
	l, err := net.Listen("tcp", HomePort)
	if err != nil {
		t.Skip("порт уже занят открытой программой")
	}
	defer l.Close()
	t.Setenv("LISTEN", "")
	cfg, err := Parse([]string{"--data-dir", t.TempDir()}, nil)
	if err != nil || cfg.Listen != "127.0.0.1:0" {
		t.Fatalf("%v %q", err, cfg.Listen)
	}
}
