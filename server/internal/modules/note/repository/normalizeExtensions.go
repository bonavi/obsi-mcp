package repository

import "strings"

// normalizeExtensions приводит расширения к виду «.md» в нижнем регистре, пустые элементы пропускает
func normalizeExtensions(extensions []string) map[string]bool {
	normalized := make(map[string]bool, len(extensions))
	for _, extension := range extensions {
		extension = strings.ToLower(strings.TrimSpace(extension))
		if extension == "" {
			continue
		}
		if !strings.HasPrefix(extension, ".") {
			extension = "." + extension
		}
		normalized[extension] = true
	}
	return normalized
}
