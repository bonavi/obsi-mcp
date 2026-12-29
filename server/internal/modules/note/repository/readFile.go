package repository

import (
	"io/fs"
	"os"
	"server/internal/utils/errors"
	"unicode/utf8"
)

// readFile читает текстовый файл базы
func readFile(absolutePath string) ([]byte, error) {
	content, err := os.ReadFile(absolutePath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.NotFound.New("note not found")
	}
	if err != nil {
		return nil, errors.InternalServer.Wrap(err)
	}

	// Инструменты отдают содержимое строкой: другая кодировка или двоичный файл исказились бы
	if !utf8.Valid(content) {
		return nil, errors.BadRequest.New("file is not UTF-8 text")
	}
	return content, nil
}
