package migrations

import (
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed *.sql
var scripts embed.FS

func Up(databaseURL string) error {
	source, err := iofs.New(scripts, ".")
	if err != nil {
		return err
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, databaseURL)
	if err != nil {
		_ = source.Close()
		return err
	}
	err = m.Up()
	sourceErr, databaseErr := m.Close()
	if errors.Is(err, migrate.ErrNoChange) {
		err = nil
	}
	if err := errors.Join(err, sourceErr, databaseErr); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
