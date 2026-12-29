package repository

import (
	"os"
	"path/filepath"
	"server/internal/modules/note/model"
	"server/internal/utils/errors"
	"strings"
	"testing"
)

func TestReadExtensionsControlVisibility(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.md"), []byte("needle"), 0o644)
	os.WriteFile(filepath.Join(root, "b.HTTP"), []byte("needle"), 0o644)
	os.WriteFile(filepath.Join(root, "c.canvas"), []byte("needle"), 0o644)
	os.WriteFile(filepath.Join(root, "bin.http"), []byte("needle\xff\xfe"), 0o644)
	repository, err := NewNoteRepository(root, nil, []string{"md", " .Http "}, []string{".http"})
	if err != nil {
		t.Fatal(err)
	}

	// Видны только файлы с расширениями из списка
	list, err := repository.List(model.ListReq{Directory: ""})
	if err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(list.Items))
	for _, item := range list.Items {
		paths = append(paths, item.Path)
	}
	if got := strings.Join(paths, " "); got != "a.md b.HTTP bin.http" {
		t.Errorf("List = %q", got)
	}
	if _, err = repository.Read(model.ReadReq{Path: "b.HTTP", Offset: 0}); err != nil {
		t.Errorf("Read(b.HTTP) = %v", err)
	}
	if _, err = repository.Read(model.ReadReq{Path: "c.canvas", Offset: 0}); !hasType(err, errors.Forbidden) {
		t.Errorf("Read(c.canvas) = %v, want forbidden", err)
	}

	// Поиск не заходит в чужие расширения и двоичные файлы
	search, err := repository.Search(model.SearchReq{Query: "needle"})
	if err != nil || len(search.Hits) != 2 {
		t.Errorf("Search = %v, %v, want 2 hits", search.Hits, err)
	}

	// Двоичный файл нельзя ни прочитать, ни дописать
	_, readErr := repository.Read(model.ReadReq{Path: "bin.http", Offset: 0})
	_, appendErr := repository.Append(model.AppendReq{Path: "bin.http", Text: "x"})
	for name, err := range map[string]error{"read": readErr, "append": appendErr} {
		if !hasType(err, errors.BadRequest) || !strings.Contains(err.Error(), "not UTF-8") {
			t.Errorf("%s(bin.http) = %v, want not UTF-8", name, err)
		}
	}
}

func TestExtensionsValidatedOnStart(t *testing.T) {
	_, err := NewNoteRepository(t.TempDir(), nil, []string{" ", ""}, nil)
	if err == nil || !strings.Contains(err.Error(), "VAULT_READ_EXTENSIONS") {
		t.Errorf("empty read list = %v, want error", err)
	}
	_, err = NewNoteRepository(t.TempDir(), nil, []string{".md"}, []string{".md", ".http"})
	if err == nil || !strings.Contains(err.Error(), "нет в VAULT_READ_EXTENSIONS: .http") {
		t.Errorf("unreadable write extension = %v, want error", err)
	}
}
