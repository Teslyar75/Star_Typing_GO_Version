package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWaitProfile(t *testing.T) {
	old := profilePoll
	profilePoll = 10 * time.Millisecond
	defer func() { profilePoll = old }()

	dir := t.TempDir()
	lock := filepath.Join(dir, "lockfile")
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	done := make(chan struct{})
	go func() { waitProfile(ctx, dir); close(done) }()
	select {
	case <-done:
		t.Fatal("вышли, хотя окно открыто")
	case <-time.After(60 * time.Millisecond):
	}
	_ = os.Remove(lock)
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("окно закрыто, а программа работает")
	}
}
