package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
)

// This is also the oldest schema backup accepts. A new floor needs a matching
// baseline script, independently of the highest numbered migration.
const minSupportedSchemaVersion = 11

// Released scripts stay immutable. The historical chain is exercised in tests.
//
//go:embed schema/*.sql schema/baseline/*.sql
var schemaFS embed.FS

type migration struct {
	version int
	name    string
	sql     string
}

// Start with one complete schema, followed only by later upgrades.
func loadMigrations(fsys fs.FS) ([]migration, error) {
	name := fmt.Sprintf("schema/baseline/%04d.sql", minSupportedSchemaVersion)
	b, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	upgrades, err := loadScripts(fsys, minSupportedSchemaVersion)
	if err != nil {
		return nil, err
	}
	initial := migration{version: minSupportedSchemaVersion, name: name, sql: string(b)}
	return append([]migration{initial}, upgrades...), nil
}

func loadScripts(fsys fs.FS, after int) ([]migration, error) {
	names, err := fs.Glob(fsys, "schema/*.sql")
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	var ms []migration
	for _, name := range names {
		base := strings.TrimPrefix(name, "schema/")
		prefix, _, _ := strings.Cut(base, "_")
		v, err := strconv.Atoi(prefix)
		if err != nil || v <= 0 {
			return nil, fmt.Errorf("invalid migration name %s", base)
		}
		if v <= after {
			continue
		}
		if want := after + len(ms) + 1; v != want {
			return nil, fmt.Errorf("migration %s: want version prefix %04d", base, want)
		}
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		ms = append(ms, migration{version: v, name: base, sql: string(b)})
	}
	return ms, nil
}

// migrate brings the database to the latest schema version.
func (s *Store) migrate(ctx context.Context) error {
	ms, err := loadMigrations(schemaFS)
	if err != nil {
		return err
	}
	return s.applyMigrations(ctx, ms)
}

// applyMigrations applies the scripts newer than the database in one transaction, so a failed
// upgrade leaves the file unchanged. The schema version is kept in PRAGMA user_version.
//
// The scripts run with foreign key enforcement off, as SQLite requires for rebuilding a table
// that other tables refer to (otherwise dropping the old table would delete the referring rows
// through ON DELETE CASCADE). Before the commit, PRAGMA foreign_key_check must find no
// violation. The pragma cannot change inside a transaction, so it is switched on a dedicated
// connection around the transaction. If it cannot be switched back on, the error makes Open
// fail and close the whole pool, so no connection without enforcement is used afterwards.
func (s *Store) applyMigrations(ctx context.Context, ms []migration) (err error) {
	if len(ms) == 0 {
		return errors.New("empty migration plan")
	}
	first, latest := ms[0].version, ms[len(ms)-1].version
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return fmt.Errorf("disable foreign keys for the migration: %w", err)
	}
	defer func() {
		if _, rerr := conn.ExecContext(context.WithoutCancel(ctx), "PRAGMA foreign_keys = ON"); rerr != nil {
			err = errors.Join(err, fmt.Errorf("enable foreign keys after the migration: %w", rerr))
		}
	}()
	return txOn(ctx, conn, func(tx *sql.Tx) error {
		// Read inside the write transaction: another process may have migrated meanwhile.
		current, err := schemaVersion(ctx, tx)
		if err != nil {
			return err
		}
		if current == 0 {
			var occupied bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM sqlite_schema WHERE name NOT GLOB 'sqlite_*')").Scan(&occupied); err != nil {
				return err
			}
			if occupied {
				return errors.New("cannot initialize a nonempty database with schema version 0")
			}
		} else if current < first {
			return fmt.Errorf("unsupported database schema version %d: minimum supported version is %d", current, first)
		} else if current > latest {
			return fmt.Errorf("database schema version %d is newer than this binary supports (%d); use a newer agents-watercooler-mcp", current, latest)
		} else if current == latest {
			return nil
		}
		for _, m := range ms {
			if m.version <= current {
				continue
			}
			if _, err := tx.ExecContext(ctx, m.sql); err != nil {
				return fmt.Errorf("apply migration %s: %w", m.name, err)
			}
		}
		if err := checkForeignKeys(ctx, tx); err != nil {
			return err
		}
		// PRAGMA does not accept bound parameters; the value is an int.
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", latest)); err != nil {
			return fmt.Errorf("record schema version: %w", err)
		}
		return nil
	})
}

// checkForeignKeys fails when a row refers to a missing row (PRAGMA foreign_key_check).
func checkForeignKeys(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return fmt.Errorf("check foreign keys: %w", err)
	}
	defer rows.Close()
	if rows.Next() {
		var table string
		var rowid sql.NullInt64
		var parent string
		var fkid int64
		if err := rows.Scan(&table, &rowid, &parent, &fkid); err != nil {
			return fmt.Errorf("check foreign keys: %w", err)
		}
		return fmt.Errorf("check foreign keys: a row of %s (rowid %v) refers to a missing row of %s", table, rowid.Int64, parent)
	}
	return rows.Err()
}
