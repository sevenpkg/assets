// Package archive предоставляет вспомогательные функции для работы с tgz-архивами.
package archive

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	log "github.com/sirupsen/logrus"
)

const defaultAssetsDir = "assets"

// Config описывает минимальный набор параметров для сканирования архивов.
type Config struct {
	AssetsDir string
	UseTGZ    bool
}

// LoadArchives сканирует директорию assets и выводит найденные tgz-архивы в лог.
// Флаг UseTGZ позволяет отключить сканирование без изменения кода.
func LoadArchives(cfg Config) error {
	if !cfg.UseTGZ {
		return nil
	}

	assetsDir := cfg.AssetsDir
	if assetsDir == "" {
		assetsDir = defaultAssetsDir
	}

	info, err := os.Stat(assetsDir)
	if err != nil {
		if os.IsNotExist(err) {
			log.Debug("assets: директория отсутствует, пропускаем загрузку архивов")
			return nil
		}
		return fmt.Errorf("stat assets dir: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("assets path %s is not a directory", assetsDir)
	}

	return filepath.WalkDir(assetsDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".tgz" {
			log.WithField("component", "assets.archive").Infof("обнаружен архив: %s", path)
		}
		return nil
	})
}
