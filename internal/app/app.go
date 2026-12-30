// Package app поднимает локальный сервер Star Typing и открывает окно приложения.
package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Teslyar75/Go_Web_Star_Typing/pkg/desktop"
	"github.com/Teslyar75/Star_Typing_GO_Version/internal/config"
	"github.com/Teslyar75/Star_Typing_GO_Version/internal/launcher"
)

const windowAlive = 3 * time.Second

// ReadyFunc вызывается после старта сервера, до открытия окна.
type ReadyFunc func(url, database string)

// Run стартует офлайн-сервер, при необходимости открывает UI и ждёт отмены ctx
// либо закрытия окна приложения.
func Run(ctx context.Context, cfg config.Config, ready ReadyFunc) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return err
	}
	if dir := filepath.Dir(cfg.Database); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
	}

	note := cfg.Database + ".running"
	if url := running(note); url != "" { // вторая копия не нужна: показываем уже открытую
		fmt.Printf("Star Typing уже работает: %s\n", url)
		if ready != nil {
			ready(url, cfg.Database)
		}
		_, err := launcher.Open(launcher.Options{URL: url, UserDataDir: filepath.Join(cfg.DataDir, "browser-profile"), NoBrowser: cfg.NoBrowser})
		return err
	}

	srv, err := desktop.Start(ctx, desktop.Options{
		Database:   cfg.Database,
		DataDir:    cfg.DataDir,
		WebDir:     cfg.WebDir,
		MobileDir:  cfg.MobileDir,
		DesktopDir: cfg.DesktopDir,
		Listen:     cfg.Listen,
	})
	if err != nil {
		return err
	}
	defer func() {
		quiet, done := context.WithTimeout(context.Background(), 15*time.Second)
		defer done()
		_ = srv.Shutdown(quiet)
	}()

	url := srv.URL()
	if err := os.WriteFile(note, []byte(url+"\n"), 0o600); err == nil {
		defer os.Remove(note)
	}
	slog.Info("Star Typing desktop", "url", url, "db", cfg.Database)
	fmt.Printf("Star Typing: %s\n", url)
	fmt.Printf("База: %s\n", cfg.Database)
	if ready != nil {
		ready(url, cfg.Database)
	}

	profile := filepath.Join(cfg.DataDir, "browser-profile")
	session, err := launcher.Open(launcher.Options{
		URL:         url,
		UserDataDir: profile,
		NoBrowser:   cfg.NoBrowser,
	})
	if err != nil {
		slog.Error("не удалось открыть окно", "err", err)
		fmt.Fprintf(os.Stderr, "Не удалось открыть окно: %v\nОткройте адрес вручную: %s\n", err, url)
	}

	waitForStop(ctx, session, profile)
	quiet, done := context.WithTimeout(context.Background(), 15*time.Second)
	defer done()
	return srv.Shutdown(quiet)
}

// running — адрес программы, которая уже открыла эту базу, или пустая строка.
// Она оставляет его рядом с базой; файл мог остаться после сбоя, поэтому адрес проверяем.
func running(note string) string {
	raw, err := os.ReadFile(note)
	url := strings.TrimSpace(string(raw))
	if err != nil || !strings.HasPrefix(url, "http://127.0.0.1:") {
		return ""
	}
	client := http.Client{Timeout: 2 * time.Second}
	res, err := client.Get(url + "/api/tts/voices") // так отвечает только Star Typing
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	head, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode != http.StatusOK || !strings.Contains(string(head), "ru-RU-DmitryNeural") {
		return ""
	}
	return url
}

func waitForStop(ctx context.Context, session *launcher.Session, profile string) {
	if session == nil || session.Mode != launcher.ModeApp || session.Cmd == nil {
		<-ctx.Done()
		return
	}
	done := make(chan struct{})
	started := time.Now()
	go func() {
		_ = session.Wait()
		close(done)
	}()
	select {
	case <-ctx.Done():
	case <-done:
		if time.Since(started) < windowAlive {
			waitProfile(ctx, profile)
		}
	}
}

// Как часто проверять, что браузер с профилем программы ещё открыт.
var profilePoll = 2 * time.Second

// waitProfile ждёт, пока закроется уже работавший браузер, которому досталось наше окно:
// запущенный процесс в этом случае выходит сразу, и без проверки программа оставалась жить без окна.
// Браузер держит в профиле файл lockfile (Windows) или SingletonLock (Linux, macOS).
func waitProfile(ctx context.Context, profile string) {
	open := func() bool {
		for _, name := range []string{"lockfile", "SingletonLock"} {
			if _, err := os.Lstat(filepath.Join(profile, name)); !os.IsNotExist(err) {
				return true
			}
		}
		return false
	}
	if !open() { // окно не появилось: адрес можно открыть вручную
		<-ctx.Done()
		return
	}
	tick := time.NewTicker(profilePoll)
	defer tick.Stop()
	for open() {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
