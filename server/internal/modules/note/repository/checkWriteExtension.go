package repository

import (
	"path"
	"server/internal/utils/errors"
	"slices"
	"strings"
)

// checkWriteExtension запрещает изменение файлов с расширением не из VAULT_WRITE_EXTENSIONS
func (r *NoteRepository) checkWriteExtension(relativePath string) error {
	extension := strings.ToLower(path.Ext(relativePath))
	if r.writeExtensions[extension] {
		return nil
	}

	// Изменение отключено целиком
	if len(r.writeExtensions) == 0 {
		return errors.Forbidden.New("changing files is disabled: VAULT_WRITE_EXTENSIONS is empty").
			WithParams("path", relativePath)
	}

	// Собираем список разрешённых расширений для понятного текста ошибки
	allowed := make([]string, 0, len(r.writeExtensions))
	for allowedExtension := range r.writeExtensions {
		allowed = append(allowed, allowedExtension)
	}
	slices.Sort(allowed)
	return errors.Forbidden.New("changing files with extension \""+extension+"\" is not allowed, allowed: "+strings.Join(allowed, ", ")).
		WithParams("path", relativePath)
}
