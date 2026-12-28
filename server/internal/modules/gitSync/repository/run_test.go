package repository

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"server/internal/modules/gitSync/model"
)

// Отменённый git должен успеть убрать index.lock. Фильтр clean держит `git add` с уже взятой блокировкой
func TestCancelledGitRemovesIndexLock(t *testing.T) {
	directory := t.TempDir()
	for _, arguments := range [][]string{{"init", "-q"}, {"config", "filter.slow.clean", "sleep 3; cat"}} {
		command := exec.Command("git", arguments...)
		command.Dir = directory
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, output)
		}
	}
	for name, body := range map[string]string{".gitattributes": "*.md filter=slow\n", "a.md": "x"} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	lock := filepath.Join(directory, ".git", "index.lock")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repository := NewGitSyncRepository(model.Config{Directory: directory, Remote: "origin", Branch: "main", AuthorName: "t", AuthorEmail: "t@t"})
	done := make(chan error, 1)
	go func() {
		_, err := repository.run(ctx, "add", "-A")
		done <- err
	}()

	// Ждём, пока git возьмёт блокировку, и обрываем его
	for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Lstat(lock); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("git did not take the lock")
		}
	}
	cancel()
	if err := <-done; err == nil {
		t.Fatal("expected cancellation error")
	}
	if _, err := os.Lstat(lock); !os.IsNotExist(err) {
		t.Fatalf("lock left after cancel: %v", err)
	}
}
