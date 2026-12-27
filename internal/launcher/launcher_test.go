package launcher

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSelectWindowsPrefersEdgeAppMode(t *testing.T) {
	edge := filepath.Join(`C:\Program Files (x86)`, "Microsoft", "Edge", "Application", "msedge.exe")
	chrome := filepath.Join(`C:\Program Files`, "Google", "Chrome", "Application", "chrome.exe")
	host := Host{
		GOOS: "windows",
		Getenv: func(key string) string {
			switch key {
			case "ProgramFiles(x86)":
				return `C:\Program Files (x86)`
			case "ProgramFiles":
				return `C:\Program Files`
			case "LOCALAPPDATA":
				return `C:\Users\pilot\AppData\Local`
			default:
				return ""
			}
		},
		Exists: func(path string) bool {
			return path == edge || path == chrome
		},
		LookPath: func(string) (string, error) { return "", errNotFound },
	}

	cmd, err := host.Select(Options{
		URL:         "http://127.0.0.1:54321",
		UserDataDir: `C:\Users\pilot\AppData\Local\StarTyping\browser-profile`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Mode != ModeApp || cmd.Path != edge {
		t.Fatalf("%+v", cmd)
	}
	joined := strings.Join(cmd.Args, " ")
	if !strings.Contains(joined, "--app=http://127.0.0.1:54321") {
		t.Fatalf("args %v", cmd.Args)
	}
	if !strings.Contains(joined, `--user-data-dir=C:\Users\pilot\AppData\Local\StarTyping\browser-profile`) {
		t.Fatalf("args %v", cmd.Args)
	}
}

func TestSelectWindowsFallsBackToChromeThenSystemBrowser(t *testing.T) {
	chrome := filepath.Join(`C:\Program Files`, "Google", "Chrome", "Application", "chrome.exe")
	host := Host{
		GOOS: "windows",
		Getenv: func(key string) string {
			if key == "ProgramFiles" {
				return `C:\Program Files`
			}
			return ""
		},
		Exists:   func(path string) bool { return path == chrome },
		LookPath: func(string) (string, error) { return "", errNotFound },
	}
	cmd, err := host.Select(Options{URL: "http://127.0.0.1:9"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Mode != ModeApp || cmd.Path != chrome {
		t.Fatalf("chrome fallback: %+v", cmd)
	}

	host.Exists = func(string) bool { return false }
	cmd, err = host.Select(Options{URL: "http://127.0.0.1:9"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Mode != ModeSystem || cmd.Path != "cmd" {
		t.Fatalf("system fallback: %+v", cmd)
	}
	if len(cmd.Args) < 4 || cmd.Args[0] != "/c" || cmd.Args[1] != "start" || cmd.Args[3] != "http://127.0.0.1:9" {
		t.Fatalf("system args %v", cmd.Args)
	}
}

func TestSelectLinuxPrefersChromiumAppMode(t *testing.T) {
	host := Host{
		GOOS: "linux",
		LookPath: func(name string) (string, error) {
			if name == "chromium" {
				return "/usr/bin/chromium", nil
			}
			return "", errNotFound
		},
		Exists: func(string) bool { return false },
		Getenv: func(string) string { return "" },
	}
	cmd, err := host.Select(Options{
		URL:         "http://127.0.0.1:40000",
		UserDataDir: "/tmp/star-typing-profile",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Mode != ModeApp || cmd.Path != "/usr/bin/chromium" {
		t.Fatalf("%+v", cmd)
	}
	if cmd.Args[len(cmd.Args)-1] != "--app=http://127.0.0.1:40000" {
		t.Fatalf("args %v", cmd.Args)
	}
}

func TestSelectLinuxFallsBackToXDGOpen(t *testing.T) {
	host := Host{
		GOOS:     "linux",
		LookPath: func(string) (string, error) { return "", errNotFound },
		Exists:   func(string) bool { return false },
		Getenv:   func(string) string { return "" },
	}
	cmd, err := host.Select(Options{URL: "http://127.0.0.1:1"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Mode != ModeSystem || cmd.Path != "xdg-open" || cmd.Args[0] != "http://127.0.0.1:1" {
		t.Fatalf("%+v", cmd)
	}
}

func TestSelectDarwinFallsBackToOpen(t *testing.T) {
	host := Host{
		GOOS:     "darwin",
		LookPath: func(string) (string, error) { return "", errNotFound },
		Exists:   func(string) bool { return false },
		Getenv:   func(string) string { return "" },
	}
	cmd, err := host.Select(Options{URL: "http://127.0.0.1:2"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Mode != ModeSystem || cmd.Path != "open" {
		t.Fatalf("%+v", cmd)
	}
}

func TestSelectNoBrowser(t *testing.T) {
	cmd, err := DefaultHost().Select(Options{URL: "http://127.0.0.1:3", NoBrowser: true})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Mode != ModeNone || cmd.Path != "" {
		t.Fatalf("%+v", cmd)
	}
}

type notFoundError struct{}

func (notFoundError) Error() string { return "not found" }

var errNotFound = notFoundError{}
