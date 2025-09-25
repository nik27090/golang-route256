//go:build integration

package migrations

import (
	"embed"
)

//go:embed sql
var embedMigrations embed.FS

func EmbedMigrations() embed.FS {
	return embedMigrations
}
