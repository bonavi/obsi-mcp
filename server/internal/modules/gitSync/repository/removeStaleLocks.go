package repository

import (
	"os"
	"path/filepath"
	"server/internal/utils/errors"
	"time"
)

// staleLockAge — возраст, после которого блокировка точно брошена: команда git живёт
// не дольше commandTimeout и ещё terminationDelay на завершение
const staleLockAge = 5 * time.Minute

// RemoveStaleLocks удаляет блокировки, брошенные убитым git, и возвращает их имена.
// Вызывать под блокировкой записи: тогда своих живых команд git в клоне нет
func (r *GitSyncRepository) RemoveStaleLocks(now time.Time) (removed []string, err error) {
	gitDirectory := filepath.Join(r.config.Directory, ".git")
	for _, name := range []string{
		"index.lock",
		"HEAD.lock",
		filepath.Join("refs", "heads", r.config.Branch+".lock"),
		filepath.Join("refs", "remotes", r.config.Remote, r.config.Branch+".lock"),
	} {
		path := filepath.Join(gitDirectory, name)

		// Свежую блокировку мог взять человек, который чинит клон руками
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return removed, errors.InternalServer.Wrap(err)
		}
		if now.Sub(info.ModTime()) < staleLockAge {
			continue
		}

		if err = os.Remove(path); err != nil {
			return removed, errors.InternalServer.Wrap(err)
		}
		removed = append(removed, name)
	}
	return removed, nil
}
