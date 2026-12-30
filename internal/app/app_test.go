package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Teslyar75/Go_Web_Star_Typing/pkg/desktop"
	"github.com/Teslyar75/Star_Typing_GO_Version/internal/app"
	"github.com/Teslyar75/Star_Typing_GO_Version/internal/config"
)

func TestDesktopStartServesAPIAndShutsDown(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv, err := desktop.Start(ctx, desktop.Options{
		DataDir:     dir,
		Database:    filepath.Join(dir, "star_typing.db"),
		TTSCacheDir: filepath.Join(dir, "tts"),
		Listen:      "127.0.0.1:0",
		NoLimits:    true,
		Secret:      []byte("01234567890123456789012345678901xx"),
	})
	if err != nil {
		t.Fatal(err)
	}

	base := srv.URL()
	if !strings.HasPrefix(base, "http://127.0.0.1:") || strings.HasSuffix(base, ":0") {
		t.Fatalf("url %q", base)
	}

	client := &http.Client{Timeout: 8 * time.Second}
	mustGET(t, client, base+"/healthz")
	mustGET(t, client, base+"/api/languages")
	mustGET(t, client, base+"/api/pilots/roster")

	token := registerPilot(t, client, base, "DeskPilot", "1234")
	textID := createText(t, client, base, token)
	mustGETAuth(t, client, base+"/api/texts/"+textID, token)
	mustGETAuth(t, client, base+"/api/library", token)

	quiet, done := context.WithTimeout(context.Background(), 5*time.Second)
	defer done()
	if err := srv.Shutdown(quiet); err != nil {
		t.Fatal(err)
	}
	if err := srv.Shutdown(quiet); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Get(base + "/healthz"); err == nil {
		t.Fatal("server still accepted requests after shutdown")
	}
}

func TestRunHeadlessGracefulShutdown(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ready := make(chan string, 1)
	errc := make(chan error, 1)
	go func() {
		errc <- app.Run(ctx, config.Config{
			Listen:    "127.0.0.1:0",
			DataDir:   dir,
			Database:  filepath.Join(dir, "star_typing.db"),
			NoBrowser: true,
		}, func(url, database string) {
			ready <- url
		})
	}()

	var base string
	select {
	case base = <-ready:
	case err := <-errc:
		t.Fatalf("run exited early: %v", err)
	case <-time.After(20 * time.Second):
		t.Fatal("server did not become ready")
	}
	if !strings.HasPrefix(base, "http://127.0.0.1:") || strings.HasSuffix(base, ":0") {
		t.Fatalf("url %q", base)
	}

	client := &http.Client{Timeout: 8 * time.Second}
	mustGET(t, client, base+"/healthz")
	mustGET(t, client, base+"/api/pilots/roster")
	mustGET(t, client, base+"/api/languages")

	token := registerPilot(t, client, base, "Headless", "1234")
	textID := createText(t, client, base, token)
	mustGETAuth(t, client, base+"/api/texts/"+textID, token)

	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("graceful shutdown timed out")
	}
	if _, err := client.Get(base + "/healthz"); err == nil {
		t.Fatal("server still accepted requests after shutdown")
	}
}

func mustGET(t *testing.T, client *http.Client, url string) {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d %s", url, resp.StatusCode, body)
	}
}

func mustGETAuth(t *testing.T, client *http.Client, url, token string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d %s", url, resp.StatusCode, body)
	}
}

func registerPilot(t *testing.T, client *http.Client, base, callsign, pin string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"callsign": callsign, "pin": pin})
	resp, err := client.Post(base+"/api/pilots/register", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("register: %d %s", resp.StatusCode, raw)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	tok, _ := out["token"].(string)
	if tok == "" {
		t.Fatalf("no token: %s", raw)
	}
	mustGET(t, client, base+"/api/pilots/roster")
	return tok
}

func createText(t *testing.T, client *http.Client, base, token string) string {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{
		"title":   "Desktop",
		"lang":    "en",
		"content": "Hello from the offline desktop shell.",
	})
	req, err := http.NewRequest(http.MethodPost, base+"/api/texts", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create text: %d %s", resp.StatusCode, raw)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	switch id := out["id"].(type) {
	case float64:
		return strings.TrimSuffix(strings.TrimSuffix(jsonNumber(id), ".0"), ".")
	case string:
		if id == "" {
			t.Fatalf("empty text id: %s", raw)
		}
		return id
	default:
		t.Fatalf("text id: %s", raw)
		return ""
	}
}

func jsonNumber(n float64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestSecondStartShowsTheFirstProgram(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Listen: "127.0.0.1:0", DataDir: dir, Database: filepath.Join(dir, "star_typing.db"), NoBrowser: true}
	ctx, stop := context.WithCancel(context.Background())
	first := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, cfg, func(url, _ string) { first <- url }) }()
	url := <-first

	second := ""
	if err := app.Run(context.Background(), cfg, func(u, _ string) { second = u }); err != nil {
		t.Fatal(err)
	}
	if second != url {
		t.Fatalf("вторая копия открыла %q, а работает %q", second, url)
	}
	stop()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cfg.Database + ".running"); !os.IsNotExist(err) {
		t.Fatal("после остановки адрес не убран")
	}
}
