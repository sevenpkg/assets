package archive

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadArchivesCustomDir(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	archivePath := filepath.Join(dir, "sample.tgz")
	if err := os.WriteFile(archivePath, []byte("test"), 0o644); err != nil {
		t.Fatalf("не удалось подготовить архив: %v", err)
	}

	if err := LoadArchives(Config{AssetsDir: dir, UseTGZ: true}); err != nil {
		t.Fatalf("LoadArchives вернул ошибку: %v", err)
	}
}

func TestLoadArchivesSkipsWhenDisabled(t *testing.T) {
	t.Helper()

	cfg := Config{AssetsDir: filepath.Join(t.TempDir(), "missing"), UseTGZ: false}
	if err := LoadArchives(cfg); err != nil {
		t.Fatalf("ожидали отсутствие ошибки, получили: %v", err)
	}
}

func TestLoadArchivesIgnoresMissingDir(t *testing.T) {
	t.Helper()

	cfg := Config{AssetsDir: filepath.Join(t.TempDir(), "missing"), UseTGZ: true}
	if err := LoadArchives(cfg); err != nil {
		t.Fatalf("ожидали отсутствие ошибки при отсутствии каталога, получили: %v", err)
	}
}
