package service

import (
	"context"
	"pkg/log"
	"pkg/panicRecover"
	"strings"
	"time"
)

// Run периодически страхует незакоммиченное и синхронизирует клон
func (s *GitSyncService) Run(ctx context.Context) {
	ticker := time.NewTicker(s.syncInterval)
	defer ticker.Stop()
	for {
		if err := s.worker(ctx); err != nil {
			log.LogError(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// worker выполняет один проход синхронизации
func (s *GitSyncService) worker(ctx context.Context) error {
	defer panicRecover.PanicRecover(func(err error) {
		log.Error(err)
	})

	return s.WithinWriteLock(func() error {
		now := time.Now()

		// Брошенная блокировка останавливает все коммиты, пока её не уберут
		removed, err := s.gitSyncRepository.RemoveStaleLocks(now)
		if err != nil {
			log.LogError(err)
		}
		if len(removed) > 0 {
			log.Warning("удалены брошенные блокировки git: " + strings.Join(removed, ", "))
		}

		// Сбой коммита не отменяет синхронизацию, но проход уже не успешный
		commitError := s.commitStale(ctx, now)
		if commitError != nil {
			log.LogError(commitError)
		}
		if err = s.sync(ctx); err != nil {
			return err
		}
		if commitError == nil {
			lastSuccessTimestamp.SetToCurrentTime()
		}
		return nil
	})
}
