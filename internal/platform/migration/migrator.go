package migration

import (
	"fmt"
	"sort"
)

type Migration struct {
	Version int
	Name    string
	Up      func() error
	Down    func() error
}

type Migrator struct {
	migrations  []Migration
	applied     map[int]bool
}

func NewMigrator() *Migrator {
	return &Migrator{
		migrations: make([]Migration, 0),
		applied:    make(map[int]bool),
	}
}

func (m *Migrator) Add(migration Migration) {
	m.migrations = append(m.migrations, migration)
}

func (m *Migrator) Migrate() error {
	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].Version < m.migrations[j].Version
	})

	for _, migration := range m.migrations {
		if m.applied[migration.Version] {
			continue
		}

		if err := migration.Up(); err != nil {
			return fmt.Errorf("migration %d (%s) failed: %w", migration.Version, migration.Name, err)
		}

		m.applied[migration.Version] = true
	}

	return nil
}

func (m *Migrator) Rollback(version int) error {
	for _, migration := range m.migrations {
		if migration.Version == version && m.applied[version] {
			if err := migration.Down(); err != nil {
				return fmt.Errorf("rollback %d failed: %w", version, err)
			}
			delete(m.applied, version)
			return nil
		}
	}
	return fmt.Errorf("migration %d not found", version)
}
