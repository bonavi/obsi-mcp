package repository

import (
	"server/internal/utils/errors"
	"strings"
)

// normalizeWriteExtensions приводит расширения к виду «.md» и проверяет, что их можно читать
func normalizeWriteExtensions(writeExtensions []string) (map[string]bool, error) {
	allowed := make(map[string]bool, len(writeExtensions))
	for _, extension := range writeExtensions {

		// Пустые элементы списка пропускаем: пустая переменная значит «менять нельзя ничего»
		extension = strings.ToLower(strings.TrimSpace(extension))
		if extension == "" {
			continue
		}
		if !strings.HasPrefix(extension, ".") {
			extension = "." + extension
		}

		// Менять можно только то, что сервер вообще показывает
		if !readableExtensions[extension] {
			return nil, errors.InternalServer.New("VAULT_WRITE_EXTENSIONS: расширение не поддерживается").
				WithParams("extension", extension)
		}
		allowed[extension] = true
	}
	return allowed, nil
}
