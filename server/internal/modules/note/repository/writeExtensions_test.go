package repository

import (
	"os"
	"path/filepath"
	"server/internal/modules/note/model"
	"server/internal/utils/errors"
	"strings"
	"testing"
)

// newRepositoryWithExtensions создаёт репозиторий с заданными расширениями для изменения
func newRepositoryWithExtensions(t *testing.T, writeExtensions []string) (*NoteRepository, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "a.md"), []byte("a\n"), 0o644)
	os.WriteFile(filepath.Join(root, "b.canvas"), []byte("{}"), 0o644)
	repository, err := NewNoteRepository(root, nil, writeExtensions)
	if err != nil {
		t.Fatal(err)
	}
	return repository, root
}

func TestWriteExtensionsAllowOnlyListed(t *testing.T) {
	repository, _ := newRepositoryWithExtensions(t, []string{" MD "})

	// Разрешённое расширение меняется
	if _, err := repository.Write(model.WriteReq{Path: "new.md", Content: "x", ExpectedHash: ""}); err != nil {
		t.Fatalf("Write(new.md) = %v", err)
	}

	// Запрещённое читается, но не меняется ни одним инструментом
	if _, err := repository.Read(model.ReadReq{Path: "b.canvas", Offset: 0}); err != nil {
		t.Fatalf("Read(b.canvas) = %v", err)
	}
	_, writeErr := repository.Write(model.WriteReq{Path: "c.canvas", Content: "{}", ExpectedHash: ""})
	_, appendErr := repository.Append(model.AppendReq{Path: "b.canvas", Text: "x"})
	moveErr := repository.Move(model.MoveReq{From: "a.md", To: "a.canvas"})
	for name, err := range map[string]error{"write": writeErr, "append": appendErr, "move": moveErr} {
		if !hasType(err, errors.Forbidden) || !strings.Contains(err.Error(), `".canvas" is not allowed, allowed: .md`) {
			t.Errorf("%s = %v, want forbidden extension", name, err)
		}
	}
}

func TestWriteExtensionsEmptyMeansReadOnly(t *testing.T) {
	repository, _ := newRepositoryWithExtensions(t, []string{""})
	if _, err := repository.Read(model.ReadReq{Path: "a.md", Offset: 0}); err != nil {
		t.Fatalf("Read(a.md) = %v", err)
	}
	_, err := repository.Write(model.WriteReq{Path: "a.md", Content: "x", ExpectedHash: ""})
	if !hasType(err, errors.Forbidden) || !strings.Contains(err.Error(), "VAULT_WRITE_EXTENSIONS is empty") {
		t.Errorf("Write(a.md) = %v, want disabled", err)
	}
}

func TestWriteExtensionsRejectUnreadable(t *testing.T) {
	if _, err := NewNoteRepository(t.TempDir(), nil, []string{".md", ".png"}); err == nil {
		t.Error("NewNoteRepository with .png succeeded, want error")
	}
}
