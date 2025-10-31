package assets

import (
	log "github.com/sirupsen/logrus"

	"x07.dev/x07/pkg-assets/archive"
	"x07.dev/x07/pkg-config"
)

const defaultAssetsDir = "assets"

// LoadArchives проходит по директории assets и логирует найденные архивы.
// Вызов безопасен при отсутствии каталога, а ошибки чтения выводятся в лог
// для дальнейшей диагностики.
func LoadArchives(cfg AssetConfig) {
	archiveCfg := archive.Config{
		AssetsDir: defaultAssetsDir,
		UseTGZ:    true,
	}

	if cfg != nil {
		if dir := cfg.AssetsDir(); dir != "" {
			archiveCfg.AssetsDir = dir
		}
		archiveCfg.UseTGZ = cfg.UseTGZArchives()
	}

	if err := archive.LoadArchives(archiveCfg); err != nil {
		log.WithError(err).Warn("assets: не удалось проинициализировать архивы")
	}
}

// LoadArchivesFromFile загружает конфигурацию из указанного пути и
// инициирует поиск архивов. Используется для сохранения обратной
// совместимости со старым API Website.
func LoadArchivesFromFile(path string) {
	cfg, err := config.LoadConfig(path)
	if err != nil {
		log.WithError(err).Warn("assets: ошибка загрузки конфигурации, пропускаем инициализацию архивов")
		return
	}

	LoadArchives(cfg)
}
