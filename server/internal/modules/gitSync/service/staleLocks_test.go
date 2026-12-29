package service

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	dto "github.com/prometheus/client_model/go"
)

// lastSuccess возвращает текущее значение метрики
func lastSuccess(t *testing.T) float64 {
	t.Helper()
	metric := new(dto.Metric)
	if err := lastSuccessTimestamp.Write(metric); err != nil {
		t.Fatal(err)
	}
	return metric.GetGauge().GetValue()
}

// prepareLock создаёт index.lock заданного возраста и правку, которую пора коммитить
func prepareLock(t *testing.T, server string, age time.Duration) string {
	t.Helper()
	write(t, server, "s.md", "server")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(server, "s.md"), old, old); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(server, ".git", "index.lock")
	write(t, filepath.Dir(lock), "index.lock", "")
	moment := time.Now().Add(-age)
	if err := os.Chtimes(lock, moment, moment); err != nil {
		t.Fatal(err)
	}
	return lock
}

func TestWorkerRemovesStaleLock(t *testing.T) {
	r, bare, server, _ := setup(t)
	lock := prepareLock(t, server, time.Hour)
	lastSuccessTimestamp.Set(0)
	if err := r.worker(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(lock); !os.IsNotExist(err) {
		t.Fatalf("lock left: %v", err)
	}
	if got := run(t, bare, "log", "-1", "--format=%s", "main"); !strings.HasPrefix(got, "auto:") {
		t.Fatalf("remote head %q", got)
	}
	if lastSuccess(t) == 0 {
		t.Fatal("success not recorded")
	}
}

func TestWorkerKeepsFreshLock(t *testing.T) {
	r, _, server, _ := setup(t)
	lock := prepareLock(t, server, time.Minute)
	lastSuccessTimestamp.Set(0)
	_ = r.worker(context.Background())
	if _, err := os.Lstat(lock); err != nil {
		t.Fatalf("fresh lock removed: %v", err)
	}
	if lastSuccess(t) != 0 {
		t.Fatal("failed commit recorded as success")
	}
}
