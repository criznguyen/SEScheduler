package migrate

import (
	"context"
	"embed"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var fs embed.FS

// Up runs all *.up.sql migrations in order. Safe to call on every startup (IF NOT EXISTS).
func Up(ctx context.Context, pool *pgxpool.Pool) error {
	entries, err := fs.ReadDir("migrations")
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, name := range names {
		b, err := fs.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		_, err = pool.Exec(ctx, string(b))
		if err != nil {
			return err
		}
	}
	return nil
}
