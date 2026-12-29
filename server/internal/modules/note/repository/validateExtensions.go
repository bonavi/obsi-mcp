package repository

import (
	"server/internal/utils/errors"
	"slices"
	"strings"
)

// validateExtensions проверяет списки расширений при старте
func validateExtensions(readExtensions, writeExtensions map[string]bool) error {

	// Без расширений для чтения инструменты не увидят ни одного файла
	if len(readExtensions) == 0 {
		return errors.InternalServer.New("VAULT_READ_EXTENSIONS: нужно хотя бы одно расширение, например .md")
	}

	// Менять можно только то, что можно прочитать
	unreadable := make([]string, 0, len(writeExtensions))
	for extension := range writeExtensions {
		if !readExtensions[extension] {
			unreadable = append(unreadable, extension)
		}
	}
	if len(unreadable) != 0 {
		slices.Sort(unreadable)
		return errors.InternalServer.New("VAULT_WRITE_EXTENSIONS: нет в VAULT_READ_EXTENSIONS: " + strings.Join(unreadable, ", "))
	}
	return nil
}
