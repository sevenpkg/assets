package assets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
)

type fakeAssetConfig struct {
	dir    string
	useTGZ bool
}

func (f *fakeAssetConfig) AssetsDir() string {
	return f.dir
}

func (f *fakeAssetConfig) UseTGZArchives() bool {
	return f.useTGZ
}

func TestLoadArchivesWithFakeConfig(t *testing.T) {
	t.Helper()

	prevLevel := log.GetLevel()
	log.SetLevel(log.InfoLevel)
	defer log.SetLevel(prevLevel)

	hook := logtest.NewLocal(log.StandardLogger())
	hook.Reset()

	dir := t.TempDir()
	archivePath := filepath.Join(dir, "ui.tgz")
	if err := os.WriteFile(archivePath, []byte("data"), 0o644); err != nil {
		t.Fatalf("не удалось создать тестовый архив: %v", err)
	}

	LoadArchives(&fakeAssetConfig{dir: dir, useTGZ: true})

	found := false
	for _, entry := range hook.AllEntries() {
		if strings.Contains(entry.Message, archivePath) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("ожидали запись лога с путём %s", archivePath)
	}
}

func TestLoadArchivesSkipsWhenTGZDisabled(t *testing.T) {
	t.Helper()

	hook := logtest.NewLocal(log.StandardLogger())
	hook.Reset()

	LoadArchives(&fakeAssetConfig{dir: filepath.Join(t.TempDir(), "missing"), useTGZ: false})

	if len(hook.AllEntries()) != 0 {
		t.Fatalf("ожидали отсутствие логов, получено: %d", len(hook.AllEntries()))
	}
}
