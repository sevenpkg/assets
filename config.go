package assets

// AssetConfig описывает параметры, необходимые для инициализации ассетов.
type AssetConfig interface {
	// AssetsDir возвращает директорию, в которой лежат tgz-архивы.
	AssetsDir() string
	// UseTGZArchives сообщает, нужно ли сканировать каталог на наличие архивов.
	UseTGZArchives() bool
}
